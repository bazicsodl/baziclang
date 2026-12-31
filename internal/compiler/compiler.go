package compiler

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"

	"baziclang/internal/ast"
	"baziclang/internal/codegen"
	"baziclang/internal/codegenllvm"
	"baziclang/internal/diag"
	"baziclang/internal/hir"
	"baziclang/internal/intrinsics"
	"baziclang/internal/lexer"
	"baziclang/internal/mir"
	"baziclang/internal/parser"
	"baziclang/internal/pkgm"
	"baziclang/internal/sema"
	"baziclang/internal/source"
)

type BuildOptions struct {
	Input         string
	Out           string
	Target        string
	KeepGoSrc     bool
	Backend       string
	Debug         bool
	CheckOverflow bool
	Emit          string // "" / "exe" | "staticlib" | "sharedlib" | "obj"
	NoStd         bool   // bare-metal mode: emit object without OS/ARC runtime
}

func CompileToGo(src string) (string, error) {
	prog, err := parseSource(src)
	if err != nil {
		return "", err
	}
	if err := sema.New().Check(prog); err != nil {
		return "", err
	}
	desugarAsync(prog)
	hp, err := hir.Lower(prog)
	if err != nil {
		return "", err
	}
	mp, err := mir.Lower(hp)
	if err != nil {
		return "", err
	}
	return codegen.GenerateGoFromMIR(mp)
}

func CompileEntryToGo(entry string) (string, error) {
	merged, err := loadCheckedEntryProgram(entry)
	if err != nil {
		return "", err
	}
	mp, err := lowerCheckedProgramToMIR(merged)
	if err != nil {
		return "", err
	}
	return codegen.GenerateGoFromMIR(mp)
}

func CheckEntry(entry string) error {
	merged, err := loadCheckedEntryProgram(entry)
	if err != nil {
		return err
	}
	_, err = lowerCheckedProgramToMIR(merged)
	return err
}

func CompileEntryToLLVM(entry string) (string, error) {
	return CompileEntryToLLVMWithOptions(entry, codegenllvm.Options{SourceFile: entry})
}

func CompileEntryToLLVMWithOptions(entry string, opts codegenllvm.Options) (string, error) {
	return compileProgramToLLVMWithOptions(entry, opts, false)
}

func CompileLibraryToLLVMWithOptions(entry string, opts codegenllvm.Options) (string, error) {
	return compileProgramToLLVMWithOptions(entry, opts, true)
}

func compileProgramToLLVMWithOptions(entry string, opts codegenllvm.Options, allowNoMain bool) (string, error) {
	merged, err := loadCheckedProgram(entry, allowNoMain)
	if err != nil {
		return "", err
	}
	if opts.SourceFile == "" {
		if abs, err := filepath.Abs(entry); err == nil {
			opts.SourceFile = abs
		} else {
			opts.SourceFile = entry
		}
	}
	if allowNoMain {
		opts.KeepAllFunctions = true
	}
	return codegenllvm.GenerateLLVMIRWithOptions(merged, opts)
}

func loadCheckedEntryProgram(entry string) (*ast.Program, error) {
	return loadCheckedProgram(entry, false)
}

func loadCheckedProgram(entry string, allowNoMain bool) (*ast.Program, error) {
	entryAbs, err := filepath.Abs(entry)
	if err != nil {
		return nil, err
	}
	entryDir := filepath.Dir(entryAbs)
	foundRoot := true
	root, err := pkgm.FindProjectRoot(entryDir)
	if err != nil {
		root = entryDir
		foundRoot = false
	}
	if foundRoot {
		if err := pkgm.Verify(root); err != nil {
			return nil, fmt.Errorf("package integrity check failed: %w", err)
		}
	}
	merged := &ast.Program{}
	visited := map[string]visitState{}
	if err := loadFileRecursive(root, entryAbs, merged, visited, nil, true, "main", "main", map[string]bool{}); err != nil {
		return nil, err
	}
	if err := validateMergedTopLevelSymbols(merged); err != nil {
		return nil, err
	}
	injectSafetyPrelude(merged)
	checker := sema.New()
	if allowNoMain {
		checker = sema.NewLibrary()
	}
	if err := checker.Check(merged); err != nil {
		return nil, renderProgramError(err)
	}
	desugarAsync(merged)
	return merged, nil
}

func lowerCheckedProgramToMIR(merged *ast.Program) (*mir.Program, error) {
	hp, err := hir.Lower(merged)
	if err != nil {
		return nil, renderProgramError(err)
	}
	mp, err := mir.Lower(hp)
	if err != nil {
		return nil, renderProgramError(err)
	}
	return mp, nil
}

func Build(opts BuildOptions) error {
	if opts.Backend == "" {
		opts.Backend = "go"
	}
	if opts.Target == "" {
		opts.Target = "native"
	}
	switch strings.ToLower(opts.Backend) {
	case "go":
		if strings.EqualFold(opts.Emit, "staticlib") || strings.EqualFold(opts.Emit, "sharedlib") {
			return fmt.Errorf("--emit %s requires --backend llvm", strings.ToLower(opts.Emit))
		}
		return buildGo(opts)
	case "llvm":
		if opts.Target == "wasm" {
			return fmt.Errorf("llvm backend uses --target wasm32 for native WebAssembly (use --backend go --target wasm for Go JS/WASM)")
		}
		return buildLLVM(opts)
	default:
		return fmt.Errorf("unknown backend '%s' (expected go or llvm)", opts.Backend)
	}
}

func buildGo(opts BuildOptions) error {
	prevTarget := os.Getenv("BAZIC_TARGET")
	_ = os.Setenv("BAZIC_TARGET", opts.Target)
	defer func() {
		if prevTarget == "" {
			_ = os.Unsetenv("BAZIC_TARGET")
		} else {
			_ = os.Setenv("BAZIC_TARGET", prevTarget)
		}
	}()
	goCode, err := CompileEntryToGo(opts.Input)
	if err != nil {
		return err
	}
	tmpDir, err := os.MkdirTemp("", "bazic-build-*")
	if err != nil {
		return fmt.Errorf("create temp dir: %w", err)
	}
	goFile := filepath.Join(tmpDir, "main.go")
	if err := os.WriteFile(goFile, []byte(goCode), 0644); err != nil {
		return fmt.Errorf("write generated go: %w", err)
	}
	if opts.KeepGoSrc {
		_ = os.WriteFile(filepath.Join(filepath.Dir(opts.Out), "generated_from_bazic.go"), []byte(goCode), 0644)
	}

	args := buildArgs(opts.Out, goFile)
	if opts.Debug {
		args = append([]string{"build", "-gcflags=all=-N -l"}, args[1:]...)
	}
	cmd := exec.Command("go", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if opts.Target == "wasm" {
		cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("go build failed: %w", err)
	}
	return nil
}

var clangProbeCache sync.Map

func buildLLVM(opts BuildOptions) error {
	entryAbs, _ := filepath.Abs(opts.Input)
	isStaticLib := strings.EqualFold(opts.Emit, "staticlib")
	isSharedLib := strings.EqualFold(opts.Emit, "sharedlib")
	isObj := strings.EqualFold(opts.Emit, "obj") || opts.NoStd
	isWasm32 := strings.EqualFold(opts.Target, "wasm32") || strings.EqualFold(opts.Target, "wasm32-unknown-unknown")
	allowNoMain := isStaticLib || isSharedLib || isObj || isWasm32
	ir, err := compileProgramToLLVMWithOptions(opts.Input, codegenllvm.Options{
		Debug:         opts.Debug,
		SourceFile:    entryAbs,
		CheckOverflow: opts.CheckOverflow || opts.Debug,
	}, allowNoMain)
	if err != nil {
		return err
	}
	if err := rejectUnsupportedLLVM(ir); err != nil {
		return err
	}
	clangPath, err := findTool("clang", "BAZIC_CLANG")
	if err != nil {
		return err
	}
	var triple string
	if isWasm32 {
		triple = "wasm32-unknown-unknown"
	} else if opts.Target != "" && !strings.EqualFold(opts.Target, "native") && !strings.EqualFold(opts.Target, "wasm") {
		triple = opts.Target
	} else {
		var err error
		triple, err = probeClangToolchain(clangPath)
		if err != nil {
			return err
		}
	}
	if triple != "" {
		ir = injectTargetTriple(ir, triple)
	}
	tmpDir, err := os.MkdirTemp("", "bazic-llvm-*")
	if err != nil {
		return fmt.Errorf("create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)
	irFile := filepath.Join(tmpDir, "main.ll")
	if err := os.WriteFile(irFile, []byte(ir), 0644); err != nil {
		return fmt.Errorf("write generated llvm: %w", err)
	}
	optFlag := "-O3"
	if opts.Debug {
		optFlag = "-O0"
	}
	var extraFlags []string
	if v := strings.TrimSpace(os.Getenv("BAZIC_CLANG_FLAGS")); v != "" {
		extraFlags = strings.Fields(v)
	}
	if isObj {
		if err := os.MkdirAll(filepath.Dir(opts.Out), 0755); err != nil {
			return err
		}
		oArgs := []string{optFlag, "-c", "-w", "-o", opts.Out}
		if triple != "" {
			oArgs = append([]string{"--target=" + triple}, oArgs...)
		}
		oArgs = append(oArgs, extraFlags...)
		oArgs = append(oArgs, irFile)
		cmd := exec.Command(clangPath, oArgs...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("clang bare-metal object build failed: %w", err)
		}
		return nil
	}
	if isWasm32 {
		if err := os.MkdirAll(filepath.Dir(opts.Out), 0755); err != nil {
			return err
		}
		wArgs := []string{"--target=wasm32-unknown-unknown", optFlag, "-nostdlib", "-Wl,--no-entry", "-Wl,--export-all", "-w", "-o", opts.Out}
		wArgs = append(wArgs, extraFlags...)
		wArgs = append(wArgs, irFile)
		cmd := exec.Command(clangPath, wArgs...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("clang wasm32 build failed (requires wasm-ld / lld in LLVM toolchain): %w", err)
		}
		return nil
	}
	runtimeFile, err := resolveRuntimeFile(opts.Input)
	if err != nil {
		return err
	}
	sqliteEnabled := strings.TrimSpace(os.Getenv("BAZIC_SQLITE")) != ""
	gfxAudioEnabled := false
	for _, line := range strings.Split(ir, "\n") {
		if strings.Contains(line, "call ") && (strings.Contains(line, "@__std_gfx_") || strings.Contains(line, "@__std_audio_")) {
			gfxAudioEnabled = true
			break
		}
	}
	if gfxAudioEnabled {
		extraFlags = append(append([]string(nil), extraFlags...), "-DBAZIC_GFX_AUDIO")
	}
	coreOnly := !isStaticLib && !isSharedLib && !sqliteEnabled && !gfxAudioEnabled && !irNeedsFullRuntime(ir)
	runtimeInput := compileOrReuseRuntimeObject(clangPath, runtimeFile, optFlag, opts.Debug, extraFlags, sqliteEnabled, coreOnly)

	nativeInputs, err := prepareNativeBuildInputs(opts.Input, clangPath, optFlag, opts.Debug, isSharedLib)
	if err != nil {
		return err
	}

	if isStaticLib {
		return buildLLVMStaticLib(opts, clangPath, irFile, runtimeFile, runtimeInput, optFlag, extraFlags, sqliteEnabled, nativeInputs, tmpDir)
	}
	if isSharedLib {
		return buildLLVMSharedLib(opts, clangPath, irFile, runtimeFile, runtimeInput, optFlag, extraFlags, sqliteEnabled, nativeInputs)
	}

	// Content-addressed final binary cache: instant copy (<10ms) when IR + runtime + native deps + flags are identical.
	cacheFlags := extraFlags
	if coreOnly {
		cacheFlags = append(append([]string(nil), cacheFlags...), "rt:core")
	}
	if nativeInputs.CacheSalt != "" {
		cacheFlags = append(append([]string(nil), cacheFlags...), "native:"+nativeInputs.CacheSalt)
	}
	exeCacheKey := computeLLVMExeCacheKey(clangPath, ir, runtimeInput, optFlag, opts.Debug, cacheFlags, sqliteEnabled)
	exeCacheDir := filepath.Join(os.TempDir(), "bazic-exe-cache")
	cachedExe := filepath.Join(exeCacheDir, "exe-"+exeCacheKey+filepath.Ext(opts.Out))
	if info, err := os.Stat(cachedExe); err == nil && info.Size() > 0 {
		if err := copyFileAtomic(cachedExe, opts.Out); err == nil {
			return nil
		}
	}

	// Single-pass clang compile+link directly from main.ll + cached runtime .o (1 subprocess instead of 2!).
	args := []string{optFlag, "-ffunction-sections", "-fdata-sections"}
	if opts.Debug {
		args = append(args, "-g")
	}
	args = append(args, "-w", "-o", opts.Out)
	if runtime.GOOS == "darwin" {
		args = append(args, "-Wl,-dead_strip")
	} else {
		args = append(args, "-Wl,--gc-sections")
		if !opts.Debug {
			args = append(args, "-s")
		}
	}
	if runtimeInput == runtimeFile {
		args = append(args, "-std=c11")
		if coreOnly {
			args = append(args, "-DBAZIC_RT_CORE_ONLY")
		}
		if sqliteEnabled {
			args = append(args, "-DBAZIC_SQLITE")
		}
	}
	args = append(args, extraFlags...)
	args = append(args, irFile, runtimeInput)
	args = append(args, nativeInputs.ObjectFiles...)
	args = append(args, nativeInputs.LinkFlags...)
	if runtime.GOOS == "windows" {
		if !coreOnly {
			args = append(args, "-lwinhttp", "-lws2_32", "-lbcrypt", "-luser32", "-lgdi32", "-lcomctl32")
			if gfxAudioEnabled {
				args = append(args, "-lopengl32", "-lwinmm")
			}
		}
	} else {
		if coreOnly {
			args = append(args, "-lpthread", "-lm")
		} else {
			args = append(args, "-lcurl", "-lpthread", "-lm", "-ldl")
		}
	}
	if sqliteEnabled {
		args = append(args, "-lsqlite3")
	}
	cmd := exec.Command(clangPath, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("clang failed: %w", err)
	}
	if err := os.MkdirAll(exeCacheDir, 0755); err == nil {
		_ = copyFileAtomic(opts.Out, cachedExe)
	}
	return nil
}

func compileOrReuseLLVMModuleObject(clangPath, irFile, ir, optFlag string, debug bool, extraFlags []string) string {
	h := sha256.New()
	h.Write([]byte(ir))
	h.Write([]byte("|gcsec-v1|" + clangPath + "|" + optFlag + "|" + strconv.FormatBool(debug) + "|" + strings.Join(extraFlags, " ") + "|" + runtime.GOOS + "|" + runtime.GOARCH))
	key := hex.EncodeToString(h.Sum(nil))[:24]
	cacheDir := filepath.Join(os.TempDir(), "bazic-mod-cache")
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return irFile
	}
	objPath := filepath.Join(cacheDir, "mod-"+key+".o")
	if info, err := os.Stat(objPath); err == nil && info.Size() > 0 {
		return objPath
	}
	tmpObj := filepath.Join(cacheDir, fmt.Sprintf("mod-%s-%d.tmp.o", key, os.Getpid()))
	args := []string{"-c", optFlag, "-ffunction-sections", "-fdata-sections"}
	if debug {
		args = append(args, "-g")
	}
	args = append(args, "-w")
	args = append(args, extraFlags...)
	args = append(args, "-o", tmpObj, irFile)
	if err := exec.Command(clangPath, args...).Run(); err != nil {
		_ = os.Remove(tmpObj)
		return irFile
	}
	if err := os.Rename(tmpObj, objPath); err != nil {
		_ = os.Remove(tmpObj)
		if info, statErr := os.Stat(objPath); statErr == nil && info.Size() > 0 {
			return objPath
		}
		return irFile
	}
	return objPath
}

func computeLLVMExeCacheKey(clangPath, ir, runtimeInput, optFlag string, debug bool, extraFlags []string, sqliteEnabled bool) string {
	h := sha256.New()
	h.Write([]byte(ir))
	h.Write([]byte("|gcsec-v1|" + clangPath + "|" + runtimeInput + "|" + optFlag + "|" + strconv.FormatBool(debug) + "|" + strings.Join(extraFlags, " ") + "|" + strconv.FormatBool(sqliteEnabled) + "|" + runtime.GOOS + "|" + runtime.GOARCH))
	return hex.EncodeToString(h.Sum(nil))[:24]
}

func copyFileAtomic(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	tmp := dst + fmt.Sprintf(".%d.tmp", os.Getpid())
	if err := os.WriteFile(tmp, data, 0755); err != nil {
		return err
	}
	if err := os.Rename(tmp, dst); err != nil {
		_ = os.Remove(tmp)
		return os.WriteFile(dst, data, 0755)
	}
	return nil
}

func probeClangToolchain(clangPath string) (string, error) {
	if cached, ok := clangProbeCache.Load("probe:" + clangPath); ok {
		return cached.(string), nil
	}
	cacheDir := filepath.Join(os.TempDir(), "bazic-rt-cache")
	var probeFile string
	if info, err := os.Stat(clangPath); err == nil {
		h := sha256.New()
		h.Write([]byte(clangPath + "|" + strconv.FormatInt(info.Size(), 10) + "|" + strconv.FormatInt(info.ModTime().UnixNano(), 10) + "|" + runtime.GOOS))
		probeFile = filepath.Join(cacheDir, "clang-probe-"+hex.EncodeToString(h.Sum(nil))[:16]+".txt")
		if raw, err := os.ReadFile(probeFile); err == nil {
			triple := strings.TrimSpace(string(raw))
			clangProbeCache.Store("probe:"+clangPath, triple)
			return triple, nil
		}
	}
	if err := ensureClangVersion(clangPath); err != nil {
		return "", err
	}
	if runtime.GOOS == "windows" {
		if err := ensureClangStdHeaders(clangPath); err != nil {
			return "", err
		}
	}
	triple, _ := clangTargetTriple(clangPath)
	clangProbeCache.Store("probe:"+clangPath, triple)
	if probeFile != "" && os.MkdirAll(cacheDir, 0755) == nil {
		_ = os.WriteFile(probeFile, []byte(triple+"\n"), 0644)
	}
	return triple, nil
}

func irNeedsFullRuntime(ir string) bool {
	// Whitelist of __std_ intrinsics provided by BAZIC_RT_CORE_ONLY (kernel32 + UCRT only).
	// Any call outside this whitelist automatically selects the full runtime object + OS libs.
	corePrefixes := []string{
		"__std_strcat", "__std_sb_",
		"__std_unix_millis", "__std_sleep_ms", "__std_now_rfc3339", "__std_time_add_days",
		"__std_args", "__std_getenv", "__std_cwd", "__std_chdir", "__std_env_list", "__std_temp_dir",
		"__std_exists", "__std_read_file", "__std_write_file", "__std_mkdir_all", "__std_remove", "__std_list_dir",
		"__std_path_", "__std_base64_", "__std_json_",
		"__std_kv_get", "__std_header_get", "__std_query_get",
		"__std_mutex_", "__std_chan_", "__std_thread_", "__std_executor_stats",
		"__std_str_index_of", "__std_str_slice", "__std_str_byte_len",
	}
	isCore := func(sym string) bool {
		for _, p := range corePrefixes {
			if strings.HasPrefix(sym, p) {
				return true
			}
		}
		return false
	}
	for _, line := range strings.Split(ir, "\n") {
		if strings.HasPrefix(line, "declare ") {
			continue
		}
		rest := line
		for {
			idx := strings.Index(rest, "@__std_")
			if idx < 0 {
				break
			}
			rest = rest[idx+1:]
			end := 0
			for end < len(rest) && (rest[end] == '_' || (rest[end] >= 'a' && rest[end] <= 'z') || (rest[end] >= 'A' && rest[end] <= 'Z') || (rest[end] >= '0' && rest[end] <= '9')) {
				end++
			}
			sym := rest[:end]
			if !isCore(sym) {
				return true
			}
			rest = rest[end:]
		}
	}
	return false
}

func compileOrReuseRuntimeObject(clangPath, runtimeFile, optFlag string, debug bool, extraFlags []string, sqliteEnabled bool, coreOnly bool) string {
	src, err := os.ReadFile(runtimeFile)
	if err != nil {
		return runtimeFile
	}
	mode := "full"
	if coreOnly {
		mode = "core"
	}
	h := sha256.New()
	h.Write(src)
	h.Write([]byte("|gcsec-v2|" + mode + "|" + clangPath + "|" + optFlag + "|" + strconv.FormatBool(debug) + "|" + strings.Join(extraFlags, " ") + "|" + strconv.FormatBool(sqliteEnabled) + "|" + runtime.GOOS + "|" + runtime.GOARCH))
	key := hex.EncodeToString(h.Sum(nil))[:24]
	cacheDir := filepath.Join(os.TempDir(), "bazic-rt-cache")
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return runtimeFile
	}
	objPath := filepath.Join(cacheDir, "rt-"+mode+"-"+key+".o")
	if info, err := os.Stat(objPath); err == nil && info.Size() > 0 {
		return objPath
	}
	tmpObj := filepath.Join(cacheDir, fmt.Sprintf("rt-%s-%s-%d.tmp.o", mode, key, os.Getpid()))
	args := []string{"-c", optFlag, "-ffunction-sections", "-fdata-sections"}
	if debug {
		args = append(args, "-g")
	}
	args = append(args, "-std=c11", "-w")
	if coreOnly {
		args = append(args, "-DBAZIC_RT_CORE_ONLY")
	}
	if sqliteEnabled {
		args = append(args, "-DBAZIC_SQLITE")
	}
	args = append(args, extraFlags...)
	args = append(args, "-o", tmpObj, runtimeFile)
	cmd := exec.Command(clangPath, args...)
	if err := cmd.Run(); err != nil {
		_ = os.Remove(tmpObj)
		return runtimeFile
	}
	if err := os.Rename(tmpObj, objPath); err != nil {
		_ = os.Remove(tmpObj)
		if info, statErr := os.Stat(objPath); statErr == nil && info.Size() > 0 {
			return objPath
		}
		return runtimeFile
	}
	return objPath
}

func buildLLVMStaticLib(opts BuildOptions, clangPath, irFile, runtimeFile, runtimeInput, optFlag string, extraFlags []string, sqliteEnabled bool, nativeInputs nativeBuildInputs, tmpDir string) error {
	mainObj := filepath.Join(tmpDir, "bazic_mod.o")
	cArgs := []string{"-c", optFlag}
	if opts.Debug {
		cArgs = append(cArgs, "-g")
	}
	cArgs = append(cArgs, "-w")
	cArgs = append(cArgs, extraFlags...)
	cArgs = append(cArgs, "-o", mainObj, irFile)
	cmd := exec.Command(clangPath, cArgs...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("clang object compile failed: %w", err)
	}

	rtObj := runtimeInput
	if rtObj == runtimeFile {
		rtObj = filepath.Join(tmpDir, "bazic_runtime.o")
		rtArgs := []string{"-c", optFlag, "-std=c11", "-w"}
		if opts.Debug {
			rtArgs = append(rtArgs, "-g")
		}
		if sqliteEnabled {
			rtArgs = append(rtArgs, "-DBAZIC_SQLITE")
		}
		rtArgs = append(rtArgs, extraFlags...)
		rtArgs = append(rtArgs, "-o", rtObj, runtimeFile)
		if err := exec.Command(clangPath, rtArgs...).Run(); err != nil {
			return fmt.Errorf("clang runtime object compile failed: %w", err)
		}
	}

	arTool, err := findArchiver(clangPath)
	if err != nil {
		return err
	}
	_ = os.Remove(opts.Out)
	if err := os.MkdirAll(filepath.Dir(opts.Out), 0755); err != nil {
		return err
	}
	arArgs := []string{"rcs", opts.Out, mainObj, rtObj}
	arArgs = append(arArgs, nativeInputs.ObjectFiles...)
	arCmd := exec.Command(arTool, arArgs...)
	arCmd.Stdout = os.Stdout
	arCmd.Stderr = os.Stderr
	if err := arCmd.Run(); err != nil {
		return fmt.Errorf("archive staticlib failed: %w", err)
	}

	// Auto-generate matching C header (<out_stem>.h) for all exported pub functions.
	if merged, err := loadCheckedProgram(opts.Input, true); err == nil {
		hdr := generateCHeader(merged, "staticlib")
		ext := filepath.Ext(opts.Out)
		hdrPath := strings.TrimSuffix(opts.Out, ext) + ".h"
		if err := os.WriteFile(hdrPath, []byte(hdr), 0644); err != nil {
			return fmt.Errorf("write C header: %w", err)
		}
	}
	return nil
}

func buildLLVMSharedLib(opts BuildOptions, clangPath, irFile, runtimeFile, runtimeInput, optFlag string, extraFlags []string, sqliteEnabled bool, nativeInputs nativeBuildInputs) error {
	_ = os.Remove(opts.Out)
	if err := os.MkdirAll(filepath.Dir(opts.Out), 0755); err != nil {
		return err
	}
	args := []string{"-shared", optFlag}
	if opts.Debug {
		args = append(args, "-g")
	}
	rtArg := runtimeFile
	if runtime.GOOS == "windows" {
		rtArg = runtimeInput
	} else {
		args = append(args, "-fPIC")
	}
	if rtArg == runtimeFile {
		args = append(args, "-std=c11")
		if sqliteEnabled {
			args = append(args, "-DBAZIC_SQLITE")
		}
	}
	args = append(args, "-w", "-o", opts.Out)
	args = append(args, extraFlags...)
	args = append(args, irFile, rtArg)
	args = append(args, nativeInputs.ObjectFiles...)
	args = append(args, nativeInputs.LinkFlags...)
	if runtime.GOOS == "windows" {
		args = append(args, "-static-libgcc", "-Wl,--export-all-symbols", "-lwinhttp", "-lws2_32", "-lbcrypt", "-luser32", "-lgdi32", "-lcomctl32", "-lopengl32", "-lwinmm")
	} else {
		args = append(args, "-lcurl", "-lpthread", "-lm")
	}
	if sqliteEnabled {
		args = append(args, "-lsqlite3")
	}
	cmd := exec.Command(clangPath, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("clang sharedlib failed: %w", err)
	}
	if merged, err := loadCheckedProgram(opts.Input, true); err == nil {
		hdr := generateCHeader(merged, "sharedlib")
		ext := filepath.Ext(opts.Out)
		hdrPath := strings.TrimSuffix(opts.Out, ext) + ".h"
		if err := os.WriteFile(hdrPath, []byte(hdr), 0644); err != nil {
			return fmt.Errorf("write C header: %w", err)
		}
	}
	return nil
}

func findArchiver(clangPath string) (string, error) {
	dir := filepath.Dir(clangPath)
	exeSuffix := ""
	if runtime.GOOS == "windows" {
		exeSuffix = ".exe"
	}
	for _, name := range []string{"llvm-ar", "ar"} {
		candidate := filepath.Join(dir, name+exeSuffix)
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate, nil
		}
		if p, err := exec.LookPath(name); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("archiver tool (llvm-ar or ar) not found in toolchain")
}

func generateCHeader(prog *ast.Program, emitMode string) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("/* Auto-generated by Bazic-Lang compiler (--emit %s) */\n", emitMode))
	b.WriteString("#pragma once\n\n")
	b.WriteString("#include <stdint.h>\n")
	b.WriteString("#include <stdbool.h>\n\n")
	b.WriteString("#ifdef __cplusplus\nextern \"C\" {\n#endif\n\n")
	for _, decl := range prog.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || !fn.Public || fn.IsExtern || fn.Name == "main" || len(fn.TypeParams) > 0 {
			continue
		}
		cRet, ok := bazicToCType(fn.ReturnType, true)
		if !ok {
			continue
		}
		cParams := make([]string, 0, len(fn.Params))
		valid := true
		for _, p := range fn.Params {
			ct, ok := bazicToCType(p.Type, false)
			if !ok {
				valid = false
				break
			}
			cParams = append(cParams, ct+" "+p.Name)
		}
		if !valid {
			continue
		}
		paramStr := "void"
		if len(cParams) > 0 {
			paramStr = strings.Join(cParams, ", ")
		}
		sym := fn.InternalName
		if sym == "" {
			sym = fn.Name
		}
		b.WriteString(fmt.Sprintf("%s %s(%s);\n", cRet, sym, paramStr))
	}
	b.WriteString("\n#ifdef __cplusplus\n}\n#endif\n")
	return b.String()
}

func bazicToCType(t ast.Type, allowVoid bool) (string, bool) {
	switch t {
	case ast.TypeInt:
		return "int64_t", true
	case ast.TypeFloat:
		return "double", true
	case ast.TypeBool:
		return "bool", true
	case ast.TypeString:
		return "const char *", true
	case ast.TypeVoid:
		if allowVoid {
			return "void", true
		}
		return "", false
	default:
		return "", false
	}
}

func rejectUnsupportedLLVM(ir string) error {
	if strings.Contains(ir, "; skipping") || strings.Contains(ir, "; unsupported") {
		return fmt.Errorf("llvm backend: unsupported features detected; remove or use go backend")
	}
	return nil
}

func MaybeInjectTargetTriple(ir string) string {
	clangPath, err := findTool("clang", "BAZIC_CLANG")
	if err != nil {
		return ir
	}
	if triple, err := clangTargetTriple(clangPath); err == nil && triple != "" {
		return injectTargetTriple(ir, triple)
	}
	return ir
}

func InjectTargetTriple(ir string, triple string) string {
	if strings.TrimSpace(triple) == "" {
		return MaybeInjectTargetTriple(ir)
	}
	return injectTargetTriple(ir, triple)
}

func injectTargetTriple(ir string, triple string) string {
	line := fmt.Sprintf("target triple = \"%s\"", triple)
	if idx := strings.Index(ir, "target triple = "); idx != -1 {
		end := strings.Index(ir[idx:], "\n")
		if end == -1 {
			return ir[:idx] + line
		}
		return ir[:idx] + line + ir[idx+end:]
	}
	idx := strings.Index(ir, "source_filename")
	if idx == -1 {
		return line + "\n" + ir
	}
	end := strings.Index(ir[idx:], "\n")
	if end == -1 {
		return ir + "\n" + line + "\n"
	}
	pos := idx + end + 1
	return ir[:pos] + line + "\n" + ir[pos:]
}

func clangTargetTriple(path string) (string, error) {
	out, err := exec.Command(path, "-print-target-triple").CombinedOutput()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// RejectUnsupportedLLVM is used by CLI emit-llvm --check to surface unsupported features.
func RejectUnsupportedLLVM(ir string) error {
	return rejectUnsupportedLLVM(ir)
}

func projectRootFor(entry string) string {
	entryAbs, err := filepath.Abs(entry)
	if err != nil {
		return "."
	}
	entryDir := filepath.Dir(entryAbs)
	root, err := pkgm.FindProjectRoot(entryDir)
	if err == nil {
		return root
	}
	return entryDir
}

func resolveRuntimeFile(entry string) (string, error) {
	candidates := []string{
		filepath.Join(projectRootFor(entry), "runtime", "bazic_runtime.c"),
	}
	if v := strings.TrimSpace(os.Getenv("BAZIC_RUNTIME")); v != "" {
		candidates = append(candidates, v)
	}
	if v := strings.TrimSpace(os.Getenv("BAZIC_HOME")); v != "" {
		candidates = append(candidates, filepath.Join(v, "runtime", "bazic_runtime.c"))
	}
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(exeDir, "runtime", "bazic_runtime.c"),
			filepath.Join(exeDir, "..", "runtime", "bazic_runtime.c"),
		)
	}
	for _, c := range candidates {
		if c == "" {
			continue
		}
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			return c, nil
		}
	}
	return "", fmt.Errorf("runtime not found: expected runtime/bazic_runtime.c (set BAZIC_HOME or BAZIC_RUNTIME)")
}

func findTool(name string, env string) (string, error) {
	if env != "" {
		if v := strings.TrimSpace(os.Getenv(env)); v != "" {
			return v, nil
		}
	}
	binName := name
	if runtime.GOOS == "windows" && !strings.HasSuffix(strings.ToLower(binName), ".exe") {
		binName += ".exe"
	}
	// 1. Check bundled self-contained toolchain inside BAZIC_HOME or beside bazic.exe
	binNames := []string{binName}
	if runtime.GOOS == "windows" && strings.EqualFold(name, "clang") {
		binNames = append(binNames, "clang.cmd")
	}
	var bundledCandidates []string
	if home := strings.TrimSpace(os.Getenv("BAZIC_HOME")); home != "" {
		for _, bn := range binNames {
			bundledCandidates = append(bundledCandidates, filepath.Join(home, "toolchain", "bin", bn))
		}
	}
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		for _, bn := range binNames {
			bundledCandidates = append(bundledCandidates,
				filepath.Join(exeDir, "toolchain", "bin", bn),
				filepath.Join(exeDir, "..", "toolchain", "bin", bn),
			)
		}
	}
	for _, cand := range bundledCandidates {
		if fi, err := os.Stat(cand); err == nil && !fi.IsDir() {
			return cand, nil
		}
	}
	// 2. Check PATH
	if p, err := exec.LookPath(name); err == nil {
		return p, nil
	}
	// 3. Auto-detect standard Windows LLVM / MSYS2 clang locations even if not on PATH
	if runtime.GOOS == "windows" && strings.EqualFold(name, "clang") {
		for _, cand := range []string{
			`C:\msys64\ucrt64\bin\clang.exe`,
			`C:\Program Files\LLVM\bin\clang.exe`,
		} {
			if fi, err := os.Stat(cand); err == nil && !fi.IsDir() {
				return cand, nil
			}
		}
	}
	if env != "" {
		return "", fmt.Errorf("%s not found; install LLVM/clang (or place a bundled toolchain in $BAZIC_HOME/toolchain/bin) or set %s", name, env)
	}
	return "", fmt.Errorf("%s not found; install it and ensure it is on PATH", name)
}

func ensureClangVersion(path string) error {
	major, err := clangMajorVersion(path)
	if err != nil {
		return nil
	}
	if major > 0 && major < 15 {
		return fmt.Errorf("clang %d detected; LLVM backend requires clang 15+ (opaque pointers)", major)
	}
	return nil
}

func clangMajorVersion(path string) (int, error) {
	out, err := exec.Command(path, "--version").CombinedOutput()
	if err != nil {
		return 0, err
	}
	line := string(out)
	re := regexp.MustCompile(`(?m)(?:clang version|Apple clang version)\s+(\d+)`)
	m := re.FindStringSubmatch(line)
	if len(m) < 2 {
		return 0, fmt.Errorf("clang version parse failed")
	}
	v, err := strconv.Atoi(m[1])
	if err != nil {
		return 0, err
	}
	return v, nil
}

func ensureClangStdHeaders(path string) error {
	cmd := exec.Command(path, "-E", "-xc", "-")
	cmd.Stdin = strings.NewReader("#include <stdio.h>\n")
	out, err := cmd.CombinedOutput()
	if err == nil {
		return nil
	}
	msg := strings.TrimSpace(string(out))
	if msg == "" {
		msg = err.Error()
	}
	return fmt.Errorf("clang toolchain missing C headers; install Visual Studio Build Tools (C++ workload). clang output: %s", msg)
}

func buildArgs(outPath, goFile string) []string {
	return []string{
		"build",
		"-trimpath",
		"-ldflags", "-buildid=",
		"-o", outPath,
		goFile,
	}
}

func Run(input string) error {
	return RunWithOptions(RunOptions{Input: input, Backend: "go"})
}

type RunOptions struct {
	Input         string
	Backend       string
	Args          []string
	Debug         bool
	CheckOverflow bool
}

func RunWithOptions(opts RunOptions) error {
	tmpDir, err := os.MkdirTemp("", "bazic-run-*")
	if err != nil {
		return fmt.Errorf("create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)
	tmpExe := filepath.Join(tmpDir, "bazic-run.exe")
	if err := Build(BuildOptions{Input: opts.Input, Out: tmpExe, Target: "native", Backend: opts.Backend, Debug: opts.Debug, CheckOverflow: opts.CheckOverflow}); err != nil {
		return err
	}
	cmd := exec.Command(tmpExe, opts.Args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("run failed: %w", err)
	}
	return nil
}

type visitState int

const (
	visitUnseen visitState = iota
	visitActive
	visitDone
)

func loadFileRecursive(root, file string, merged *ast.Program, visited map[string]visitState, stack []string, isEntry bool, expectedPackage string, packageID string, packageVisibility map[string]bool) error {
	clean := filepath.Clean(file)
	switch visited[clean] {
	case visitDone:
		return nil
	case visitActive:
		return fmt.Errorf("import cycle detected: %s", formatImportCycle(stack, clean))
	}
	visited[clean] = visitActive
	stack = append(stack, clean)
	data, err := os.ReadFile(clean)
	if err != nil {
		return fmt.Errorf("read %s: %w", clean, err)
	}
	prog, err := parseSourceWithName(string(data), clean)
	if err != nil {
		return fmt.Errorf("parse %s: %w", clean, err)
	}
	if isEntry {
		instrumentStudioInspectAST(prog, clean)
	}
	filePackage, err := validateProgramPackage(prog, isEntry, expectedPackage)
	if err != nil {
		return err
	}
	explicitVisibility := programHasExplicitPublicDecls(prog)
	if packageID != "" {
		packageVisibility[packageID] = packageVisibility[packageID] || explicitVisibility
	}
	annotateProgramPackageID(prog, packageID)
	assignInternalSymbolNames(prog, packageID, expectedPackage == "")
	applyLegacyPackageVisibility(prog, isEntry, expectedPackage)
	for _, d := range prog.Decls {
		imp, ok := d.(*ast.ImportDecl)
		if !ok {
			continue
		}
		resolved, err := pkgm.ResolveImport(root, filepath.Dir(clean), imp.Path)
		if err != nil {
			return fmt.Errorf("resolve import '%s' in %s: %w", imp.Path, clean, err)
		}
		nextExpectedPackage := ""
		nextPackageID := packageID
		if strings.HasPrefix(imp.Path, ".") {
			if imp.Alias != "" {
				return renderProgramError(diag.New("import error", "relative imports cannot declare an alias; they merge into the current package", imp.Span()))
			}
			nextExpectedPackage = filePackage
		} else {
			nextPackageID = "pkg:" + imp.Path
		}
		if err := loadFileRecursive(root, resolved, merged, visited, stack, false, nextExpectedPackage, nextPackageID, packageVisibility); err != nil {
			return err
		}
		if !strings.HasPrefix(imp.Path, ".") {
			alias := imp.Path
			if imp.Alias != "" {
				alias = imp.Alias
			}
			if err := recordImportRef(merged, ast.ImportRef{
				OwnerPackageID:  packageID,
				Alias:           alias,
				Path:            imp.Path,
				TargetPackageID: nextPackageID,
				ExplicitAlias:   imp.ExplicitAlias,
				BareAllowed:     !imp.ExplicitAlias && !packageVisibility[nextPackageID],
			}); err != nil {
				return renderProgramError(diag.New("import error", err.Error(), imp.Span()))
			}
		}
	}
	for _, d := range prog.Decls {
		if _, isImport := d.(*ast.ImportDecl); isImport {
			continue
		}
		merged.Decls = append(merged.Decls, d)
	}
	visited[clean] = visitDone
	return nil
}

func validateProgramPackage(prog *ast.Program, isEntry bool, expectedPackage string) (string, error) {
	if prog == nil {
		return expectedPackage, nil
	}
	declaredPackage := ""
	if prog.Package != nil {
		declaredPackage = strings.TrimSpace(prog.Package.Name)
	}
	if isEntry {
		if declaredPackage == "" {
			declaredPackage = "main"
		}
		if declaredPackage != "main" {
			return "", renderProgramError(diag.New("package error", "entry file must declare 'package main'", prog.Package.Span()))
		}
		return declaredPackage, nil
	}
	if expectedPackage != "" && declaredPackage != "" && declaredPackage != expectedPackage {
		return "", renderProgramError(diag.New("package error", fmt.Sprintf("relative import package mismatch: expected package '%s' but found '%s'", expectedPackage, declaredPackage), prog.Package.Span()))
	}
	if expectedPackage == "" && declaredPackage == "main" {
		return "", renderProgramError(diag.New("package error", "imported packages must not declare 'package main'; reserve 'package main' for the entry file", prog.Package.Span()))
	}
	if expectedPackage != "" {
		declaredPackage = expectedPackage
	}
	for _, d := range prog.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Name != "main" {
			continue
		}
		return "", renderProgramError(diag.New("import error", "imported files must not declare 'main'; only the entry file may define the program entrypoint", fn.Span()))
	}
	return declaredPackage, nil
}

type topLevelSymbol struct {
	kind              string
	span              source.Span
	packageID         string
	allowCrossPackage bool
}

func validateMergedTopLevelSymbols(prog *ast.Program) error {
	if prog == nil {
		return nil
	}
	seen := map[string]topLevelSymbol{}
	for _, d := range prog.Decls {
		symbols := topLevelSymbolsForDecl(d)
		for _, sym := range symbols {
			prev, exists := seen[sym.name]
			if exists {
				if sym.allowCrossPackage && prev.allowCrossPackage && sym.packageID != "" && prev.packageID != "" && sym.packageID != prev.packageID {
					continue
				}
				msg := fmt.Sprintf(
					"duplicate top-level symbol '%s'; previously declared as %s in %s:%d:%d",
					sym.name,
					prev.kind,
					displaySourceFile(prev.span.Start.File),
					prev.span.Start.Line,
					prev.span.Start.Col,
				)
				return renderProgramError(diag.New("import error", msg, sym.span))
			}
			seen[sym.name] = topLevelSymbol{kind: sym.kind, span: sym.span, packageID: sym.packageID, allowCrossPackage: sym.allowCrossPackage}
		}
	}
	return nil
}

type namedTopLevelSymbol struct {
	name              string
	kind              string
	span              source.Span
	packageID         string
	allowCrossPackage bool
}

func topLevelSymbolsForDecl(d ast.Decl) []namedTopLevelSymbol {
	switch decl := d.(type) {
	case *ast.StructDecl:
		return []namedTopLevelSymbol{{name: decl.Name, kind: "struct", span: decl.Span(), packageID: decl.PackageID, allowCrossPackage: true}}
	case *ast.InterfaceDecl:
		return []namedTopLevelSymbol{{name: decl.Name, kind: "interface", span: decl.Span(), packageID: decl.PackageID, allowCrossPackage: true}}
	case *ast.EnumDecl:
		out := []namedTopLevelSymbol{{name: decl.Name, kind: "enum", span: decl.Span(), packageID: decl.PackageID, allowCrossPackage: true}}
		for _, variant := range decl.Variants {
			out = append(out, namedTopLevelSymbol{name: variant, kind: "enum variant", span: decl.Span(), packageID: decl.PackageID, allowCrossPackage: true})
		}
		return out
	case *ast.FuncDecl:
		return []namedTopLevelSymbol{{name: decl.Name, kind: "function", span: decl.Span(), packageID: decl.PackageID, allowCrossPackage: true}}
	case *ast.GlobalLetDecl:
		return []namedTopLevelSymbol{{name: decl.Name, kind: "global", span: decl.Span(), packageID: decl.PackageID, allowCrossPackage: true}}
	default:
		return nil
	}
}

func displaySourceFile(path string) string {
	if strings.TrimSpace(path) == "" {
		return "<unknown>"
	}
	return path
}

func recordImportRef(prog *ast.Program, ref ast.ImportRef) error {
	if prog == nil || ref.Alias == "" || ref.TargetPackageID == "" {
		return nil
	}
	for _, existing := range prog.Imports {
		if existing.OwnerPackageID == ref.OwnerPackageID && existing.Alias == ref.Alias {
			if existing.TargetPackageID == ref.TargetPackageID && existing.Path == ref.Path {
				return nil
			}
			return fmt.Errorf("duplicate import alias '%s'", ref.Alias)
		}
	}
	prog.Imports = append(prog.Imports, ref)
	return nil
}

func assignInternalSymbolNames(prog *ast.Program, packageID string, aliasImported bool) {
	if prog == nil {
		return
	}
	for _, decl := range prog.Decls {
		switch d := decl.(type) {
		case *ast.StructDecl:
			if aliasImported {
				d.InternalName = manglePackageTypeName(packageID, d.Name)
			} else if d.InternalName == "" {
				d.InternalName = d.Name
			}
		case *ast.InterfaceDecl:
			if aliasImported {
				d.InternalName = manglePackageTypeName(packageID, d.Name)
			} else if d.InternalName == "" {
				d.InternalName = d.Name
			}
		case *ast.EnumDecl:
			if aliasImported {
				d.InternalName = manglePackageTypeName(packageID, d.Name)
			} else if d.InternalName == "" {
				d.InternalName = d.Name
			}
		case *ast.FuncDecl:
			if d.IsExtern {
				d.InternalName = d.Name
			} else if aliasImported {
				d.InternalName = manglePackageSymbol(packageID, d.Name)
			} else if d.InternalName == "" {
				d.InternalName = d.Name
			}
		case *ast.GlobalLetDecl:
			if aliasImported {
				d.InternalName = manglePackageSymbol(packageID, d.Name)
			} else if d.InternalName == "" {
				d.InternalName = d.Name
			}
		}
	}
}

func manglePackageTypeName(packageID, name string) string {
	return manglePackageSymbol(packageID, name)
}

func manglePackageSymbol(packageID, name string) string {
	if packageID == "" {
		return name
	}
	clean := packageID
	clean = strings.ReplaceAll(clean, "pkg:", "pkg_")
	clean = strings.ReplaceAll(clean, "/", "_")
	clean = strings.ReplaceAll(clean, "\\", "_")
	clean = strings.ReplaceAll(clean, ":", "_")
	return "__" + clean + "__" + name
}

func formatImportCycle(stack []string, repeated string) string {
	start := 0
	for i, f := range stack {
		if f == repeated {
			start = i
			break
		}
	}
	parts := append([]string{}, stack[start:]...)
	parts = append(parts, repeated)
	for i := range parts {
		parts[i] = filepath.Base(parts[i])
	}
	return strings.Join(parts, " -> ")
}

func parseSource(src string) (*ast.Program, error) {
	return parseSourceWithName(src, "<input>")
}

func parseSourceWithName(src, sourceName string) (*ast.Program, error) {
	tokens, err := lexer.New(src).Tokenize()
	if err != nil {
		return nil, decorateSourceError(err, src, sourceName)
	}
	p, err := parser.New(tokens).ParseProgram()
	if err != nil {
		return nil, decorateSourceError(err, src, sourceName)
	}
	annotateProgramFile(p, sourceName)
	return p, nil
}

func decorateSourceError(err error, src, sourceName string) error {
	derr, ok := diag.Extract(err)
	if ok && derr.Span.Start.File != "" && derr.Span.Start.File != sourceName {
		if data, readErr := os.ReadFile(derr.Span.Start.File); readErr == nil {
			return diag.RenderWithSource(err, string(data), derr.Span.Start.File)
		}
	}
	return diag.RenderWithSource(err, src, sourceName)
}

func renderProgramError(err error) error {
	derr, ok := diag.Extract(err)
	if !ok {
		return err
	}
	file := strings.TrimSpace(derr.Span.Start.File)
	if file == "" {
		return err
	}
	data, readErr := os.ReadFile(file)
	if readErr != nil {
		return err
	}
	return diag.RenderWithSource(err, string(data), file)
}

func injectSafetyPrelude(p *ast.Program) {
	hasStruct := map[string]bool{}
	hasFunc := map[string]bool{}
	hasGlobal := map[string]bool{}
	for _, d := range p.Decls {
		if s, ok := d.(*ast.StructDecl); ok {
			hasStruct[s.Name] = true
		}
		if fn, ok := d.(*ast.FuncDecl); ok {
			hasFunc[fn.Name] = true
		}
		if g, ok := d.(*ast.GlobalLetDecl); ok {
			hasGlobal[g.Name] = true
		}
	}
	prelude := intrinsics.SafetyPreludeDecls(hasStruct, hasFunc, hasGlobal)
	if len(prelude) == 0 {
		return
	}
	p.Decls = append(prelude, p.Decls...)
}

func annotateProgramFile(p *ast.Program, file string) {
	if p == nil || file == "" {
		return
	}
	p.NodeInfo.Range = p.NodeInfo.Range.WithFile(file)
	if p.Package != nil {
		p.Package.NodeInfo.Range = p.Package.NodeInfo.Range.WithFile(file)
	}
	for _, decl := range p.Decls {
		annotateDeclFile(decl, file)
	}
}

func annotateProgramPackageID(p *ast.Program, packageID string) {
	if p == nil {
		return
	}
	for _, decl := range p.Decls {
		switch d := decl.(type) {
		case *ast.StructDecl:
			d.PackageID = packageID
		case *ast.InterfaceDecl:
			d.PackageID = packageID
		case *ast.ImplDecl:
			d.PackageID = packageID
		case *ast.EnumDecl:
			d.PackageID = packageID
		case *ast.FuncDecl:
			d.PackageID = packageID
		case *ast.GlobalLetDecl:
			d.PackageID = packageID
		}
	}
}

func applyLegacyPackageVisibility(p *ast.Program, isEntry bool, expectedPackage string) {
	if p == nil || isEntry || expectedPackage != "" || programHasExplicitPublicDecls(p) {
		return
	}
	for _, decl := range p.Decls {
		switch d := decl.(type) {
		case *ast.StructDecl:
			d.Public = true
		case *ast.InterfaceDecl:
			d.Public = true
		case *ast.EnumDecl:
			d.Public = true
		case *ast.FuncDecl:
			d.Public = true
		case *ast.GlobalLetDecl:
			d.Public = true
		}
	}
}

func programHasExplicitPublicDecls(p *ast.Program) bool {
	if p == nil {
		return false
	}
	for _, decl := range p.Decls {
		switch d := decl.(type) {
		case *ast.StructDecl:
			if d.Public {
				return true
			}
		case *ast.InterfaceDecl:
			if d.Public {
				return true
			}
		case *ast.EnumDecl:
			if d.Public {
				return true
			}
		case *ast.FuncDecl:
			if d.Public {
				return true
			}
		case *ast.GlobalLetDecl:
			if d.Public {
				return true
			}
		}
	}
	return false
}

func annotateDeclFile(d ast.Decl, file string) {
	switch decl := d.(type) {
	case *ast.ImportDecl:
		decl.NodeInfo.Range = decl.NodeInfo.Range.WithFile(file)
	case *ast.StructDecl:
		decl.NodeInfo.Range = decl.NodeInfo.Range.WithFile(file)
		for i := range decl.Fields {
			decl.Fields[i].Range = decl.Fields[i].Range.WithFile(file)
		}
	case *ast.InterfaceDecl:
		decl.NodeInfo.Range = decl.NodeInfo.Range.WithFile(file)
		for i := range decl.Methods {
			decl.Methods[i].Range = decl.Methods[i].Range.WithFile(file)
			for j := range decl.Methods[i].Params {
				decl.Methods[i].Params[j].Range = decl.Methods[i].Params[j].Range.WithFile(file)
			}
		}
	case *ast.ImplDecl:
		decl.NodeInfo.Range = decl.NodeInfo.Range.WithFile(file)
	case *ast.EnumDecl:
		decl.NodeInfo.Range = decl.NodeInfo.Range.WithFile(file)
	case *ast.FuncDecl:
		decl.NodeInfo.Range = decl.NodeInfo.Range.WithFile(file)
		for i := range decl.Params {
			decl.Params[i].Range = decl.Params[i].Range.WithFile(file)
		}
		annotateBlockFile(decl.Body, file)
	case *ast.GlobalLetDecl:
		decl.NodeInfo.Range = decl.NodeInfo.Range.WithFile(file)
		annotateExprFile(decl.Init, file)
	}
}

func annotateBlockFile(b *ast.BlockStmt, file string) {
	if b == nil {
		return
	}
	b.NodeInfo.Range = b.NodeInfo.Range.WithFile(file)
	for _, stmt := range b.Stmts {
		annotateStmtFile(stmt, file)
	}
}

func annotateStmtFile(s ast.Stmt, file string) {
	switch st := s.(type) {
	case *ast.BlockStmt:
		annotateBlockFile(st, file)
	case *ast.LetStmt:
		st.NodeInfo.Range = st.NodeInfo.Range.WithFile(file)
		annotateExprFile(st.Init, file)
	case *ast.AssignStmt:
		st.NodeInfo.Range = st.NodeInfo.Range.WithFile(file)
		annotateExprFile(st.Target, file)
		annotateExprFile(st.Value, file)
	case *ast.IfStmt:
		st.NodeInfo.Range = st.NodeInfo.Range.WithFile(file)
		annotateExprFile(st.Cond, file)
		annotateBlockFile(st.Then, file)
		annotateBlockFile(st.Else, file)
	case *ast.WhileStmt:
		st.NodeInfo.Range = st.NodeInfo.Range.WithFile(file)
		annotateExprFile(st.Cond, file)
		annotateBlockFile(st.Body, file)
	case *ast.MatchStmt:
		st.NodeInfo.Range = st.NodeInfo.Range.WithFile(file)
		annotateExprFile(st.Subject, file)
		for i := range st.Arms {
			st.Arms[i].Range = st.Arms[i].Range.WithFile(file)
			annotateExprFile(st.Arms[i].Guard, file)
			annotateBlockFile(st.Arms[i].Body, file)
		}
	case *ast.ReturnStmt:
		st.NodeInfo.Range = st.NodeInfo.Range.WithFile(file)
		annotateExprFile(st.Value, file)
	case *ast.ExprStmt:
		st.NodeInfo.Range = st.NodeInfo.Range.WithFile(file)
		annotateExprFile(st.Expr, file)
	}
}

func annotateExprFile(e ast.Expr, file string) {
	switch ex := e.(type) {
	case *ast.IdentExpr:
		ex.NodeInfo.Range = ex.NodeInfo.Range.WithFile(file)
	case *ast.IntExpr:
		ex.NodeInfo.Range = ex.NodeInfo.Range.WithFile(file)
	case *ast.FloatExpr:
		ex.NodeInfo.Range = ex.NodeInfo.Range.WithFile(file)
	case *ast.BoolExpr:
		ex.NodeInfo.Range = ex.NodeInfo.Range.WithFile(file)
	case *ast.StringExpr:
		ex.NodeInfo.Range = ex.NodeInfo.Range.WithFile(file)
	case *ast.NilExpr:
		ex.NodeInfo.Range = ex.NodeInfo.Range.WithFile(file)
	case *ast.UnaryExpr:
		ex.NodeInfo.Range = ex.NodeInfo.Range.WithFile(file)
		annotateExprFile(ex.Right, file)
	case *ast.BinaryExpr:
		ex.NodeInfo.Range = ex.NodeInfo.Range.WithFile(file)
		annotateExprFile(ex.Left, file)
		annotateExprFile(ex.Right, file)
	case *ast.CallExpr:
		ex.NodeInfo.Range = ex.NodeInfo.Range.WithFile(file)
		annotateExprFile(ex.Receiver, file)
		for _, arg := range ex.Args {
			annotateExprFile(arg, file)
		}
	case *ast.FieldAccessExpr:
		ex.NodeInfo.Range = ex.NodeInfo.Range.WithFile(file)
		annotateExprFile(ex.Object, file)
	case *ast.StructLitExpr:
		ex.NodeInfo.Range = ex.NodeInfo.Range.WithFile(file)
		for i := range ex.Fields {
			ex.Fields[i].Range = ex.Fields[i].Range.WithFile(file)
			annotateExprFile(ex.Fields[i].Value, file)
		}
	case *ast.MatchExpr:
		ex.NodeInfo.Range = ex.NodeInfo.Range.WithFile(file)
		annotateExprFile(ex.Subject, file)
		for i := range ex.Arms {
			ex.Arms[i].Range = ex.Arms[i].Range.WithFile(file)
			annotateExprFile(ex.Arms[i].Guard, file)
			annotateExprFile(ex.Arms[i].Value, file)
		}
	}
}
