package compiler

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"baziclang/internal/bindgen"
	"baziclang/internal/pkgm"
)

func TestNativeDepsAndBindgenEndToEnd(t *testing.T) {
	if _, err := findTool("clang", "BAZIC_CLANG"); err != nil {
		t.Skip("clang not available")
	}
	root, err := projectRoot()
	if err != nil {
		t.Fatalf("project root: %v", err)
	}
	t.Setenv("BAZIC_HOME", root)
	// Ensure zero manual BAZIC_CLANG_FLAGS are needed!
	t.Setenv("BAZIC_CLANG_FLAGS", "")

	appDir := t.TempDir()
	vendorDir := filepath.Join(appDir, "vendor", "fastvec")
	if err := os.MkdirAll(vendorDir, 0755); err != nil {
		t.Fatalf("mkdir vendor: %v", err)
	}

	header := `#ifndef FASTVEC_H
#define FASTVEC_H
#include <stdint.h>

int64_t fastvec_fma(int64_t a, int64_t b, int64_t c);
double fastvec_hypot_sq(double x, double y);
int64_t fastvec_cstr_len(const char *s);

#endif
`
	cSource := `#include "fastvec.h"
#include <string.h>

int64_t fastvec_fma(int64_t a, int64_t b, int64_t c) {
    return a * b + c;
}

double fastvec_hypot_sq(double x, double y) {
    return x * x + y * y;
}

int64_t fastvec_cstr_len(const char *s) {
    return s ? (int64_t)strlen(s) : 0;
}
`
	if err := os.WriteFile(filepath.Join(vendorDir, "fastvec.h"), []byte(header), 0644); err != nil {
		t.Fatalf("write fastvec.h: %v", err)
	}
	if err := os.WriteFile(filepath.Join(vendorDir, "fastvec.c"), []byte(cSource), 0644); err != nil {
		t.Fatalf("write fastvec.c: %v", err)
	}

	// Auto-generate Bazic FFI bindings directly from fastvec.h via bindgen
	gen, err := bindgen.Generate(header, bindgen.Options{HeaderName: "fastvec.h"})
	if err != nil {
		t.Fatalf("bindgen failed: %v", err)
	}
	if len(gen.Functions) != 3 {
		t.Fatalf("expected 3 generated bindings, got %d:\n%s", len(gen.Functions), gen.Code)
	}

	manifest := `[package]
name = "fastvec_app"
version = "0.1.0"
entry = "main.bz"

[native]
c_sources = ["vendor/fastvec/fastvec.c"]
include_dirs = ["vendor/fastvec"]
cflags = ["-O2"]
`
	if err := os.WriteFile(filepath.Join(appDir, "axiom.toml"), []byte(manifest), 0644); err != nil {
		t.Fatalf("write axiom.toml: %v", err)
	}

	mainSrc := gen.Code + `
fn main(): void {
    let a = fastvec_fma(7, 8, 4)
    let b = fastvec_hypot_sq(3.0, 4.0)
    let c = fastvec_cstr_len("BazicBindgen")
    println(str(a) + "|" + str(b) + "|" + str(c))
}
`
	mainPath := filepath.Join(appDir, "main.bz")
	if err := os.WriteFile(mainPath, []byte(mainSrc), 0644); err != nil {
		t.Fatalf("write main.bz: %v", err)
	}

	exePath := filepath.Join(appDir, "fastvec_app.exe")
	if err := Build(BuildOptions{
		Input:   mainPath,
		Out:     exePath,
		Target:  "native",
		Backend: "llvm",
	}); err != nil {
		t.Fatalf("llvm build with axiom.toml [native] failed: %v", err)
	}
	out, err := exec.Command(exePath).CombinedOutput()
	if err != nil {
		t.Fatalf("run fastvec_app failed: %v\n%s", err, string(out))
	}
	got := strings.TrimSpace(string(out))
	if got != "60|25|12" && got != "60|25.000000|12" {
		t.Fatalf("unexpected output: %q", got)
	}
}

func TestNativeDepsTransitiveFromAxiomPackage(t *testing.T) {
	if _, err := findTool("clang", "BAZIC_CLANG"); err != nil {
		t.Skip("clang not available")
	}
	root, err := projectRoot()
	if err != nil {
		t.Fatalf("project root: %v", err)
	}
	t.Setenv("BAZIC_HOME", root)
	t.Setenv("BAZIC_CLANG_FLAGS", "")

	// 1. Create a 3rd-party Bazic package bundling its own C source + [native] section
	pkgSrcDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(pkgSrcDir, "csrc"), 0755); err != nil {
		t.Fatalf("mkdir pkg csrc: %v", err)
	}
	pkgC := `#include <stdint.h>
int64_t thirdparty_cube(int64_t x) {
    return x * x * x;
}
`
	if err := os.WriteFile(filepath.Join(pkgSrcDir, "csrc", "cube.c"), []byte(pkgC), 0644); err != nil {
		t.Fatalf("write cube.c: %v", err)
	}
	pkgToml := `[package]
name = "fastcube"
version = "1.0.0"
entry = "main.bz"

[native]
c_sources = ["csrc/cube.c"]
`
	if err := os.WriteFile(filepath.Join(pkgSrcDir, "axiom.toml"), []byte(pkgToml), 0644); err != nil {
		t.Fatalf("write pkg axiom.toml: %v", err)
	}
	pkgBazic := `extern "C" fn thirdparty_cube(x: int): int

pub fn cube_plus_one(x: int): int {
    return thirdparty_cube(x) + 1
}
`
	if err := os.WriteFile(filepath.Join(pkgSrcDir, "main.bz"), []byte(pkgBazic), 0644); err != nil {
		t.Fatalf("write pkg main.bz: %v", err)
	}

	// 2. Create downstream app with NO [native] section of its own, depending on fastcube via axiom.toml
	appDir := t.TempDir()
	appToml := `[package]
name = "consumer_app"
version = "0.1.0"
entry = "main.bz"

[dependencies]
fastcube = { path = "` + filepath.ToSlash(pkgSrcDir) + `" }
`
	if err := os.WriteFile(filepath.Join(appDir, "axiom.toml"), []byte(appToml), 0644); err != nil {
		t.Fatalf("write app axiom.toml: %v", err)
	}
	if _, err := pkgm.AxiomInstall(appDir); err != nil {
		t.Fatalf("AxiomInstall failed: %v", err)
	}
	appMain := `import "fastcube"

fn main(): void {
    println(str(fastcube.cube_plus_one(5)))
}
`
	mainPath := filepath.Join(appDir, "main.bz")
	if err := os.WriteFile(mainPath, []byte(appMain), 0644); err != nil {
		t.Fatalf("write app main.bz: %v", err)
	}

	exePath := filepath.Join(appDir, "consumer_app.exe")
	if err := Build(BuildOptions{
		Input:   mainPath,
		Out:     exePath,
		Target:  "native",
		Backend: "llvm",
	}); err != nil {
		t.Fatalf("llvm build with transitive native dep failed: %v", err)
	}
	out, err := exec.Command(exePath).CombinedOutput()
	if err != nil {
		t.Fatalf("run consumer_app failed: %v\n%s", err, string(out))
	}
	if got := strings.TrimSpace(string(out)); got != "126" {
		t.Fatalf("expected 126, got %q", got)
	}
}
