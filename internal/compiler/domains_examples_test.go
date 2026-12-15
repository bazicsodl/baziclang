package compiler

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestDomainExamplesEndToEnd(t *testing.T) {
	root, err := projectRoot()
	if err != nil {
		t.Fatalf("project root: %v", err)
	}
	t.Setenv("BAZIC_HOME", root)

	t.Run("WebSSR_GoAndLLVM", func(t *testing.T) {
		entry := filepath.Join(root, "examples", "domains", "web_ssr", "app.bz")
		tmpDir := t.TempDir()

		// Verify Go backend
		goExe := filepath.Join(tmpDir, "web_ssr_go.exe")
		if err := Build(BuildOptions{Input: entry, Out: goExe, Target: "native", Backend: "go"}); err != nil {
			t.Fatalf("web_ssr go build failed: %v", err)
		}
		out, err := exec.Command(goExe).CombinedOutput()
		if err != nil || strings.TrimSpace(string(out)) != "WEB_SSR_OK" {
			t.Fatalf("web_ssr go run failed: err=%v out=%q", err, string(out))
		}

		// Verify LLVM backend when clang is present
		if _, err := findTool("clang", "BAZIC_CLANG"); err == nil {
			llvmExe := filepath.Join(tmpDir, "web_ssr_llvm.exe")
			if err := Build(BuildOptions{Input: entry, Out: llvmExe, Target: "native", Backend: "llvm"}); err != nil {
				t.Fatalf("web_ssr llvm build failed: %v", err)
			}
			out, err := exec.Command(llvmExe).CombinedOutput()
			if err != nil || strings.TrimSpace(string(out)) != "WEB_SSR_OK" {
				t.Fatalf("web_ssr llvm run failed: err=%v out=%q", err, string(out))
			}
		}
	})

	t.Run("AITensor_LLVM_CFFI", func(t *testing.T) {
		clangPath, err := findTool("clang", "BAZIC_CLANG")
		if err != nil {
			t.Skip("clang not available")
		}
		tmpDir := t.TempDir()
		cFile := filepath.Join(root, "examples", "domains", "ai_tensor", "kernels.c")
		cObj := filepath.Join(tmpDir, "kernels.o")
		if out, err := exec.Command(clangPath, "-c", "-O2", "-std=c11", "-o", cObj, cFile).CombinedOutput(); err != nil {
			t.Fatalf("compile ai_tensor kernels.c failed: %v\n%s", err, string(out))
		}
		t.Setenv("BAZIC_CLANG_FLAGS", cObj)
		exe := filepath.Join(tmpDir, "ai_tensor.exe")
		entry := filepath.Join(root, "examples", "domains", "ai_tensor", "main.bz")
		if err := Build(BuildOptions{Input: entry, Out: exe, Target: "native", Backend: "llvm"}); err != nil {
			t.Fatalf("ai_tensor llvm build failed: %v", err)
		}
		out, err := exec.Command(exe).CombinedOutput()
		if err != nil || strings.TrimSpace(string(out)) != "AI_TENSOR_OK:19" {
			t.Fatalf("ai_tensor run failed: err=%v out=%q", err, string(out))
		}
	})

	t.Run("MobileEmbed_StaticLib", func(t *testing.T) {
		clangPath, err := findTool("clang", "BAZIC_CLANG")
		if err != nil {
			t.Skip("clang not available")
		}
		if _, err := findArchiver(clangPath); err != nil {
			t.Skip("archiver not available")
		}
		tmpDir := t.TempDir()
		entry := filepath.Join(root, "examples", "domains", "mobile_embed", "core.bz")
		libPath := filepath.Join(tmpDir, "libbazic_core.a")
		if err := Build(BuildOptions{Input: entry, Out: libPath, Target: "native", Backend: "llvm", Emit: "staticlib"}); err != nil {
			t.Fatalf("mobile_embed staticlib build failed: %v", err)
		}
		hostC := `#include <stdio.h>
#include "libbazic_core.h"
int main(void) {
    printf("%lld|%lld|%.0f\n",
        (long long)bazic_core_version(),
        (long long)bazic_score_risk(750, 25),
        bazic_compound_balance(1000.0, 0.10, 2));
    return 0;
}
`
		hostFile := filepath.Join(tmpDir, "mobile_host.c")
		hostExe := filepath.Join(tmpDir, "mobile_host.exe")
		if err := os.WriteFile(hostFile, []byte(hostC), 0644); err != nil {
			t.Fatal(err)
		}
		linkArgs := []string{"-O2", "-I" + tmpDir, "-o", hostExe, hostFile, libPath}
		if runtime.GOOS == "windows" {
			linkArgs = append(linkArgs, "-lwinhttp", "-lws2_32", "-lbcrypt", "-luser32", "-lgdi32", "-lcomctl32")
		} else {
			linkArgs = append(linkArgs, "-lcurl", "-lpthread", "-lm")
		}
		if out, err := exec.Command(clangPath, linkArgs...).CombinedOutput(); err != nil {
			t.Fatalf("link mobile C host failed: %v\n%s", err, string(out))
		}
		out, err := exec.Command(hostExe).CombinedOutput()
		if err != nil || strings.TrimSpace(string(out)) != "100|650|1210" {
			t.Fatalf("mobile host run failed: err=%v out=%q", err, string(out))
		}
	})

	t.Run("RoboticsPID_LLVM_HAL_FFI", func(t *testing.T) {
		clangPath, err := findTool("clang", "BAZIC_CLANG")
		if err != nil {
			t.Skip("clang not available")
		}
		tmpDir := t.TempDir()
		cFile := filepath.Join(root, "examples", "domains", "robotics_control", "sensor_hal.c")
		cObj := filepath.Join(tmpDir, "sensor_hal.o")
		if out, err := exec.Command(clangPath, "-c", "-O2", "-std=c11", "-o", cObj, cFile).CombinedOutput(); err != nil {
			t.Fatalf("compile sensor_hal.c failed: %v\n%s", err, string(out))
		}
		t.Setenv("BAZIC_CLANG_FLAGS", cObj)
		exe := filepath.Join(tmpDir, "robotics_pid.exe")
		entry := filepath.Join(root, "examples", "domains", "robotics_control", "controller.bz")
		if err := Build(BuildOptions{Input: entry, Out: exe, Target: "native", Backend: "llvm"}); err != nil {
			t.Fatalf("robotics controller llvm build failed: %v", err)
		}
		out, err := exec.Command(exe).CombinedOutput()
		if err != nil || strings.TrimSpace(string(out)) != "ROBOTICS_PID_CONVERGED" {
			t.Fatalf("robotics controller run failed: err=%v out=%q", err, string(out))
		}
	})

	t.Run("NativeFullStackWebApp_GoAndLLVM", func(t *testing.T) {
		entry := filepath.Join(root, "examples", "native_webapp", "main.bz")
		tmpDir := t.TempDir()
		goExe := filepath.Join(tmpDir, "native_webapp_go.exe")
		if err := Build(BuildOptions{Input: entry, Out: goExe, Target: "native", Backend: "go"}); err != nil {
			t.Fatalf("native_webapp go build failed: %v", err)
		}
		if out, err := exec.Command(goExe, "--verify").CombinedOutput(); err != nil || strings.TrimSpace(string(out)) != "NATIVE_WEBAPP_OK" {
			t.Fatalf("native_webapp go verify failed: err=%v out=%q", err, string(out))
		}
		if _, err := findTool("clang", "BAZIC_CLANG"); err == nil {
			llvmExe := filepath.Join(tmpDir, "native_webapp_llvm.exe")
			if err := Build(BuildOptions{Input: entry, Out: llvmExe, Target: "native", Backend: "llvm"}); err != nil {
				t.Fatalf("native_webapp llvm build failed: %v", err)
			}
			if out, err := exec.Command(llvmExe, "--verify").CombinedOutput(); err != nil || strings.TrimSpace(string(out)) != "NATIVE_WEBAPP_OK" {
				t.Fatalf("native_webapp llvm verify failed: err=%v out=%q", err, string(out))
			}
		}
	})

	t.Run("NativeWin32DesktopGUI_GoAndLLVM", func(t *testing.T) {
		entry := filepath.Join(root, "examples", "native_desktop", "main.bz")
		tmpDir := t.TempDir()
		goExe := filepath.Join(tmpDir, "native_desktop_go.exe")
		if err := Build(BuildOptions{Input: entry, Out: goExe, Target: "native", Backend: "go"}); err != nil {
			t.Fatalf("native_desktop go build failed: %v", err)
		}
		if out, err := exec.Command(goExe, "--verify").CombinedOutput(); err != nil || strings.TrimSpace(string(out)) != "NATIVE_DESKTOP_OK" {
			t.Fatalf("native_desktop go verify failed: err=%v out=%q", err, string(out))
		}
		if _, err := findTool("clang", "BAZIC_CLANG"); err == nil {
			llvmExe := filepath.Join(tmpDir, "native_desktop_llvm.exe")
			if err := Build(BuildOptions{Input: entry, Out: llvmExe, Target: "native", Backend: "llvm"}); err != nil {
				t.Fatalf("native_desktop llvm build failed: %v", err)
			}
			if out, err := exec.Command(llvmExe, "--verify").CombinedOutput(); err != nil || strings.TrimSpace(string(out)) != "NATIVE_DESKTOP_OK" {
				t.Fatalf("native_desktop llvm verify failed: err=%v out=%q", err, string(out))
			}
		}
	})
}
