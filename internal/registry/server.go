package registry

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"baziclang/internal/pkgm"
)

var validPkgName = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]{0,63}$`)

// Config configures a self-hostable Axiom package registry instance.
type Config struct {
	DataDir      string
	AuthToken    string // Optional Bearer token required for publish/yank/advisory writes.
	PublicURL    string // Optional external base URL (falls back to request Host).
	MaxUploadMB  int64  // Defaults to 32 MB.
}

type PackageRecord struct {
	Name        string                `json:"name"`
	Description string                `json:"description,omitempty"`
	License     string                `json:"license,omitempty"`
	UpdatedAt   string                `json:"updated_at,omitempty"`
	Versions    []pkgm.PackageRelease `json:"versions"`
}

type persistedIndex struct {
	Version  int                      `json:"version"`
	Packages map[string]*PackageRecord `json:"packages"`
}

type Server struct {
	cfg      Config
	mu       sync.RWMutex
	packages map[string]*PackageRecord
}

// New creates and initializes a persistent Axiom registry server backed by cfg.DataDir.
func New(cfg Config) (*Server, error) {
	if strings.TrimSpace(cfg.DataDir) == "" {
		return nil, fmt.Errorf("registry data directory is required")
	}
	if cfg.MaxUploadMB <= 0 {
		cfg.MaxUploadMB = 32
	}
	if err := os.MkdirAll(filepath.Join(cfg.DataDir, "tarballs"), 0755); err != nil {
		return nil, fmt.Errorf("init registry storage: %w", err)
	}
	s := &Server{
		cfg:      cfg,
		packages: map[string]*PackageRecord{},
	}
	if err := s.loadIndex(); err != nil {
		return nil, err
	}
	return s, nil
}

// SeedFromDir packs and publishes any local Bazic packages found under seedDir
// (e.g. ./packages/*) that are not yet present in the registry index.
func (s *Server) SeedFromDir(seedDir string) (int, error) {
	entries, err := os.ReadDir(seedDir)
	if err != nil {
		return 0, fmt.Errorf("read seed dir %s: %w", seedDir, err)
	}
	seeded := 0
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		pkgDir := filepath.Join(seedDir, e.Name())
		manifestPath := filepath.Join(pkgDir, "axiom.toml")
		mBytes, err := os.ReadFile(manifestPath)
		if err != nil {
			continue
		}
		name, version, desc, lic := parseAxiomTomlMeta(string(mBytes))
		if name == "" {
			name = e.Name()
		}
		if version == "" {
			version = "0.1.0"
		}
		if !validPkgName.MatchString(name) {
			continue
		}
		if _, err := pkgm.ParseSemVer(version); err != nil {
			continue
		}
		raw, err := packDirectoryTarGz(pkgDir)
		if err != nil {
			return seeded, fmt.Errorf("pack %s: %w", name, err)
		}
		sumArr := sha256.Sum256(raw)
		actualSHA := hex.EncodeToString(sumArr[:])
		tarName := fmt.Sprintf("%s-%s.tar.gz", name, version)
		tarPath := filepath.Join(s.tarballDir(), tarName)

		s.mu.Lock()
		rec, exists := s.packages[name]
		if !exists {
			rec = &PackageRecord{Name: name}
			s.packages[name] = rec
		}
		already := false
		for _, v := range rec.Versions {
			if v.Version == version {
				already = true
				break
			}
		}
		if !already {
			if err := os.WriteFile(tarPath, raw, 0644); err != nil {
				s.mu.Unlock()
				return seeded, err
			}
			if desc != "" {
				rec.Description = desc
			}
			if lic != "" {
				rec.License = lic
			}
			rec.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
			rec.Versions = append(rec.Versions, pkgm.PackageRelease{
				Name:    name,
				Version: version,
				Tarball: "/tarballs/" + tarName,
				SHA256:  actualSHA,
				Deps:    map[string]string{},
			})
			if err := s.saveIndexLocked(); err != nil {
				s.mu.Unlock()
				return seeded, err
			}
			seeded++
		}
		s.mu.Unlock()
	}
	return seeded, nil
}

func parseAxiomTomlMeta(src string) (name, version, desc, lic string) {
	for _, line := range strings.Split(src, "\n") {
		l := strings.TrimSpace(line)
		if l == "" || strings.HasPrefix(l, "#") || strings.HasPrefix(l, "[") {
			continue
		}
		eq := strings.IndexByte(l, '=')
		if eq <= 0 {
			continue
		}
		k := strings.TrimSpace(l[:eq])
		v := strings.Trim(strings.TrimSpace(l[eq+1:]), `"'`)
		switch k {
		case "name":
			name = v
		case "version":
			version = v
		case "description":
			desc = v
		case "license":
			lic = v
		}
	}
	return
}

func packDirectoryTarGz(dir string) ([]byte, error) {
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)
	err := filepath.Walk(dir, func(p string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if info.IsDir() {
			if p != dir && strings.HasPrefix(info.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		hdr := &tar.Header{
			Name: filepath.ToSlash(rel),
			Mode: 0644,
			Size: int64(len(data)),
		}
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		_, err = tw.Write(data)
		return err
	})
	if err != nil {
		_ = tw.Close()
		_ = gw.Close()
		return nil, err
	}
	if err := tw.Close(); err != nil {
		_ = gw.Close()
		return nil, err
	}
	if err := gw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (s *Server) indexPath() string {
	return filepath.Join(s.cfg.DataDir, "index.json")
}

func (s *Server) tarballDir() string {
	return filepath.Join(s.cfg.DataDir, "tarballs")
}

func (s *Server) loadIndex() error {
	data, err := os.ReadFile(s.indexPath())
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read registry index: %w", err)
	}
	var idx persistedIndex
	if err := json.Unmarshal(data, &idx); err != nil {
		return fmt.Errorf("parse registry index: %w", err)
	}
	if idx.Packages != nil {
		s.packages = idx.Packages
	}
	return nil
}

func (s *Server) saveIndexLocked() error {
	idx := persistedIndex{
		Version:  1,
		Packages: s.packages,
	}
	data, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp := s.indexPath() + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, s.indexPath())
}

// Handler returns the http.Handler implementing the Axiom Registry v1 protocol and web UI.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.handleHealth)
	mux.HandleFunc("/api/v1/search", s.handleSearch)
	mux.HandleFunc("/api/v1/advisories", s.handleAdvisory)
	mux.HandleFunc("/api/v1/yank/", s.handleYank)
	mux.HandleFunc("/api/v1/packages/", s.handlePackages)
	mux.HandleFunc("/tarballs/", s.handleTarball)
	mux.HandleFunc("/", s.handleWebIndex)
	return mux
}

func (s *Server) baseURLFor(r *http.Request) string {
	if u := strings.TrimRight(strings.TrimSpace(s.cfg.PublicURL), "/"); u != "" {
		return u
	}
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

func (s *Server) authorizeWrite(r *http.Request) bool {
	if s.cfg.AuthToken == "" {
		return true
	}
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	const prefix = "Bearer "
	if !strings.HasPrefix(auth, prefix) {
		return false
	}
	got := strings.TrimSpace(strings.TrimPrefix(auth, prefix))
	return subtle.ConstantTimeCompare([]byte(got), []byte(s.cfg.AuthToken)) == 1
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	pkgCount := len(s.packages)
	relCount := 0
	for _, p := range s.packages {
		relCount += len(p.Versions)
	}
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]any{
		"status":   "ok",
		"service":  "axiom-registry",
		"packages": pkgCount,
		"releases": relCount,
	})
}

func (s *Server) handlePackages(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/v1/packages/")
	rest = strings.Trim(rest, "/")
	if rest == "" {
		if r.Method == http.MethodGet {
			s.handleListAll(w, r)
			return
		}
		http.Error(w, "package name required", http.StatusBadRequest)
		return
	}
	parts := strings.Split(rest, "/")
	switch {
	case len(parts) == 1 && r.Method == http.MethodGet:
		s.handleGetPackage(w, r, parts[0])
	case len(parts) == 2 && r.Method == http.MethodPut:
		s.handlePublish(w, r, parts[0], parts[1])
	default:
		http.Error(w, "method or path not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleListAll(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	names := make([]string, 0, len(s.packages))
	for name := range s.packages {
		names = append(names, name)
	}
	sort.Strings(names)
	out := make([]map[string]any, 0, len(names))
	for _, name := range names {
		rec := s.packages[name]
		latest := ""
		if len(rec.Versions) > 0 {
			latest = rec.Versions[len(rec.Versions)-1].Version
		}
		out = append(out, map[string]any{
			"name":        rec.Name,
			"description": rec.Description,
			"license":     rec.License,
			"latest":      latest,
			"versions":    len(rec.Versions),
		})
	}
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]any{"packages": out})
}

func (s *Server) handleGetPackage(w http.ResponseWriter, r *http.Request, name string) {
	if !validPkgName.MatchString(name) {
		http.Error(w, "invalid package name", http.StatusBadRequest)
		return
	}
	s.mu.RLock()
	rec, ok := s.packages[name]
	if !ok {
		s.mu.RUnlock()
		http.Error(w, fmt.Sprintf("package '%s' not found", name), http.StatusNotFound)
		return
	}
	base := s.baseURLFor(r)
	versions := make([]pkgm.PackageRelease, len(rec.Versions))
	for i, v := range rec.Versions {
		cp := v
		if !strings.HasPrefix(cp.Tarball, "http://") && !strings.HasPrefix(cp.Tarball, "https://") {
			cp.Tarball = base + "/tarballs/" + filepath.Base(cp.Tarball)
		}
		versions[i] = cp
	}
	desc := rec.Description
	lic := rec.License
	s.mu.RUnlock()

	writeJSON(w, http.StatusOK, map[string]any{
		"name":        name,
		"description": desc,
		"license":     lic,
		"versions":    versions,
	})
}

func (s *Server) handlePublish(w http.ResponseWriter, r *http.Request, name, version string) {
	if !s.authorizeWrite(r) {
		http.Error(w, "unauthorized: valid Bearer token required", http.StatusUnauthorized)
		return
	}
	if !validPkgName.MatchString(name) {
		http.Error(w, "invalid package name", http.StatusBadRequest)
		return
	}
	if _, err := pkgm.ParseSemVer(version); err != nil {
		http.Error(w, fmt.Sprintf("invalid semver '%s': %v", version, err), http.StatusBadRequest)
		return
	}

	maxBytes := s.cfg.MaxUploadMB * 1024 * 1024
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxBytes+1))
	if err != nil {
		http.Error(w, "failed reading upload body", http.StatusBadRequest)
		return
	}
	if int64(len(raw)) > maxBytes {
		http.Error(w, "package tarball exceeds maximum upload limit", http.StatusRequestEntityTooLarge)
		return
	}
	if len(raw) == 0 {
		http.Error(w, "empty tarball upload", http.StatusBadRequest)
		return
	}

	sumArr := sha256.Sum256(raw)
	actualSHA := hex.EncodeToString(sumArr[:])
	if expected := strings.TrimSpace(r.Header.Get("X-Axiom-Sha256")); expected != "" {
		if !strings.EqualFold(expected, actualSHA) {
			http.Error(w, fmt.Sprintf("sha256 mismatch: header=%s computed=%s", expected, actualSHA), http.StatusBadRequest)
			return
		}
	}

	meta, err := inspectTarballManifest(raw)
	if err != nil {
		http.Error(w, fmt.Sprintf("invalid package tarball: %v", err), http.StatusBadRequest)
		return
	}
	if meta != nil && meta.Name != "" && meta.Name != name {
		http.Error(w, fmt.Sprintf("manifest name '%s' does not match URL package '%s'", meta.Name, name), http.StatusBadRequest)
		return
	}

	deps := map[string]string{}
	desc := ""
	lic := ""
	if meta != nil {
		desc = meta.Description
		lic = meta.License
		for depName, spec := range meta.Deps {
			if spec.Kind() == "registry" {
				deps[depName] = spec.Version
			}
		}
	}

	tarName := fmt.Sprintf("%s-%s.tar.gz", name, version)
	tarPath := filepath.Join(s.tarballDir(), tarName)

	s.mu.Lock()
	defer s.mu.Unlock()
	rec, exists := s.packages[name]
	if !exists {
		rec = &PackageRecord{Name: name}
		s.packages[name] = rec
	}
	for _, existing := range rec.Versions {
		if existing.Version == version {
			http.Error(w, fmt.Sprintf("version %s@%s already published (immutable)", name, version), http.StatusConflict)
			return
		}
	}
	if err := os.WriteFile(tarPath, raw, 0644); err != nil {
		http.Error(w, "failed storing tarball", http.StatusInternalServerError)
		return
	}
	if desc != "" {
		rec.Description = desc
	}
	if lic != "" {
		rec.License = lic
	}
	rec.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	rel := pkgm.PackageRelease{
		Name:    name,
		Version: version,
		Tarball: "/tarballs/" + tarName,
		SHA256:  actualSHA,
		Deps:    deps,
	}
	rec.Versions = append(rec.Versions, rel)
	if err := s.saveIndexLocked(); err != nil {
		http.Error(w, "failed persisting registry index", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"ok":      true,
		"name":    name,
		"version": version,
		"sha256":  actualSHA,
		"tarball": s.baseURLFor(r) + "/tarballs/" + tarName,
	})
}

func (s *Server) handleTarball(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	file := filepath.Base(strings.TrimPrefix(r.URL.Path, "/tarballs/"))
	if file == "" || file == "." || !strings.HasSuffix(file, ".tar.gz") {
		http.Error(w, "invalid tarball path", http.StatusBadRequest)
		return
	}
	full := filepath.Join(s.tarballDir(), file)
	data, err := os.ReadFile(full)
	if err != nil {
		if os.IsNotExist(err) {
			http.Error(w, "tarball not found", http.StatusNotFound)
			return
		}
		http.Error(w, "failed reading tarball", http.StatusInternalServerError)
		return
	}
	sum := sha256.Sum256(data)
	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("ETag", `"`+hex.EncodeToString(sum[:])+`"`)
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodGet {
		_, _ = w.Write(data)
	}
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	s.mu.RLock()
	names := make([]string, 0, len(s.packages))
	for name := range s.packages {
		names = append(names, name)
	}
	sort.Strings(names)
	results := make([]map[string]any, 0)
	for _, name := range names {
		rec := s.packages[name]
		if q != "" && !strings.Contains(strings.ToLower(rec.Name), q) && !strings.Contains(strings.ToLower(rec.Description), q) {
			continue
		}
		latest := ""
		if len(rec.Versions) > 0 {
			latest = rec.Versions[len(rec.Versions)-1].Version
		}
		results = append(results, map[string]any{
			"name":        rec.Name,
			"description": rec.Description,
			"license":     rec.License,
			"latest":      latest,
			"versions":    len(rec.Versions),
		})
	}
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]any{
		"query":   q,
		"results": results,
	})
}

type advisoryRequest struct {
	Package  string        `json:"package"`
	Version  string        `json:"version"`
	Advisory pkgm.Advisory `json:"advisory"`
}

func (s *Server) handleAdvisory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.authorizeWrite(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req advisoryRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		http.Error(w, "invalid JSON payload", http.StatusBadRequest)
		return
	}
	if req.Package == "" || req.Version == "" || req.Advisory.ID == "" {
		http.Error(w, "package, version, and advisory.id are required", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.packages[req.Package]
	if !ok {
		http.Error(w, "package not found", http.StatusNotFound)
		return
	}
	found := false
	for i := range rec.Versions {
		if rec.Versions[i].Version == req.Version {
			rec.Versions[i].Advisories = append(rec.Versions[i].Advisories, req.Advisory)
			found = true
			break
		}
	}
	if !found {
		http.Error(w, "package version not found", http.StatusNotFound)
		return
	}
	if err := s.saveIndexLocked(); err != nil {
		http.Error(w, "failed persisting advisory", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"ok": true})
}

func (s *Server) handleYank(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.authorizeWrite(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/v1/yank/"), "/")
	parts := strings.Split(rest, "/")
	if len(parts) != 2 {
		http.Error(w, "expected /api/v1/yank/<name>/<version>", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.packages[parts[0]]
	if !ok {
		http.Error(w, "package not found", http.StatusNotFound)
		return
	}
	for i := range rec.Versions {
		if rec.Versions[i].Version == parts[1] {
			rec.Versions[i].Yanked = true
			if err := s.saveIndexLocked(); err != nil {
				http.Error(w, "failed persisting yank", http.StatusInternalServerError)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "yanked": true})
			return
		}
	}
	http.Error(w, "package version not found", http.StatusNotFound)
}

var indexHTMLTmpl = template.Must(template.New("index").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Axiom Registry — Bazic-Lang Packages</title>
<style>
  body { font-family: system-ui, -apple-system, sans-serif; max-width: 900px; margin: 2rem auto; padding: 0 1rem; color: #1a202c; background: #f8fafc; }
  header { display: flex; justify-content: space-between; align-items: baseline; border-bottom: 2px solid #e2e8f0; padding-bottom: .75rem; margin-bottom: 1.5rem; }
  h1 { margin: 0; font-size: 1.6rem; color: #0f172a; }
  .search { display: flex; gap: .5rem; margin-bottom: 1.5rem; }
  .search input { flex: 1; padding: .55rem .75rem; border: 1px solid #cbd5e1; border-radius: 6px; font-size: 1rem; }
  .search button { padding: .55rem 1rem; background: #2563eb; color: #fff; border: 0; border-radius: 6px; cursor: pointer; }
  .card { background: #fff; border: 1px solid #e2e8f0; border-radius: 8px; padding: 1rem 1.25rem; margin-bottom: .9rem; }
  .card h2 { margin: 0 0 .35rem 0; font-size: 1.15rem; }
  .meta { color: #475569; font-size: .9rem; margin-bottom: .5rem; }
  code { background: #f1f5f9; padding: .15rem .4rem; border-radius: 4px; font-size: .88rem; }
  .badge { display: inline-block; background: #dbeafe; color: #1e40af; padding: .1rem .45rem; border-radius: 4px; font-size: .78rem; margin-left: .4rem; }
</style>
</head>
<body>
<header>
  <h1>Axiom Package Registry</h1>
  <span>Bazic-Lang v1.0 &middot; {{len .Packages}} package(s)</span>
</header>
<form class="search" method="get" action="/">
  <input type="text" name="q" value="{{.Query}}" placeholder="Search Bazic packages...">
  <button type="submit">Search</button>
</form>
{{if not .Packages}}
  <p>No packages published yet. Publish with <code>axiom-pm publish --registry {{.BaseURL}}</code>.</p>
{{end}}
{{range .Packages}}
  <div class="card">
    <h2>{{.Name}} <span class="badge">v{{.Latest}}</span>{{if .License}} <span class="badge">{{.License}}</span>{{end}}</h2>
    <div class="meta">{{if .Description}}{{.Description}}{{else}}Bazic-Lang package{{end}}</div>
    <div>Install: <code>axiom-pm add {{.Name}} --version "^{{.Latest}}"</code></div>
  </div>
{{end}}
</body>
</html>`))

func (s *Server) handleWebIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	type pkgView struct {
		Name        string
		Description string
		License     string
		Latest      string
	}
	s.mu.RLock()
	names := make([]string, 0, len(s.packages))
	for name := range s.packages {
		names = append(names, name)
	}
	sort.Strings(names)
	views := make([]pkgView, 0, len(names))
	for _, name := range names {
		rec := s.packages[name]
		if q != "" && !strings.Contains(strings.ToLower(rec.Name), q) && !strings.Contains(strings.ToLower(rec.Description), q) {
			continue
		}
		latest := ""
		if len(rec.Versions) > 0 {
			latest = rec.Versions[len(rec.Versions)-1].Version
		}
		views = append(views, pkgView{
			Name:        rec.Name,
			Description: rec.Description,
			License:     rec.License,
			Latest:      latest,
		})
	}
	s.mu.RUnlock()

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = indexHTMLTmpl.Execute(w, map[string]any{
		"Query":    q,
		"BaseURL":  s.baseURLFor(r),
		"Packages": views,
	})
}

func inspectTarballManifest(raw []byte) (*pkgm.AxiomManifest, error) {
	gr, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("gzip decode: %w", err)
	}
	defer gr.Close()
	tr := tar.NewReader(gr)
	var manifestBytes []byte
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("tar decode: %w", err)
		}
		clean := filepath.Clean(filepath.FromSlash(hdr.Name))
		if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
			return nil, fmt.Errorf("unsafe archive path '%s'", hdr.Name)
		}
		if clean == pkgm.AxiomManifestFile {
			manifestBytes, err = io.ReadAll(io.LimitReader(tr, 1<<20))
			if err != nil {
				return nil, err
			}
		}
	}
	if len(manifestBytes) == 0 {
		return nil, nil
	}
	tmpDir, err := os.MkdirTemp("", "axiom-reg-inspect-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir)
	if err := os.WriteFile(filepath.Join(tmpDir, pkgm.AxiomManifestFile), manifestBytes, 0644); err != nil {
		return nil, err
	}
	return pkgm.LoadAxiomManifest(tmpDir)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
