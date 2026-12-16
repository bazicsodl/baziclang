package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runStudioCLI(t *testing.T, args ...string) (int, string) {
	t.Helper()
	var code int
	out := captureStdout(t, func() {
		code = Run(append([]string{"bazic"}, args...), Options{})
	})
	return code, out
}

func TestStudioCheckJSONValidAndBroken(t *testing.T) {
	tmp := t.TempDir()
	validFile := filepath.Join(tmp, "valid.bz")
	if err := os.WriteFile(validFile, []byte("fn main(): void {\n    let x: int = 42;\n    println(str(x));\n}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	code, out := runStudioCLI(t, "check", "--json", validFile)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d; output=%s", code, out)
	}
	var okRes CheckBuildJSONResult
	if err := json.Unmarshal([]byte(out), &okRes); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, out)
	}
	if !okRes.OK || len(okRes.Diagnostics) != 0 {
		t.Fatalf("expected ok=true with 0 diagnostics, got %+v", okRes)
	}

	brokenFile := filepath.Join(tmp, "broken.bz")
	if err := os.WriteFile(brokenFile, []byte("fn main(): void {\n    let x: int = \"oops\";\n}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	code, out = runStudioCLI(t, "check", "--json", brokenFile)
	if code == 0 {
		t.Fatalf("expected non-zero exit for broken file; output=%s", out)
	}
	var errRes CheckBuildJSONResult
	if err := json.Unmarshal([]byte(out), &errRes); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, out)
	}
	if errRes.OK || len(errRes.Diagnostics) == 0 {
		t.Fatalf("expected ok=false with diagnostics, got %+v", errRes)
	}
	d := errRes.Diagnostics[0]
	if d.Line != 2 || d.Message == "" || d.Code == "" {
		t.Fatalf("expected structured line=2 diagnostic, got %+v", d)
	}
}

func TestStudioAstMapAndInspectBuild(t *testing.T) {
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	stdDir := filepath.Join(repoRoot, "std")
	tmp := t.TempDir()
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(origDir) }()

	if code, out := runStudioCLI(t, "pkg", "init", "studio_test_app"); code != 0 {
		t.Fatalf("pkg init failed (%d): %s", code, out)
	}
	if code, out := runStudioCLI(t, "pkg", "add", "std", stdDir); code != 0 {
		t.Fatalf("pkg add std failed (%d): %s", code, out)
	}
	if code, out := runStudioCLI(t, "pkg", "sync"); code != 0 {
		t.Fatalf("pkg sync failed (%d): %s", code, out)
	}

	src := `import "std";

fn render_home(): VNode {
    return bz_hero("STUDIO", "Warm Editorial", "Crafted in Bazic", bz_no_children());
}

fn main(): void {
    let html: string = vnode_to_html(render_home());
    println(html);
}
`
	mainFile := filepath.Join(tmp, "main.bz")
	if err := os.WriteFile(mainFile, []byte(src), 0644); err != nil {
		t.Fatal(err)
	}

	code, out := runStudioCLI(t, "ast-map", "--json", mainFile)
	if code != 0 {
		t.Fatalf("ast-map exit %d: %s", code, out)
	}
	var mapRes AstMapResult
	if err := json.Unmarshal([]byte(out), &mapRes); err != nil {
		t.Fatalf("invalid ast-map json: %v\n%s", err, out)
	}
	if !mapRes.OK {
		t.Fatalf("expected ast-map ok=true, got %+v", mapRes)
	}
	foundHero := false
	for _, n := range mapRes.Nodes {
		if n.Kind == "ui_component" && n.Name == "bz_hero" && n.Line == 4 {
			foundHero = true
			if !strings.HasPrefix(n.ID, "main.bz:4:") || !strings.HasSuffix(n.ID, ":bz_hero") {
				t.Fatalf("unexpected ast node ID: %q", n.ID)
			}
		}
	}
	if !foundHero {
		t.Fatalf("expected bz_hero node at line 4, got %+v", mapRes.Nodes)
	}

	// Build with BAZIC_STUDIO_INSPECT=1 and verify rendered HTML carries data-bz-ast.
	t.Setenv("BAZIC_STUDIO_INSPECT", "1")
	t.Setenv("BAZIC_HOME", repoRoot)
	outExe := filepath.Join(tmp, "app.exe")
	code, buildOut := runStudioCLI(t, "build", "--backend", "llvm", "--json", "-o", outExe, mainFile)
	if code != 0 {
		t.Fatalf("build --json failed (%d): %s", code, buildOut)
	}
	var buildRes CheckBuildJSONResult
	if err := json.Unmarshal([]byte(buildOut), &buildRes); err != nil {
		t.Fatalf("invalid build json: %v\n%s", err, buildOut)
	}
	if !buildRes.OK || buildRes.Out != outExe {
		t.Fatalf("expected build ok=true out=%s, got %+v", outExe, buildRes)
	}
	runOut, err := exec.Command(outExe).CombinedOutput()
	if err != nil {
		t.Fatalf("run app.exe failed: %v\n%s", err, string(runOut))
	}
	if !strings.Contains(string(runOut), `data-bz-ast="main.bz:4:`) || !strings.Contains(string(runOut), `:bz_hero"`) {
		t.Fatalf("expected data-bz-ast attribute in rendered HTML, got:\n%s", string(runOut))
	}
}
