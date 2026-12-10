package registry

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"baziclang/internal/pkgm"
)

func TestAxiomRegistryEndToEndPublishInstallAuditSearch(t *testing.T) {
	dataDir := t.TempDir()
	srv, err := New(Config{
		DataDir:   dataDir,
		AuthToken: "secret-publish-token",
	})
	if err != nil {
		t.Fatalf("registry.New: %v", err)
	}
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	t.Setenv("AXIOM_CACHE_DIR", filepath.Join(t.TempDir(), "cache"))

	// 1. Create and publish leaf library "coremath@1.0.0"
	leafDir := filepath.Join(t.TempDir(), "coremath")
	if err := os.MkdirAll(leafDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := pkgm.SaveAxiomManifest(leafDir, &pkgm.AxiomManifest{
		Name:        "coremath",
		Version:     "1.0.0",
		Description: "Core Bazic math primitives",
		License:     "MIT",
		Entry:       "math.bz",
	}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(leafDir, "math.bz"), []byte("pub fn double(x: int): int { return x * 2 }\n"), 0644); err != nil {
		t.Fatal(err)
	}

	// Publishing without token must be rejected with 401
	if _, err := pkgm.AxiomPublish(leafDir, ts.URL, "wrong-token"); err == nil {
		t.Fatalf("expected unauthorized publish to fail")
	}
	// Publish with valid token
	sum1, err := pkgm.AxiomPublish(leafDir, ts.URL, "secret-publish-token")
	if err != nil {
		t.Fatalf("publish coremath@1.0.0 failed: %v", err)
	}
	if len(sum1) != 64 {
		t.Fatalf("expected 64-char sha256, got %q", sum1)
	}
	// Re-publishing same version must fail (immutability 409)
	if _, err := pkgm.AxiomPublish(leafDir, ts.URL, "secret-publish-token"); err == nil {
		t.Fatalf("expected duplicate version publish to fail")
	}

	// 2. Create and publish dependent library "vecops@1.2.0" depending on "coremath ^1.0.0"
	midDir := filepath.Join(t.TempDir(), "vecops")
	if err := os.MkdirAll(midDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := pkgm.SaveAxiomManifest(midDir, &pkgm.AxiomManifest{
		Name:        "vecops",
		Version:     "1.2.0",
		Description: "Vector helpers built on coremath",
		License:     "Apache-2.0",
		Entry:       "vec.bz",
		Deps: map[string]pkgm.AxiomDepSpec{
			"coremath": {Version: "^1.0.0"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(midDir, "vec.bz"), []byte("pub fn quad(x: int): int { return x * 4 }\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := pkgm.AxiomPublish(midDir, ts.URL, "secret-publish-token"); err != nil {
		t.Fatalf("publish vecops@1.2.0 failed: %v", err)
	}

	// 3. Attach a security advisory to coremath@1.0.0
	advPayload, _ := json.Marshal(advisoryRequest{
		Package: "coremath",
		Version: "1.0.0",
		Advisory: pkgm.Advisory{
			ID:       "AXSEC-2026-0001",
			Severity: "medium",
			Title:    "Sample advisory for audit verification",
			FixedIn:  "1.0.1",
		},
	})
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/advisories", bytes.NewReader(advPayload))
	req.Header.Set("Authorization", "Bearer secret-publish-token")
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusCreated {
		t.Fatalf("attach advisory failed: err=%v status=%v", err, resp)
	}
	_ = resp.Body.Close()

	// 4. Create consumer app depending only on "vecops ^1.0.0" — AxiomInstall must resolve
	// transitive "coremath@1.0.0" + "vecops@1.2.0", verify Ed25519 lockfile, and surface advisory in audit!
	appDir := filepath.Join(t.TempDir(), "consumer")
	if err := os.MkdirAll(appDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := pkgm.SaveAxiomManifest(appDir, &pkgm.AxiomManifest{
		Name:        "consumer",
		Version:     "0.1.0",
		RegistryURL: ts.URL,
		Deps: map[string]pkgm.AxiomDepSpec{
			"vecops": {Version: "^1.0.0"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	lock, err := pkgm.AxiomInstall(appDir)
	if err != nil {
		t.Fatalf("AxiomInstall from live axiom-registry failed: %v", err)
	}
	if lock.Packages["vecops"].Version != "1.2.0" || lock.Packages["coremath"].Version != "1.0.0" {
		t.Fatalf("unexpected resolved versions: %+v", lock.Packages)
	}
	if err := pkgm.AxiomVerify(appDir); err != nil {
		t.Fatalf("AxiomVerify failed: %v", err)
	}
	audit, err := pkgm.AxiomAudit(appDir)
	if err != nil {
		t.Fatalf("AxiomAudit failed: %v", err)
	}
	if len(audit.IntegrityErrors) != 0 || len(audit.Advisories) != 1 || audit.Advisories[0].ID != "AXSEC-2026-0001" {
		t.Fatalf("unexpected audit report: %+v", audit)
	}

	// 5. Verify search API, HTML index, and persistence across server restart!
	sResp, err := http.Get(ts.URL + "/api/v1/search?q=vector")
	if err != nil || sResp.StatusCode != http.StatusOK {
		t.Fatalf("search failed: %v", err)
	}
	var searchOut struct {
		Results []map[string]any `json:"results"`
	}
	_ = json.NewDecoder(sResp.Body).Decode(&searchOut)
	_ = sResp.Body.Close()
	if len(searchOut.Results) != 1 || searchOut.Results[0]["name"] != "vecops" {
		t.Fatalf("unexpected search results: %+v", searchOut.Results)
	}

	htmlResp, err := http.Get(ts.URL + "/")
	if err != nil || htmlResp.StatusCode != http.StatusOK {
		t.Fatalf("web index failed: %v", err)
	}
	buf := new(bytes.Buffer)
	_, _ = buf.ReadFrom(htmlResp.Body)
	_ = htmlResp.Body.Close()
	if !strings.Contains(buf.String(), "vecops") || !strings.Contains(buf.String(), "coremath") {
		t.Fatalf("expected packages in HTML index")
	}

	// Restart a fresh Server against the same dataDir to verify persistence
	srv2, err := New(Config{DataDir: dataDir})
	if err != nil {
		t.Fatalf("reload registry failed: %v", err)
	}
	ts2 := httptest.NewServer(srv2.Handler())
	defer ts2.Close()
	client := pkgm.NewHTTPRegistryClient(ts2.URL)
	rels, err := client.ListReleases("vecops")
	if err != nil || len(rels) != 1 || rels[0].Version != "1.2.0" {
		t.Fatalf("expected persisted vecops@1.2.0 after restart, got %+v err=%v", rels, err)
	}
}
