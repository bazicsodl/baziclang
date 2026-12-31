package cli

import (
	"archive/tar"
	"archive/zip"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const portableToolchainVersion = "0.13.0"

func bazicHomeDir() string {
	if h := strings.TrimSpace(os.Getenv("BAZIC_HOME")); h != "" {
		return h
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, ".bazic")
	}
	return ".bazic"
}

func bundledClangPath() string {
	home := bazicHomeDir()
	candidates := []string{
		filepath.Join(home, "toolchain", "bin", "clang"),
		filepath.Join(home, "toolchain", "bin", "clang.exe"),
		filepath.Join(home, "toolchain", "bin", "clang.cmd"),
	}
	if exe, err := os.Executable(); err == nil {
		d := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(d, "toolchain", "bin", "clang"),
			filepath.Join(d, "toolchain", "bin", "clang.exe"),
			filepath.Join(d, "toolchain", "bin", "clang.cmd"),
			filepath.Join(d, "..", "toolchain", "bin", "clang"),
			filepath.Join(d, "..", "toolchain", "bin", "clang.exe"),
			filepath.Join(d, "..", "toolchain", "bin", "clang.cmd"),
		)
	}
	for _, c := range candidates {
		if fi, err := os.Stat(c); err == nil && !fi.IsDir() {
			return c
		}
	}
	return ""
}

func toolchainCmd(binaryName string, args []string) int {
	if len(args) == 0 || args[0] == "status" {
		if v := strings.TrimSpace(os.Getenv("BAZIC_CLANG")); v != "" {
			fmt.Printf("Toolchain active (BAZIC_CLANG): %s\n", v)
			return 0
		}
		if b := bundledClangPath(); b != "" {
			fmt.Printf("Toolchain active (self-contained bundle): %s\n", b)
			return 0
		}
		if p, err := exec.LookPath("clang"); err == nil {
			fmt.Printf("Toolchain active (system PATH): %s\n", p)
			return 0
		}
		fmt.Printf("No native LLVM/Clang toolchain found.\nRun `%s toolchain install` to install a self-contained portable toolchain (no admin rights, no Go, no Visual Studio).\n", binaryName)
		return 1
	}
	if args[0] == "install" {
		if err := installPortableToolchain(); err != nil {
			return die(err.Error())
		}
		return 0
	}
	return die(fmt.Sprintf("usage: %s toolchain [status|install]", binaryName))
}

func portableZigURL() (string, string, error) {
	osPart := runtime.GOOS
	archPart := runtime.GOARCH
	switch archPart {
	case "amd64":
		archPart = "x86_64"
	case "arm64":
		archPart = "aarch64"
	default:
		return "", "", fmt.Errorf("unsupported CPU architecture for portable toolchain: %s", archPart)
	}
	switch osPart {
	case "windows":
		name := fmt.Sprintf("zig-windows-%s-%s.zip", archPart, portableToolchainVersion)
		return "https://ziglang.org/download/" + portableToolchainVersion + "/" + name, "zip", nil
	case "linux":
		name := fmt.Sprintf("zig-linux-%s-%s.tar.xz", archPart, portableToolchainVersion)
		return "https://ziglang.org/download/" + portableToolchainVersion + "/" + name, "tar.xz", nil
	case "darwin":
		name := fmt.Sprintf("zig-macos-%s-%s.tar.xz", archPart, portableToolchainVersion)
		return "https://ziglang.org/download/" + portableToolchainVersion + "/" + name, "tar.xz", nil
	default:
		return "", "", fmt.Errorf("unsupported OS for portable toolchain: %s", osPart)
	}
}

func installPortableToolchain() error {
	url, kind, err := portableZigURL()
	if err != nil {
		return err
	}
	home := bazicHomeDir()
	tcRoot := filepath.Join(home, "toolchain")
	binDir := filepath.Join(tcRoot, "bin")
	zigDir := filepath.Join(tcRoot, "zig")
	if err := os.MkdirAll(binDir, 0755); err != nil {
		return err
	}

	fmt.Printf("Downloading self-contained LLVM/Clang+LLD toolchain (%s)...\n", url)
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("download toolchain failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("download toolchain failed: HTTP %d", resp.StatusCode)
	}

	tmpArchive, err := os.CreateTemp("", "bazic-toolchain-*."+kind)
	if err != nil {
		return err
	}
	tmpPath := tmpArchive.Name()
	defer os.Remove(tmpPath)
	if _, err := io.Copy(tmpArchive, resp.Body); err != nil {
		_ = tmpArchive.Close()
		return err
	}
	_ = tmpArchive.Close()

	_ = os.RemoveAll(zigDir)
	if err := os.MkdirAll(zigDir, 0755); err != nil {
		return err
	}
	fmt.Printf("Extracting self-contained toolchain into %s...\n", zigDir)
	if kind == "zip" {
		if err := extractZipStripTop(tmpPath, zigDir); err != nil {
			return err
		}
		zigExe := filepath.Join(zigDir, "zig.exe")
		shim := filepath.Join(binDir, "clang.cmd")
		script := fmt.Sprintf("@echo off\r\n\"%s\" cc %%*\r\n", zigExe)
		if err := os.WriteFile(shim, []byte(script), 0755); err != nil {
			return err
		}
		fmt.Printf("Self-contained Bazic toolchain ready at %s\n", shim)
		return nil
	}

	// Linux / macOS: extract tar.xz via system tar
	cmd := exec.Command("tar", "-xf", tmpPath, "--strip-components=1", "-C", zigDir)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("extract tar.xz failed: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	zigBin := filepath.Join(zigDir, "zig")
	shim := filepath.Join(binDir, "clang")
	script := fmt.Sprintf("#!/usr/bin/env sh\nexec \"%s\" cc \"$@\"\n", zigBin)
	if err := os.WriteFile(shim, []byte(script), 0755); err != nil {
		return err
	}
	fmt.Printf("Self-contained Bazic toolchain ready at %s\n", shim)
	return nil
}

func extractZipStripTop(zipPath, destDir string) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer zr.Close()
	for _, f := range zr.File {
		parts := strings.SplitN(filepath.ToSlash(f.Name), "/", 2)
		if len(parts) < 2 || parts[1] == "" {
			continue
		}
		target := filepath.Join(destDir, filepath.FromSlash(parts[1]))
		if !strings.HasPrefix(filepath.Clean(target), filepath.Clean(destDir)) {
			continue
		}
		if f.FileInfo().IsDir() {
			_ = os.MkdirAll(target, 0755)
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, f.Mode())
		if err != nil {
			_ = rc.Close()
			return err
		}
		_, copyErr := io.Copy(out, rc)
		_ = out.Close()
		_ = rc.Close()
		if copyErr != nil {
			return copyErr
		}
	}
	return nil
}

// Keep archive/tar imported cleanly for potential future direct tar support.
var _ = tar.ErrHeader
