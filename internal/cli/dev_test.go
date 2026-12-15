package cli

import (
	"bufio"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"baziclang/internal/compiler"
	"baziclang/internal/pkgm"
)

func TestDevSnapshotAndReloadHub(t *testing.T) {
	dir := t.TempDir()
	f1 := filepath.Join(dir, "main.bz")
	if err := os.WriteFile(f1, []byte("fn main(): void {}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	s1, err := SnapshotBZFiles(dir)
	if err != nil {
		t.Fatalf("SnapshotBZFiles: %v", err)
	}
	if HasBZChanged(s1, s1) {
		t.Fatalf("unchanged snapshot should not report change")
	}
	time.Sleep(15 * time.Millisecond)
	if err := os.WriteFile(f1, []byte("fn main(): void { println(\"v2\") }\n"), 0644); err != nil {
		t.Fatal(err)
	}
	s2, err := SnapshotBZFiles(dir)
	if err != nil {
		t.Fatalf("SnapshotBZFiles #2: %v", err)
	}
	if !HasBZChanged(s1, s2) {
		t.Fatalf("expected modified .bz file to trigger change detection")
	}

	hub := NewDevReloadHub()
	ts := httptest.NewServer(hub)
	defer ts.Close()

	resp, err := http.Get(ts.URL)
	if err != nil {
		t.Fatalf("SSE connect failed: %v", err)
	}
	defer resp.Body.Close()

	br := bufio.NewReader(resp.Body)
	line, err := br.ReadString('\n')
	if err != nil || !strings.Contains(line, "connected") {
		t.Fatalf("expected SSE connected comment, got %q err=%v", line, err)
	}
	_, _ = br.ReadString('\n') // blank line

	hub.Broadcast()
	evLine, err := br.ReadString('\n')
	if err != nil || strings.TrimSpace(evLine) != "data: reload" {
		t.Fatalf("expected 'data: reload', got %q err=%v", evLine, err)
	}
}

func TestNewTemplatesTypeCheckCleanly(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	stdDir := filepath.Clean(filepath.Join(wd, "..", "..", "std"))
	for _, tpl := range []string{"cli", "web", "desktop", "api"} {
		t.Run(tpl, func(t *testing.T) {
			projDir := filepath.Join(t.TempDir(), "sample_"+tpl)
			if err := os.MkdirAll(projDir, 0755); err != nil {
				t.Fatal(err)
			}
			src, err := templateMainSource(tpl, "sample_"+tpl)
			if err != nil {
				t.Fatalf("templateMainSource(%s): %v", tpl, err)
			}
			entry := filepath.Join(projDir, "main.bz")
			if err := os.WriteFile(entry, []byte(src), 0644); err != nil {
				t.Fatal(err)
			}
			if err := pkgm.Init(projDir, "sample_"+tpl); err != nil {
				t.Fatalf("pkgm.Init: %v", err)
			}
			if err := pkgm.AddDep(projDir, "std", stdDir); err != nil {
				t.Fatalf("pkgm.AddDep: %v", err)
			}
			if err := pkgm.Sync(projDir); err != nil {
				t.Fatalf("pkgm.Sync: %v", err)
			}
			if err := compiler.CheckEntry(entry); err != nil {
				t.Fatalf("template '%s' failed CheckEntry: %v", tpl, err)
			}
		})
	}
}
