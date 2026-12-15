package compiler

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"baziclang/internal/pkgm"
)

type nativeBuildInputs struct {
	ObjectFiles []string
	LinkFlags   []string
	CacheSalt   string
}

func prepareNativeBuildInputs(inputPath, clangPath, optFlag string, debug bool, forSharedLib bool) (nativeBuildInputs, error) {
	var out nativeBuildInputs
	absIn, err := filepath.Abs(inputPath)
	if err != nil {
		return out, nil
	}
	startDir := absIn
	if info, statErr := os.Stat(startDir); statErr == nil && !info.IsDir() {
		startDir = filepath.Dir(startDir)
	}
	root, err := pkgm.FindProjectRoot(startDir)
	if err != nil || root == "" {
		return out, nil
	}
	cfg, err := pkgm.CollectNativeBuildConfig(root)
	if err != nil {
		return out, fmt.Errorf("load [native] build config: %w", err)
	}
	if cfg.IsEmpty() {
		return out, nil
	}

	cCompileFlags := make([]string, 0, len(cfg.IncludeDirs)+len(cfg.CFlags)+4)
	for _, inc := range cfg.IncludeDirs {
		cCompileFlags = append(cCompileFlags, "-I"+inc)
	}
	cCompileFlags = append(cCompileFlags, cfg.CFlags...)

	for _, ld := range cfg.LibDirs {
		out.LinkFlags = append(out.LinkFlags, "-L"+ld)
	}
	for _, lib := range cfg.Libs {
		if strings.HasPrefix(lib, "-") || filepath.IsAbs(lib) || strings.ContainsAny(lib, `/\`) {
			out.LinkFlags = append(out.LinkFlags, lib)
		} else {
			out.LinkFlags = append(out.LinkFlags, "-l"+lib)
		}
	}
	out.LinkFlags = append(out.LinkFlags, cfg.LDFlags...)

	if len(cfg.PkgConfig) > 0 {
		pkgFlags, pkgLibs, err := resolvePkgConfig(cfg.PkgConfig)
		if err != nil {
			return out, err
		}
		cCompileFlags = append(cCompileFlags, pkgFlags...)
		out.LinkFlags = append(out.LinkFlags, pkgLibs...)
	}

	saltHash := sha256.New()
	for _, f := range out.LinkFlags {
		saltHash.Write([]byte("L:" + f + "\n"))
	}

	if len(cfg.CSources) > 0 {
		cacheDir := filepath.Join(os.TempDir(), "bazic-native-cache")
		if err := os.MkdirAll(cacheDir, 0755); err != nil {
			return out, fmt.Errorf("create native object cache: %w", err)
		}
		for _, srcPath := range cfg.CSources {
			objPath, srcHash, err := compileOrReuseNativeSource(clangPath, srcPath, cacheDir, optFlag, debug, forSharedLib, cCompileFlags)
			if err != nil {
				return out, err
			}
			out.ObjectFiles = append(out.ObjectFiles, objPath)
			saltHash.Write([]byte("O:" + objPath + ":" + srcHash + "\n"))
		}
	}

	out.CacheSalt = hex.EncodeToString(saltHash.Sum(nil))[:24]
	return out, nil
}

func compileOrReuseNativeSource(clangPath, srcPath, cacheDir, optFlag string, debug, forSharedLib bool, cCompileFlags []string) (string, string, error) {
	data, err := os.ReadFile(srcPath)
	if err != nil {
		return "", "", fmt.Errorf("read native source %q: %w", srcPath, err)
	}
	h := sha256.New()
	h.Write(data)
	h.Write([]byte("|" + clangPath + "|" + optFlag + "|" + strconv.FormatBool(debug) + "|" + strconv.FormatBool(forSharedLib) + "|" + strings.Join(cCompileFlags, " ") + "|" + runtime.GOOS + "|" + runtime.GOARCH))
	key := hex.EncodeToString(h.Sum(nil))[:24]
	objPath := filepath.Join(cacheDir, "nat-"+key+".o")
	if info, err := os.Stat(objPath); err == nil && info.Size() > 0 {
		return objPath, key, nil
	}

	tmpObj := fmt.Sprintf("%s.tmp.%d", objPath, os.Getpid())
	args := []string{"-c", optFlag}
	if debug {
		args = append(args, "-g")
	}
	if forSharedLib && runtime.GOOS != "windows" {
		args = append(args, "-fPIC")
	}
	args = append(args, cCompileFlags...)
	args = append(args, "-o", tmpObj, srcPath)

	tool := clangPath
	ext := strings.ToLower(filepath.Ext(srcPath))
	if ext == ".cpp" || ext == ".cc" || ext == ".cxx" {
		args = append([]string{"-x", "c++"}, args...)
	}
	cmd := exec.Command(tool, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		_ = os.Remove(tmpObj)
		return "", "", fmt.Errorf("compile native source %q failed: %w", srcPath, err)
	}
	if err := os.Rename(tmpObj, objPath); err != nil {
		_ = os.Remove(tmpObj)
		if info, statErr := os.Stat(objPath); statErr == nil && info.Size() > 0 {
			return objPath, key, nil
		}
		return "", "", err
	}
	return objPath, key, nil
}

func resolvePkgConfig(pkgs []string) ([]string, []string, error) {
	pkgCfgPath, err := exec.LookPath("pkg-config")
	if err != nil {
		return nil, nil, fmt.Errorf("axiom.toml [native].pkg_config requires pkg-config on PATH (requested: %s)", strings.Join(pkgs, ", "))
	}
	cOut, err := exec.Command(pkgCfgPath, append([]string{"--cflags"}, pkgs...)...).Output()
	if err != nil {
		return nil, nil, fmt.Errorf("pkg-config --cflags %s failed: %w", strings.Join(pkgs, " "), err)
	}
	lOut, err := exec.Command(pkgCfgPath, append([]string{"--libs"}, pkgs...)...).Output()
	if err != nil {
		return nil, nil, fmt.Errorf("pkg-config --libs %s failed: %w", strings.Join(pkgs, " "), err)
	}
	return strings.Fields(string(cOut)), strings.Fields(string(lOut)), nil
}
