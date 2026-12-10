package compiler

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"baziclang/internal/codegenllvm"
)

func TestLLVMARCMemoryReclamation(t *testing.T) {
	if _, err := findTool("clang", "BAZIC_CLANG"); err != nil {
		t.Skip("clang not available")
	}
	root, err := projectRoot()
	if err != nil {
		t.Fatalf("project root: %v", err)
	}
	t.Setenv("BAZIC_HOME", root)

	src := `fn stress_strings(n: int): int {
    let total = 0;
    let i = 0;
    while i < n {
        let s = "item_" + str(i) + "_payload";
        let sub = s[0..6];
        total += len(sub);
        i += 1;
    }
    return total;
}

fn stress_arrays(n: int): int {
    let total = 0;
    let i = 0;
    while i < n {
        let a = [i, i + 1, i + 2];
        push(a, i + 3);
        let sl = a[1..3];
        total += len(sl);
        i += 1;
    }
    return total;
}

fn stress_maps(n: int): int {
    let total = 0;
    let i = 0;
    while i < n {
        let m = Map[string, int] { "a": i, "b": i + 1 };
        m["c"] = i + 2;
        delete(m, "a");
        total += len(m);
        i += 1;
    }
    return total;
}

fn make_adder(base: int): fn(int): int {
    return fn(x: int): int {
        return base + x;
    };
}

fn stress_closures(n: int): int {
    let total = 0;
    let i = 0;
    while i < n {
        let f = make_adder(i);
        total += f(1) - i;
        i += 1;
    }
    return total;
}

fn stress_nested_containers(n: int): int {
    let total = 0;
    let i = 0;
    while i < n {
        let strs: []string = [];
        strs = push(strs, "s_" + str(i));
        strs = push(strs, "t_" + str(i + 1));
        strs[0] = "u_" + str(i + 2);
        let grid = [[i, i + 1], [i + 2, i + 3]];
        let m = Map[string, string] { "k1": "val_" + str(i) };
        m["k1"] = "overwritten_" + str(i);
        m["k2"] = "second_" + str(i);
        let ks = keys(m);
        delete(m, "k1");
        total += len(strs) + len(grid) + len(ks) + len(m);
        i += 1;
    }
    return total;
}

fn main(): void {
    let s = stress_strings(20000);
    let a = stress_arrays(10000);
    let m = stress_maps(5000);
    let c = stress_closures(5000);
    let nested = stress_nested_containers(2000);
    println(str(s) + "|" + str(a) + "|" + str(m) + "|" + str(c) + "|" + str(nested));
}
`
	tmpDir := t.TempDir()
	entry := filepath.Join(tmpDir, "arc_stress.bz")
	if err := os.WriteFile(entry, []byte(src), 0644); err != nil {
		t.Fatalf("write entry: %v", err)
	}
	exePath := filepath.Join(tmpDir, "arc_stress.exe")
	if err := Build(BuildOptions{
		Input:   entry,
		Out:     exePath,
		Target:  "native",
		Backend: "llvm",
	}); err != nil {
		t.Fatalf("llvm build failed: %v", err)
	}
	cmd := exec.Command(exePath)
	cmd.Env = append(os.Environ(), "BAZIC_ARC_STATS=1")
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("arc stress execution failed: %v\nstdout: %s\nstderr: %s", err, stdout.String(), stderr.String())
	}
	gotOut := strings.TrimSpace(stdout.String())
	wantOut := "120000|20000|10000|5000|14000"
	if gotOut != wantOut {
		t.Fatalf("unexpected stdout: got %q want %q", gotOut, wantOut)
	}
	re := regexp.MustCompile(`\[bazic-arc\] live=(-?\d+) freed=(-?\d+)`)
	m := re.FindStringSubmatch(stderr.String())
	if len(m) != 3 {
		t.Fatalf("missing ARC stats line in stderr: %q", stderr.String())
	}
	live, _ := strconv.ParseInt(m[1], 10, 64)
	freed, _ := strconv.ParseInt(m[2], 10, 64)
	t.Logf("ARC stress stats: live=%d freed=%d", live, freed)
	if freed < 50000 {
		t.Fatalf("expected >= 50000 ARC objects reclaimed, got freed=%d (live=%d)", freed, live)
	}
	if live != 0 {
		t.Fatalf("ARC leak detected: expected live=0 at program exit, got live=%d (freed=%d)", live, freed)
	}
}

func TestLLVMDebugInfoGeneration(t *testing.T) {
	if _, err := findTool("clang", "BAZIC_CLANG"); err != nil {
		t.Skip("clang not available")
	}
	root, err := projectRoot()
	if err != nil {
		t.Fatalf("project root: %v", err)
	}
	t.Setenv("BAZIC_HOME", root)

	src := `fn compute(x: int, y: int): int {
    return x * 10 + y;
}

fn main(): void {
    let ans = compute(4, 2);
    println(str(ans));
}
`
	tmpDir := t.TempDir()
	entry := filepath.Join(tmpDir, "dbg_demo.bz")
	if err := os.WriteFile(entry, []byte(src), 0644); err != nil {
		t.Fatalf("write entry: %v", err)
	}

	ir, err := CompileEntryToLLVMWithOptions(entry, codegenllvm.Options{Debug: true, SourceFile: entry})
	if err != nil {
		t.Fatalf("compile llvm with debug failed: %v", err)
	}
	for _, needle := range []string{
		"!llvm.dbg.cu",
		"!DICompileUnit(",
		"!DIFile(",
		`!DISubprogram(name: "compute"`,
		`!DISubprogram(name: "main"`,
		"!DILocation(",
		"!DIBasicType(",
		`!DILocalVariable(name: "x"`,
		`!DILocalVariable(name: "ans"`,
	} {
		if !strings.Contains(ir, needle) {
			t.Fatalf("expected debug IR to contain %q", needle)
		}
	}

	exePath := filepath.Join(tmpDir, "dbg_demo.exe")
	if err := Build(BuildOptions{
		Input:   entry,
		Out:     exePath,
		Target:  "native",
		Backend: "llvm",
		Debug:   true,
	}); err != nil {
		t.Fatalf("llvm debug build failed: %v", err)
	}
	out, err := exec.Command(exePath).CombinedOutput()
	if err != nil {
		t.Fatalf("run debug binary failed: %v\n%s", err, string(out))
	}
	if strings.TrimSpace(string(out)) != "42" {
		t.Fatalf("unexpected output from debug binary: %q", string(out))
	}
}

func TestLLVMCheckedOverflowTraps(t *testing.T) {
	if _, err := findTool("clang", "BAZIC_CLANG"); err != nil {
		t.Skip("clang not available")
	}
	root, err := projectRoot()
	if err != nil {
		t.Fatalf("project root: %v", err)
	}
	t.Setenv("BAZIC_HOME", root)

	src := `fn bump(x: int): int {
    return x + 1;
}

fn main(): void {
    let max_i64 = 9223372036854775807;
    println(str(bump(max_i64)));
}
`
	tmpDir := t.TempDir()
	entry := filepath.Join(tmpDir, "ov_trap.bz")
	if err := os.WriteFile(entry, []byte(src), 0644); err != nil {
		t.Fatalf("write entry: %v", err)
	}
	exePath := filepath.Join(tmpDir, "ov_trap.exe")
	if err := Build(BuildOptions{
		Input:         entry,
		Out:           exePath,
		Target:        "native",
		Backend:       "llvm",
		CheckOverflow: true,
	}); err != nil {
		t.Fatalf("build with CheckOverflow failed: %v", err)
	}
	out, err := exec.Command(exePath).CombinedOutput()
	if err == nil {
		t.Fatalf("expected overflow trap non-zero exit, got success: %q", string(out))
	}
	if !strings.Contains(string(out), "integer arithmetic overflow") {
		t.Fatalf("expected overflow message, got: %q", string(out))
	}
}
