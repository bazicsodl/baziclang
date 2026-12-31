package compiler

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"baziclang/internal/codegenllvm"
)

func TestLLVMExternCFFI(t *testing.T) {
	clangPath, err := findTool("clang", "BAZIC_CLANG")
	if err != nil {
		t.Skip("clang not available")
	}
	root, err := projectRoot()
	if err != nil {
		t.Fatalf("project root: %v", err)
	}
	t.Setenv("BAZIC_HOME", root)

	tmpDir := t.TempDir()
	cSrc := `#include <stdint.h>
#include <stdbool.h>
#include <string.h>

int64_t bazic_c_fma(int64_t a, int64_t b, int64_t c) {
    return a * b + c;
}

double bazic_c_dot2(double x1, double y1, double x2, double y2) {
    return x1 * x2 + y1 * y2;
}

int64_t bazic_c_strlen(const char *s) {
    return s ? (int64_t)strlen(s) : 0;
}
`
	cFile := filepath.Join(tmpDir, "kernels.c")
	cObj := filepath.Join(tmpDir, "kernels.o")
	if err := os.WriteFile(cFile, []byte(cSrc), 0644); err != nil {
		t.Fatalf("write cFile: %v", err)
	}
	if out, err := exec.Command(clangPath, "-c", "-O2", "-o", cObj, cFile).CombinedOutput(); err != nil {
		t.Fatalf("compile C FFI object failed: %v\n%s", err, string(out))
	}

	bzSrc := `extern "C" fn bazic_c_fma(a: int, b: int, c: int): int
extern "C" fn bazic_c_dot2(x1: float, y1: float, x2: float, y2: float): float
extern "C" fn bazic_c_strlen(s: string): int

fn main(): void {
    let r1 = bazic_c_fma(6, 7, 10)
    let r2 = bazic_c_dot2(3.0, 4.0, 3.0, 4.0)
    let r3 = bazic_c_strlen("BazicFFI")
    println(str(r1) + "|" + str(r2) + "|" + str(r3))
}
`
	bzFile := filepath.Join(tmpDir, "ffi_demo.bz")
	if err := os.WriteFile(bzFile, []byte(bzSrc), 0644); err != nil {
		t.Fatalf("write bzFile: %v", err)
	}

	t.Setenv("BAZIC_CLANG_FLAGS", cObj)
	exePath := filepath.Join(tmpDir, "ffi_demo.exe")
	if err := Build(BuildOptions{
		Input:   bzFile,
		Out:     exePath,
		Target:  "native",
		Backend: "llvm",
	}); err != nil {
		t.Fatalf("llvm build with C FFI failed: %v", err)
	}
	out, err := exec.Command(exePath).CombinedOutput()
	if err != nil {
		t.Fatalf("run FFI binary failed: %v\n%s", err, string(out))
	}
	got := strings.TrimSpace(string(out))
	if got != "52|25|8" && got != "52|25.000000|8" {
		t.Fatalf("unexpected FFI output: %q", got)
	}
}

func TestLLVMStaticLibAndCHeaderInterop(t *testing.T) {
	clangPath, err := findTool("clang", "BAZIC_CLANG")
	if err != nil {
		t.Skip("clang not available")
	}
	if _, err := findArchiver(clangPath); err != nil {
		t.Skip("archiver not available")
	}
	root, err := projectRoot()
	if err != nil {
		t.Fatalf("project root: %v", err)
	}
	t.Setenv("BAZIC_HOME", root)

	tmpDir := t.TempDir()
	bzLib := `pub fn bazic_fib(n: int): int {
    if n <= 1 {
        return n
    }
    return bazic_fib(n - 1) + bazic_fib(n - 2)
}

pub fn bazic_hypot_sq(x: float, y: float): float {
    return x * x + y * y
}
`
	bzFile := filepath.Join(tmpDir, "mathlib.bz")
	if err := os.WriteFile(bzFile, []byte(bzLib), 0644); err != nil {
		t.Fatalf("write bzLib: %v", err)
	}
	libPath := filepath.Join(tmpDir, "libbazmath.a")
	if err := Build(BuildOptions{
		Input:   bzFile,
		Out:     libPath,
		Target:  "native",
		Backend: "llvm",
		Emit:    "staticlib",
	}); err != nil {
		t.Fatalf("staticlib build failed: %v", err)
	}

	hdrPath := filepath.Join(tmpDir, "libbazmath.h")
	hdrBytes, err := os.ReadFile(hdrPath)
	if err != nil {
		t.Fatalf("expected generated C header %s: %v", hdrPath, err)
	}
	hdr := string(hdrBytes)
	if !strings.Contains(hdr, "int64_t bazic_fib(int64_t n);") || !strings.Contains(hdr, "double bazic_hypot_sq(double x, double y);") {
		t.Fatalf("unexpected generated C header:\n%s", hdr)
	}

	// Build a real C host executable that #includes libbazmath.h and links libbazmath.a!
	hostC := `#include <stdio.h>
#include "libbazmath.h"

int main(void) {
    int64_t f = bazic_fib(10);
    double h = bazic_hypot_sq(3.0, 4.0);
    printf("%lld|%.0f\n", (long long)f, h);
    return 0;
}
`
	hostFile := filepath.Join(tmpDir, "host.c")
	hostExe := filepath.Join(tmpDir, "host.exe")
	if err := os.WriteFile(hostFile, []byte(hostC), 0644); err != nil {
		t.Fatalf("write host.c: %v", err)
	}
	linkArgs := []string{"-O2", "-I" + tmpDir, "-o", hostExe, hostFile, libPath}
	if runtime.GOOS == "windows" {
		linkArgs = append(linkArgs, "-lwinhttp", "-lws2_32", "-lbcrypt", "-luser32", "-lgdi32", "-lcomctl32")
	} else {
		linkArgs = append(linkArgs, "-lcurl", "-lpthread", "-lm")
	}
	if out, err := exec.Command(clangPath, linkArgs...).CombinedOutput(); err != nil {
		t.Fatalf("link C host against Bazic staticlib failed: %v\n%s", err, string(out))
	}
	out, err := exec.Command(hostExe).CombinedOutput()
	if err != nil {
		t.Fatalf("run C host failed: %v\n%s", err, string(out))
	}
	if strings.TrimSpace(string(out)) != "55|25" {
		t.Fatalf("unexpected C host output: %q", string(out))
	}
}

func TestBuildWasmTarget(t *testing.T) {
	tmpDir := t.TempDir()
	src := `fn main(): void {
    let x = 21 * 2
    println(str(x))
}
`
	entry := filepath.Join(tmpDir, "wasm_app.bz")
	if err := os.WriteFile(entry, []byte(src), 0644); err != nil {
		t.Fatalf("write wasm_app.bz: %v", err)
	}
	outWasm := filepath.Join(tmpDir, "app.wasm")
	if err := Build(BuildOptions{
		Input:   entry,
		Out:     outWasm,
		Target:  "wasm",
		Backend: "go",
	}); err != nil {
		t.Fatalf("wasm build failed: %v", err)
	}
	data, err := os.ReadFile(outWasm)
	if err != nil {
		t.Fatalf("read wasm: %v", err)
	}
	magic := []byte{0x00, 0x61, 0x73, 0x6d, 0x01, 0x00, 0x00, 0x00}
	if len(data) < 8 || !bytes.Equal(data[:8], magic) {
		t.Fatalf("invalid WASM binary header: got %x", data[:min(8, len(data))])
	}
}

func TestLLVMSharedLibDynamicLoad(t *testing.T) {
	clangPath, err := findTool("clang", "BAZIC_CLANG")
	if err != nil {
		t.Skip("clang not available")
	}
	root, err := projectRoot()
	if err != nil {
		t.Fatalf("project root: %v", err)
	}
	t.Setenv("BAZIC_HOME", root)

	tmpDir := t.TempDir()
	bzLib := `pub fn bazic_fib(n: int): int {
    if n <= 1 {
        return n
    }
    return bazic_fib(n - 1) + bazic_fib(n - 2)
}

pub fn bazic_add(a: int, b: int): int {
    return a + b
}
`
	bzFile := filepath.Join(tmpDir, "shared_math.bz")
	if err := os.WriteFile(bzFile, []byte(bzLib), 0644); err != nil {
		t.Fatalf("write shared_math.bz: %v", err)
	}
	ext := ".so"
	if runtime.GOOS == "windows" {
		ext = ".dll"
	} else if runtime.GOOS == "darwin" {
		ext = ".dylib"
	}
	libPath := filepath.Join(tmpDir, "bazmath"+ext)
	if err := Build(BuildOptions{
		Input:   bzFile,
		Out:     libPath,
		Target:  "native",
		Backend: "llvm",
		Emit:    "sharedlib",
	}); err != nil {
		t.Fatalf("sharedlib build failed: %v", err)
	}

	hdrPath := filepath.Join(tmpDir, "bazmath.h")
	hdrBytes, err := os.ReadFile(hdrPath)
	if err != nil {
		t.Fatalf("expected generated C header %s: %v", hdrPath, err)
	}
	if !strings.Contains(string(hdrBytes), "int64_t bazic_fib(int64_t n);") || !strings.Contains(string(hdrBytes), "int64_t bazic_add(int64_t a, int64_t b);") {
		t.Fatalf("unexpected generated sharedlib header:\n%s", string(hdrBytes))
	}

	var hostC string
	if runtime.GOOS == "windows" {
		hostC = `#include <stdio.h>
#include <stdint.h>
#include <windows.h>
typedef int64_t (*fib_fn)(int64_t);
typedef int64_t (*add_fn)(int64_t, int64_t);
int main(int argc, char **argv) {
    HMODULE mod = LoadLibraryA(argv[1]);
    if (!mod) { fprintf(stderr, "LoadLibraryA failed\n"); return 1; }
    fib_fn fib = (fib_fn)GetProcAddress(mod, "bazic_fib");
    add_fn add = (add_fn)GetProcAddress(mod, "bazic_add");
    if (!fib || !add) { fprintf(stderr, "GetProcAddress failed\n"); return 2; }
    printf("%lld|%lld\n", (long long)fib(10), (long long)add(19, 23));
    FreeLibrary(mod);
    return 0;
}
`
	} else {
		hostC = `#include <stdio.h>
#include <stdint.h>
#include <dlfcn.h>
typedef int64_t (*fib_fn)(int64_t);
typedef int64_t (*add_fn)(int64_t, int64_t);
int main(int argc, char **argv) {
    void *mod = dlopen(argv[1], RTLD_NOW);
    if (!mod) { fprintf(stderr, "dlopen failed: %s\n", dlerror()); return 1; }
    fib_fn fib = (fib_fn)dlsym(mod, "bazic_fib");
    add_fn add = (add_fn)dlsym(mod, "bazic_add");
    if (!fib || !add) { fprintf(stderr, "dlsym failed\n"); return 2; }
    printf("%lld|%lld\n", (long long)fib(10), (long long)add(19, 23));
    dlclose(mod);
    return 0;
}
`
	}
	hostFile := filepath.Join(tmpDir, "dlhost.c")
	hostExe := filepath.Join(tmpDir, "dlhost.exe")
	if err := os.WriteFile(hostFile, []byte(hostC), 0644); err != nil {
		t.Fatalf("write dlhost.c: %v", err)
	}
	args := []string{"-O2", "-o", hostExe, hostFile}
	if runtime.GOOS != "windows" {
		args = append(args, "-ldl")
	}
	if out, err := exec.Command(clangPath, args...).CombinedOutput(); err != nil {
		t.Fatalf("compile dynamic loader host failed: %v\n%s", err, string(out))
	}
	out, err := exec.Command(hostExe, libPath).CombinedOutput()
	if err != nil {
		t.Fatalf("run dynamic loader host failed: %v\n%s", err, string(out))
	}
	if strings.TrimSpace(string(out)) != "55|42" {
		t.Fatalf("unexpected sharedlib dynamic load output: %q", string(out))
	}
}

func TestLLVMWasm32TargetIR(t *testing.T) {
	tmpDir := t.TempDir()
	src := `pub fn wasm_add(a: int, b: int): int {
    return a + b
}

pub fn wasm_fact(n: int): int {
    let acc = 1
    let i = 2
    while i <= n {
        acc = acc * i
        i = i + 1
    }
    return acc
}
`
	bzFile := filepath.Join(tmpDir, "wasm_mod.bz")
	if err := os.WriteFile(bzFile, []byte(src), 0644); err != nil {
		t.Fatalf("write wasm_mod.bz: %v", err)
	}
	ir, err := CompileLibraryToLLVMWithOptions(bzFile, codegenllvm.Options{SourceFile: bzFile})
	if err != nil {
		t.Fatalf("CompileLibraryToLLVMWithOptions failed: %v", err)
	}
	ir = InjectTargetTriple(ir, "wasm32-unknown-unknown")
	if err := RejectUnsupportedLLVM(ir); err != nil {
		t.Fatalf("unsupported LLVM IR in wasm32 module: %v", err)
	}
	if !strings.Contains(ir, `target triple = "wasm32-unknown-unknown"`) {
		t.Fatalf("expected wasm32 target triple in IR")
	}
	if !strings.Contains(ir, "define i64 @wasm_add(i64") || !strings.Contains(ir, "define i64 @wasm_fact(i64") {
		t.Fatalf("expected exported wasm functions in IR")
	}
}
