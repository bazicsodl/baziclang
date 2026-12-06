package compiler

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"baziclang/internal/pkgm"
)

func TestCompilerEntryCorpus(t *testing.T) {
	t.Parallel()

	root := filepath.Join("testdata", "corpus", "entry")
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatalf("read entry corpus: %v", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			caseRoot := filepath.Join(root, name)
			entryRel := "main.bz"
			if data, err := os.ReadFile(filepath.Join(caseRoot, "entry.txt")); err == nil {
				entryRel = strings.TrimSpace(string(data))
			}

			tempRoot := t.TempDir()
			if err := copyCorpusTree(caseRoot, tempRoot); err != nil {
				t.Fatalf("copy corpus tree: %v", err)
			}
			if err := setupCorpusPkgDeps(tempRoot); err != nil {
				t.Fatalf("setup corpus deps: %v", err)
			}
			entryPath := filepath.Join(tempRoot, filepath.FromSlash(entryRel))

			assertNoPanic(t, "CheckEntry", func() {
				if err := CheckEntry(entryPath); err != nil {
					t.Fatalf("CheckEntry failed: %v", err)
				}
			})
			assertNoPanic(t, "CompileEntryToGo", func() {
				if _, err := CompileEntryToGo(entryPath); err != nil {
					t.Fatalf("CompileEntryToGo failed: %v", err)
				}
			})
			assertNoPanic(t, "CompileEntryToLLVM", func() {
				if _, err := CompileEntryToLLVM(entryPath); err != nil {
					t.Fatalf("CompileEntryToLLVM failed: %v", err)
				}
			})
		})
	}
}

func TestCompilerNegativeEntryCorpus(t *testing.T) {
	t.Parallel()

	root := filepath.Join("testdata", "corpus", "entry_negative")
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatalf("read negative entry corpus: %v", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			caseRoot := filepath.Join(root, name)
			expectedPath := filepath.Join(caseRoot, "expected.txt")
			if _, err := os.Stat(expectedPath); err != nil {
				if os.IsNotExist(err) {
					t.Skip("no expected.txt for negative corpus case")
				}
				t.Fatalf("stat expected error text: %v", err)
			}
			entryRel := "main.bz"
			if data, err := os.ReadFile(filepath.Join(caseRoot, "entry.txt")); err == nil {
				entryRel = strings.TrimSpace(string(data))
			}
			expectedData, err := os.ReadFile(expectedPath)
			if err != nil {
				t.Fatalf("read expected error text: %v", err)
			}
			expected := strings.TrimSpace(string(expectedData))

			tempRoot := t.TempDir()
			if err := copyCorpusTree(caseRoot, tempRoot); err != nil {
				t.Fatalf("copy corpus tree: %v", err)
			}
			if err := setupCorpusPkgDeps(tempRoot); err != nil {
				t.Fatalf("setup corpus deps: %v", err)
			}
			entryPath := filepath.Join(tempRoot, filepath.FromSlash(entryRel))

			assertNoPanic(t, "CheckEntry", func() {
				err := CheckEntry(entryPath)
				if err == nil {
					t.Fatalf("CheckEntry unexpectedly succeeded")
				}
				if !strings.Contains(err.Error(), expected) {
					t.Fatalf("expected error containing %q, got: %v", expected, err)
				}
			})
			assertNoPanic(t, "CompileEntryToGo", func() {
				_, err := CompileEntryToGo(entryPath)
				if err == nil {
					t.Fatalf("CompileEntryToGo unexpectedly succeeded")
				}
			})
			assertNoPanic(t, "CompileEntryToLLVM", func() {
				_, err := CompileEntryToLLVM(entryPath)
				if err == nil {
					t.Fatalf("CompileEntryToLLVM unexpectedly succeeded")
				}
			})
		})
	}
}

func TestCompilerSourceCorpus(t *testing.T) {
	t.Parallel()

	root := filepath.Join("testdata", "corpus", "source")
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatalf("read source corpus: %v", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".bz" {
			continue
		}
		name := strings.TrimSuffix(entry.Name(), ".bz")
		t.Run(name, func(t *testing.T) {
			srcPath := filepath.Join(root, entry.Name())
			data, err := os.ReadFile(srcPath)
			if err != nil {
				t.Fatalf("read source corpus case: %v", err)
			}

			assertNoPanic(t, "CompileToGo", func() {
				if _, err := CompileToGo(string(data)); err != nil {
					t.Fatalf("CompileToGo failed: %v", err)
				}
			})
		})
	}
}

func copyCorpusTree(srcRoot, dstRoot string) error {
	return filepath.WalkDir(srcRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(srcRoot, path)
		if err != nil {
			return err
		}
		if rel == "entry.txt" || rel == "expected.txt" {
			return nil
		}
		dstPath := filepath.Join(dstRoot, rel)
		if d.IsDir() {
			return os.MkdirAll(dstPath, 0755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(dstPath), 0755); err != nil {
			return err
		}
		return os.WriteFile(dstPath, data, 0644)
	})
}

func setupCorpusPkgDeps(root string) error {
	depsRoot := filepath.Join(root, "deps")
	info, err := os.Stat(depsRoot)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if !info.IsDir() {
		return nil
	}
	if err := pkgm.Init(root, "corpus"); err != nil {
		return err
	}
	entries, err := os.ReadDir(depsRoot)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if err := pkgm.AddDep(root, entry.Name(), filepath.Join(depsRoot, entry.Name())); err != nil {
			return err
		}
	}
	return pkgm.Sync(root)
}

func assertNoPanic(t *testing.T, name string, fn func()) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("%s panicked: %v", name, r)
		}
	}()
	fn()
}
