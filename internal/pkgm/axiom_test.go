package pkgm

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestSemVerParsingAndConstraints(t *testing.T) {
	v1, err := ParseSemVer("1.2.3")
	if err != nil {
		t.Fatalf("parse 1.2.3: %v", err)
	}
	v2, _ := ParseSemVer("1.3.0")
	vPre, _ := ParseSemVer("1.2.3-alpha.1")
	if vPre.Compare(v1) >= 0 {
		t.Fatalf("expected prerelease < release")
	}
	if v1.Compare(v2) >= 0 {
		t.Fatalf("expected 1.2.3 < 1.3.0")
	}

	cCaret, err := ParseConstraint("^1.2.0")
	if err != nil {
		t.Fatalf("parse ^1.2.0: %v", err)
	}
	v200, _ := ParseSemVer("2.0.0")
	if !cCaret.Matches(v1) || !cCaret.Matches(v2) || cCaret.Matches(v200) {
		t.Fatalf("unexpected caret match behavior")
	}

	cTilde, _ := ParseConstraint("~1.2.0")
	if !cTilde.Matches(v1) || cTilde.Matches(v2) {
		t.Fatalf("unexpected tilde match behavior")
	}

	cCompound, err := ParseConstraint(">=1.2.0, <1.3.0")
	if err != nil {
		t.Fatalf("parse compound: %v", err)
	}
	if !cCompound.Matches(v1) || cCompound.Matches(v2) {
		t.Fatalf("unexpected compound match behavior")
	}
}

type memRegistry map[string][]PackageRelease

func (m memRegistry) ListReleases(name string) ([]PackageRelease, error) {
	return m[name], nil
}

func TestSolverDiamondBacktrackingAndConflict(t *testing.T) {
	reg := memRegistry{
		"a": {
			{Version: "1.1.0", Deps: map[string]string{"c": "^2.0.0"}},
			{Version: "1.0.0", Deps: map[string]string{"c": "^1.0.0"}},
		},
		"b": {
			{Version: "1.0.0", Deps: map[string]string{"c": "^1.2.0"}},
		},
		"c": {
			{Version: "2.0.0"},
			{Version: "1.3.0"},
			{Version: "1.0.0"},
		},
	}

	graph, err := SolveDeps("app", map[string]string{"a": "^1.0.0", "b": "^1.0.0"}, reg)
	if err != nil {
		t.Fatalf("expected backtracking solution, got error: %v", err)
	}
	if graph.Selected["a"].Version != "1.0.0" || graph.Selected["b"].Version != "1.0.0" || graph.Selected["c"].Version != "1.3.0" {
		t.Fatalf("unexpected resolved versions: a=%s b=%s c=%s",
			graph.Selected["a"].Version, graph.Selected["b"].Version, graph.Selected["c"].Version)
	}

	// Unsatisfiable conflict
	conflictReg := memRegistry{
		"a": {{Version: "1.0.0", Deps: map[string]string{"c": "^1.0.0"}}},
		"b": {{Version: "1.0.0", Deps: map[string]string{"c": "^2.0.0"}}},
		"c": {{Version: "1.0.0"}, {Version: "2.0.0"}},
	}
	_, err = SolveDeps("app", map[string]string{"a": "^1.0.0", "b": "^1.0.0"}, conflictReg)
	if err == nil || !strings.Contains(err.Error(), "conflict on 'c'") {
		t.Fatalf("expected conflict error on 'c', got: %v", err)
	}
}

func TestAxiomTOMLRoundTrip(t *testing.T) {
	orig := &AxiomManifest{
		Name:        "demo_app",
		Version:     "0.2.0",
		Description: "Demo package",
		License:     "MIT",
		Entry:       "src/main.bz",
		RegistryURL: "https://registry.example.test",
		Deps: map[string]AxiomDepSpec{
			"std":    {Path: "./std"},
			"mathx":  {Version: "^1.2.0"},
			"gitlib": {Git: "https://example.com/gitlib.git", Tag: "v0.1.0"},
		},
	}
	txt := FormatAxiomTOML(orig)
	parsed, err := ParseAxiomTOML(txt)
	if err != nil {
		t.Fatalf("parse formatted toml: %v\n%s", err, txt)
	}
	if parsed.Name != orig.Name || parsed.Version != orig.Version || parsed.RegistryURL != orig.RegistryURL {
		t.Fatalf("header mismatch: %+v vs %+v", parsed, orig)
	}
	if parsed.Deps["std"].Path != "./std" || parsed.Deps["mathx"].Version != "^1.2.0" || parsed.Deps["gitlib"].Tag != "v0.1.0" {
		t.Fatalf("deps mismatch: %+v", parsed.Deps)
	}
}

func TestAxiomRegistryPublishInstallVerifyAuditAndCache(t *testing.T) {
	cacheDir := t.TempDir()
	t.Setenv("AXIOM_CACHE_DIR", cacheDir)

	// Build a real library package to publish.
	libDir := t.TempDir()
	if err := SaveAxiomManifest(libDir, &AxiomManifest{
		Name:    "greetlib",
		Version: "1.2.0",
		Entry:   "main.bz",
		Deps:    map[string]AxiomDepSpec{},
	}); err != nil {
		t.Fatalf("write lib manifest: %v", err)
	}
	if err := os.WriteFile(filepath.Join(libDir, "main.bz"), []byte("pub fn hello(): string { return \"hi from registry\" }\n"), 0644); err != nil {
		t.Fatalf("write lib main.bz: %v", err)
	}

	var storedTar []byte
	var storedSum string
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPut && r.URL.Path == "/api/v1/packages/greetlib/1.2.0":
			gotAuth = r.Header.Get("Authorization")
			storedSum = r.Header.Get("X-Axiom-Sha256")
			buf := new(bytes.Buffer)
			_, _ = buf.ReadFrom(r.Body)
			storedTar = buf.Bytes()
			w.WriteHeader(http.StatusCreated)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/packages/greetlib":
			_ = json.NewEncoder(w).Encode(registryPackageIndex{
				Name: "greetlib",
				Versions: []PackageRelease{
					{
						Name:    "greetlib",
						Version: "1.2.0",
						Tarball: "/tarballs/greetlib-1.2.0.tar.gz",
						SHA256:  storedSum,
						Advisories: []Advisory{
							{ID: "AXM-2026-0001", Severity: "low", Title: "Demo advisory"},
						},
					},
				},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/tarballs/greetlib-1.2.0.tar.gz":
			_, _ = w.Write(storedTar)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	pubSum, err := AxiomPublish(libDir, srv.URL, "secret-token")
	if err != nil {
		t.Fatalf("AxiomPublish failed: %v", err)
	}
	if gotAuth != "Bearer secret-token" || pubSum == "" || pubSum != storedSum {
		t.Fatalf("publish verification failed: auth=%q sum=%q", gotAuth, pubSum)
	}

	// Create consumer project and install greetlib from mock HTTP registry.
	appDir := t.TempDir()
	if err := SaveAxiomManifest(appDir, &AxiomManifest{
		Name:        "consumer",
		Version:     "0.1.0",
		RegistryURL: srv.URL,
		Deps: map[string]AxiomDepSpec{
			"greetlib": {Version: "^1.0.0"},
		},
	}); err != nil {
		t.Fatalf("save consumer manifest: %v", err)
	}
	lock, err := AxiomInstall(appDir)
	if err != nil {
		t.Fatalf("AxiomInstall failed: %v", err)
	}
	if lock.Packages["greetlib"].Version != "1.2.0" {
		t.Fatalf("expected greetlib 1.2.0, got %+v", lock.Packages["greetlib"])
	}
	// Verify global content-addressed cache populated.
	if _, err := os.Stat(filepath.Join(cacheDir, "tarballs", pubSum+".tar.gz")); err != nil {
		t.Fatalf("expected cached tarball in global cache: %v", err)
	}
	// Verify Ed25519 signature + SHA-256 check pass.
	if err := Verify(appDir); err != nil {
		t.Fatalf("Verify failed: %v", err)
	}
	// Tree rendering.
	tree, err := AxiomTree(appDir)
	if err != nil || !strings.Contains(tree, "greetlib (1.2.0)") {
		t.Fatalf("unexpected tree output: %v\n%s", err, tree)
	}
	// Audit should report the advisory.
	rep, err := AxiomAudit(appDir)
	if err != nil {
		t.Fatalf("AxiomAudit failed: %v", err)
	}
	if len(rep.IntegrityErrors) != 0 || len(rep.Advisories) != 1 {
		t.Fatalf("unexpected audit report: %+v", rep)
	}
	// Tamper with installed file -> Verify and Audit must catch it!
	if err := os.WriteFile(filepath.Join(appDir, ".bazic", "pkg", "greetlib", "main.bz"), []byte("tampered"), 0644); err != nil {
		t.Fatalf("tamper write: %v", err)
	}
	if err := Verify(appDir); err == nil {
		t.Fatalf("expected Verify to reject tampered package")
	}
	rep2, err := AxiomAudit(appDir)
	if err != nil || len(rep2.IntegrityErrors) != 1 {
		t.Fatalf("expected Audit to catch tampered package, got err=%v rep=%+v", err, rep2)
	}
}

func TestExtractTarGzRejectsZipSlip(t *testing.T) {
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)
	body := []byte("evil")
	_ = tw.WriteHeader(&tar.Header{Name: "../escape.txt", Mode: 0644, Size: int64(len(body))})
	_, _ = tw.Write(body)
	_ = tw.Close()
	_ = gw.Close()

	if err := extractTarGzSafe(buf.Bytes(), t.TempDir()); err == nil {
		t.Fatalf("expected path traversal rejection")
	}
}

func TestAxiomGitDependencyInstall(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	cacheDir := t.TempDir()
	t.Setenv("AXIOM_CACHE_DIR", cacheDir)

	repoDir := t.TempDir()
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repoDir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
		}
	}
	runGit("init")
	runGit("config", "user.email", "test@bazic.dev")
	runGit("config", "user.name", "Bazic Test")
	if err := os.WriteFile(filepath.Join(repoDir, "main.bz"), []byte("pub fn answer(): int { return 42 }\n"), 0644); err != nil {
		t.Fatalf("write repo file: %v", err)
	}
	runGit("add", ".")
	runGit("commit", "-m", "initial")
	runGit("tag", "v1.0.0")

	appDir := t.TempDir()
	if err := SaveAxiomManifest(appDir, &AxiomManifest{
		Name:    "git_consumer",
		Version: "0.1.0",
		Deps: map[string]AxiomDepSpec{
			"gitmod": {Git: repoDir, Tag: "v1.0.0"},
		},
	}); err != nil {
		t.Fatalf("save manifest: %v", err)
	}
	lock, err := AxiomInstall(appDir)
	if err != nil {
		t.Fatalf("AxiomInstall git dep failed: %v", err)
	}
	if lock.Packages["gitmod"].SourceKind != "git" || lock.Packages["gitmod"].Rev == "" {
		t.Fatalf("unexpected git lock entry: %+v", lock.Packages["gitmod"])
	}
	if err := Verify(appDir); err != nil {
		t.Fatalf("Verify git dep failed: %v", err)
	}
}
