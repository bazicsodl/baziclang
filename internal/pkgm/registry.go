package pkgm

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// AxiomLockfile is the v3 reproducible lockfile (axiom.lock) written by axiom-pm.
type AxiomLockfile struct {
	Version            int                       `json:"version"`
	Name               string                    `json:"name"`
	SigningPublicKey   string                    `json:"signing_public_key,omitempty"`
	GeneratedAtRFC3339 string                    `json:"generated_at,omitempty"`
	Packages           map[string]AxiomLockedPkg `json:"packages"`
}

type AxiomLockedPkg struct {
	Version    string            `json:"version,omitempty"`
	SourceKind string            `json:"source_kind"` // local_path | git | registry
	Source     string            `json:"source"`
	Rev        string            `json:"rev,omitempty"`
	SHA256     string            `json:"sha256"`
	Deps       map[string]string `json:"deps,omitempty"`
	Advisories []Advisory        `json:"advisories,omitempty"`
	Signature  string            `json:"signature,omitempty"`
}

type HTTPRegistryClient struct {
	BaseURL    string
	HTTPClient *http.Client
}

type registryPackageIndex struct {
	Name     string           `json:"name"`
	Versions []PackageRelease `json:"versions"`
}

func NewHTTPRegistryClient(baseURL string) *HTTPRegistryClient {
	return &HTTPRegistryClient{
		BaseURL:    strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		HTTPClient: &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *HTTPRegistryClient) ListReleases(name string) ([]PackageRelease, error) {
	if c.BaseURL == "" {
		return nil, fmt.Errorf("no registry URL configured (set [registry] url in axiom.toml or AXIOM_REGISTRY)")
	}
	u := fmt.Sprintf("%s/api/v1/packages/%s", c.BaseURL, name)
	resp, err := c.HTTPClient.Get(u)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, fmt.Errorf("registry GET %s returned %d: %s", u, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var idx registryPackageIndex
	if err := json.NewDecoder(resp.Body).Decode(&idx); err != nil {
		return nil, fmt.Errorf("decode registry index for '%s': %w", name, err)
	}
	return idx.Versions, nil
}

func AxiomCacheDir() (string, error) {
	if env := strings.TrimSpace(os.Getenv("AXIOM_CACHE_DIR")); env != "" {
		if err := os.MkdirAll(env, 0755); err != nil {
			return "", err
		}
		return env, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		home = os.TempDir()
	}
	dir := filepath.Join(home, ".axiom", "cache")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	return dir, nil
}

func AxiomInit(root, name string) error {
	if err := os.MkdirAll(root, 0755); err != nil {
		return err
	}
	manifestPath := filepath.Join(root, AxiomManifestFile)
	if _, err := os.Stat(manifestPath); err == nil {
		return fmt.Errorf("%s already exists", AxiomManifestFile)
	}
	if name == "" {
		name = filepath.Base(root)
	}
	m := &AxiomManifest{
		Name:        name,
		Version:     "0.1.0",
		Description: "A Bazic-Lang project managed by axiom-pm",
		License:     "MIT",
		Entry:       "src/main.bz",
		Deps:        map[string]AxiomDepSpec{},
	}
	if stdPath, ok := DetectStdlibPath(); ok {
		rel := formatProvenanceSourcePath(root, stdPath)
		m.Deps["std"] = AxiomDepSpec{Path: rel}
	}
	if err := SaveAxiomManifest(root, m); err != nil {
		return err
	}
	srcDir := filepath.Join(root, "src")
	if err := os.MkdirAll(srcDir, 0755); err != nil {
		return err
	}
	mainFile := filepath.Join(srcDir, "main.bz")
	if _, err := os.Stat(mainFile); os.IsNotExist(err) {
		starter := "fn main(): void {\n    println(\"Hello from " + name + "!\")\n}\n"
		if err := os.WriteFile(mainFile, []byte(starter), 0644); err != nil {
			return err
		}
	}
	return SaveAxiomLockfile(root, &AxiomLockfile{
		Version:            3,
		Name:               name,
		GeneratedAtRFC3339: time.Now().UTC().Format(time.RFC3339),
		Packages:           map[string]AxiomLockedPkg{},
	})
}

func AxiomAdd(root, name string, spec AxiomDepSpec) error {
	if err := validateAlias(name); err != nil {
		return err
	}
	m, err := LoadAxiomManifest(root)
	if err != nil {
		return err
	}
	if spec.Kind() == "registry" {
		if _, err := ParseConstraint(spec.Version); err != nil {
			return err
		}
	}
	m.Deps[name] = spec
	return SaveAxiomManifest(root, m)
}

func AxiomRemove(root, name string) error {
	m, err := LoadAxiomManifest(root)
	if err != nil {
		return err
	}
	if _, ok := m.Deps[name]; !ok {
		return fmt.Errorf("dependency '%s' not found in %s", name, AxiomManifestFile)
	}
	delete(m.Deps, name)
	if err := SaveAxiomManifest(root, m); err != nil {
		return err
	}
	_ = os.RemoveAll(filepath.Join(root, ".bazic", "pkg", name))
	return nil
}

func LoadAxiomLockfile(root string) (*AxiomLockfile, error) {
	data, err := os.ReadFile(filepath.Join(root, AxiomLockFile))
	if err != nil {
		return nil, err
	}
	var lf AxiomLockfile
	if err := json.Unmarshal(data, &lf); err != nil {
		return nil, err
	}
	if lf.Packages == nil {
		lf.Packages = map[string]AxiomLockedPkg{}
	}
	return &lf, nil
}

func SaveAxiomLockfile(root string, lf *AxiomLockfile) error {
	if lf.Packages == nil {
		lf.Packages = map[string]AxiomLockedPkg{}
	}
	data, err := json.MarshalIndent(lf, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(filepath.Join(root, AxiomLockFile), data, 0644)
}

const DefaultPublicRegistryURL = "https://axiom-registry.onrender.com"

func resolveRegistryURL(m *AxiomManifest) string {
	if env := strings.TrimSpace(os.Getenv("AXIOM_REGISTRY")); env != "" {
		return env
	}
	if m != nil && strings.TrimSpace(m.RegistryURL) != "" {
		return m.RegistryURL
	}
	return DefaultPublicRegistryURL
}

// AxiomInstall resolves all dependencies (path, git, registry), caches content-addressed artifacts,
// unpacks into .bazic/pkg/<name>, and writes a signed reproducible axiom.lock.
func AxiomInstall(root string) (*AxiomLockfile, error) {
	m, err := LoadAxiomManifest(root)
	if err != nil {
		return nil, err
	}
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	pkgRoot := filepath.Join(rootAbs, ".bazic", "pkg")
	if err := os.MkdirAll(pkgRoot, 0755); err != nil {
		return nil, err
	}
	cacheDir, err := AxiomCacheDir()
	if err != nil {
		return nil, err
	}
	pub, priv, err := ensureSigningKey(rootAbs)
	if err != nil {
		return nil, err
	}

	lock := &AxiomLockfile{
		Version:            3,
		Name:               m.Name,
		SigningPublicKey:   base64.StdEncoding.EncodeToString(pub),
		GeneratedAtRFC3339: time.Now().UTC().Format(time.RFC3339),
		Packages:           map[string]AxiomLockedPkg{},
	}

	// Partition registry deps for backtracking SemVer solver.
	registryReqs := map[string]string{}
	for name, spec := range m.Deps {
		if spec.Kind() == "registry" {
			registryReqs[name] = spec.Version
		}
	}

	// 1. Solve and fetch registry dependencies (including transitive diamond graphs).
	if len(registryReqs) > 0 {
		regURL := resolveRegistryURL(m)
		client := NewHTTPRegistryClient(regURL)
		graph, err := SolveDeps(m.Name, registryReqs, client)
		if err != nil {
			return nil, err
		}
		for _, pkgName := range graph.Order {
			rel := graph.Selected[pkgName]
			if err := installRegistryRelease(client, cacheDir, pkgRoot, pkgName, rel); err != nil {
				return nil, fmt.Errorf("install registry package '%s@%s': %w", pkgName, rel.Version, err)
			}
			dst := filepath.Join(pkgRoot, pkgName)
			dirSum, err := checksumDir(dst)
			if err != nil {
				return nil, err
			}
			entry := AxiomLockedPkg{
				Version:    rel.Version,
				SourceKind: "registry",
				Source:     rel.Tarball,
				SHA256:     dirSum,
				Deps:       rel.Deps,
				Advisories: rel.Advisories,
			}
			entry.Signature = signAxiomLockedPkg(pkgName, entry, priv)
			lock.Packages[pkgName] = entry
		}
	}

	// 2. Fetch local path and git dependencies in deterministic order.
	depNames := make([]string, 0, len(m.Deps))
	for k := range m.Deps {
		depNames = append(depNames, k)
	}
	sort.Strings(depNames)

	for _, name := range depNames {
		spec := m.Deps[name]
		switch spec.Kind() {
		case "local_path":
			src := spec.Path
			if !filepath.IsAbs(src) {
				src = filepath.Clean(filepath.Join(rootAbs, src))
			}
			src, err := filepath.Abs(src)
			if err != nil {
				return nil, err
			}
			dst := filepath.Join(pkgRoot, name)
			_ = os.RemoveAll(dst)
			if err := copyDir(src, dst); err != nil {
				return nil, fmt.Errorf("install local package '%s': %w", name, err)
			}
			sum, err := checksumDir(dst)
			if err != nil {
				return nil, err
			}
			entry := AxiomLockedPkg{
				SourceKind: "local_path",
				Source:     formatProvenanceSourcePath(rootAbs, src),
				SHA256:     sum,
			}
			entry.Signature = signAxiomLockedPkg(name, entry, priv)
			lock.Packages[name] = entry

		case "git":
			rev, dirSum, err := installGitDep(cacheDir, pkgRoot, name, spec)
			if err != nil {
				return nil, fmt.Errorf("install git package '%s': %w", name, err)
			}
			entry := AxiomLockedPkg{
				SourceKind: "git",
				Source:     spec.Git,
				Rev:        rev,
				SHA256:     dirSum,
			}
			entry.Signature = signAxiomLockedPkg(name, entry, priv)
			lock.Packages[name] = entry
		}
	}

	// 3. Remove stale packages from .bazic/pkg.
	if entries, err := os.ReadDir(pkgRoot); err == nil {
		for _, ent := range entries {
			if !ent.IsDir() {
				continue
			}
			if _, ok := lock.Packages[ent.Name()]; !ok {
				_ = os.RemoveAll(filepath.Join(pkgRoot, ent.Name()))
			}
		}
	}

	if err := SaveAxiomLockfile(rootAbs, lock); err != nil {
		return nil, err
	}
	return lock, nil
}

func installRegistryRelease(client *HTTPRegistryClient, cacheDir, pkgRoot, name string, rel PackageRelease) error {
	tarURL := rel.Tarball
	if !strings.HasPrefix(tarURL, "http://") && !strings.HasPrefix(tarURL, "https://") {
		tarURL = client.BaseURL + "/" + strings.TrimLeft(tarURL, "/")
	}
	var cachePath string
	if rel.SHA256 != "" {
		cachePath = filepath.Join(cacheDir, "tarballs", rel.SHA256+".tar.gz")
	}
	var raw []byte
	if cachePath != "" {
		if data, err := os.ReadFile(cachePath); err == nil {
			sum := sha256HexBytes(data)
			if strings.EqualFold(sum, rel.SHA256) {
				raw = data
			}
		}
	}
	if raw == nil {
		resp, err := client.HTTPClient.Get(tarURL)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("download tarball %s returned %d", tarURL, resp.StatusCode)
		}
		data, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}
		gotSum := sha256HexBytes(data)
		if rel.SHA256 != "" && !strings.EqualFold(gotSum, rel.SHA256) {
			return fmt.Errorf("tarball integrity mismatch for '%s@%s': expected %s got %s", name, rel.Version, rel.SHA256, gotSum)
		}
		raw = data
		if cachePath != "" {
			_ = os.MkdirAll(filepath.Dir(cachePath), 0755)
			_ = os.WriteFile(cachePath, raw, 0644)
		}
	}
	dst := filepath.Join(pkgRoot, name)
	_ = os.RemoveAll(dst)
	if err := os.MkdirAll(dst, 0755); err != nil {
		return err
	}
	return extractTarGzSafe(raw, dst)
}

func installGitDep(cacheDir, pkgRoot, name string, spec AxiomDepSpec) (string, string, error) {
	tmpDir, err := os.MkdirTemp("", "axiom-git-*")
	if err != nil {
		return "", "", err
	}
	defer os.RemoveAll(tmpDir)

	cloneCmd := exec.Command("git", "clone", "--quiet", spec.Git, tmpDir)
	if out, err := cloneCmd.CombinedOutput(); err != nil {
		return "", "", fmt.Errorf("git clone %s failed: %w: %s", spec.Git, err, strings.TrimSpace(string(out)))
	}
	ref := spec.Rev
	if ref == "" {
		ref = spec.Tag
	}
	if ref == "" {
		ref = spec.Branch
	}
	if ref != "" {
		coCmd := exec.Command("git", "-C", tmpDir, "checkout", "--quiet", ref)
		if out, err := coCmd.CombinedOutput(); err != nil {
			return "", "", fmt.Errorf("git checkout %s failed: %w: %s", ref, err, strings.TrimSpace(string(out)))
		}
	}
	revOut, err := exec.Command("git", "-C", tmpDir, "rev-parse", "HEAD").CombinedOutput()
	if err != nil {
		return "", "", fmt.Errorf("git rev-parse HEAD failed: %w", err)
	}
	rev := strings.TrimSpace(string(revOut))
	_ = os.RemoveAll(filepath.Join(tmpDir, ".git"))

	sum, err := checksumDir(tmpDir)
	if err != nil {
		return "", "", err
	}
	cachedDir := filepath.Join(cacheDir, "git", sum)
	if _, err := os.Stat(cachedDir); os.IsNotExist(err) {
		_ = os.MkdirAll(filepath.Dir(cachedDir), 0755)
		_ = copyDir(tmpDir, cachedDir)
	}
	dst := filepath.Join(pkgRoot, name)
	_ = os.RemoveAll(dst)
	if err := copyDir(tmpDir, dst); err != nil {
		return "", "", err
	}
	return rev, sum, nil
}

func sha256HexBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func CreatePackageTarGz(root string) ([]byte, string, error) {
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return nil, "", err
	}
	var files []string
	err = filepath.WalkDir(rootAbs, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(rootAbs, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		if d.IsDir() {
			if rel == ".git" || rel == ".bazic" || rel == "node_modules" || strings.HasPrefix(rel, ".bazic/") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(rel, ".exe") || rel == AxiomLockFile || rel == LockfileFile {
			return nil
		}
		files = append(files, rel)
		return nil
	})
	if err != nil {
		return nil, "", err
	}
	sort.Strings(files)
	for _, rel := range files {
		full := filepath.Join(rootAbs, filepath.FromSlash(rel))
		data, err := os.ReadFile(full)
		if err != nil {
			return nil, "", err
		}
		hdr := &tar.Header{
			Name:    rel,
			Mode:    0644,
			Size:    int64(len(data)),
			ModTime: time.Unix(0, 0).UTC(),
		}
		if err := tw.WriteHeader(hdr); err != nil {
			return nil, "", err
		}
		if _, err := tw.Write(data); err != nil {
			return nil, "", err
		}
	}
	if err := tw.Close(); err != nil {
		return nil, "", err
	}
	if err := gw.Close(); err != nil {
		return nil, "", err
	}
	raw := buf.Bytes()
	return raw, sha256HexBytes(raw), nil
}

func extractTarGzSafe(raw []byte, dstDir string) error {
	gr, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return err
	}
	defer gr.Close()
	tr := tar.NewReader(gr)
	dstAbs, err := filepath.Abs(dstDir)
	if err != nil {
		return err
	}
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		clean := filepath.Clean(filepath.FromSlash(hdr.Name))
		if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
			return fmt.Errorf("unsafe archive path '%s' (path traversal rejected)", hdr.Name)
		}
		target := filepath.Join(dstAbs, clean)
		rel, err := filepath.Rel(dstAbs, target)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return fmt.Errorf("unsafe archive path '%s'", hdr.Name)
		}
		if hdr.Typeflag == tar.TypeDir {
			if err := os.MkdirAll(target, 0755); err != nil {
				return err
			}
			continue
		}
		if hdr.Typeflag != tar.TypeReg && hdr.Typeflag != tar.TypeRegA {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		f, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
		if err != nil {
			return err
		}
		if _, err := io.Copy(f, tr); err != nil {
			_ = f.Close()
			return err
		}
		_ = f.Close()
	}
	return nil
}

// AxiomPublish packages the project into a deterministic .tar.gz and publishes it to a registry.
func AxiomPublish(root, registryURL, token string) (string, error) {
	m, err := LoadAxiomManifest(root)
	if err != nil {
		return "", err
	}
	if _, err := ParseSemVer(m.Version); err != nil {
		return "", fmt.Errorf("invalid package version '%s': %w", m.Version, err)
	}
	if registryURL == "" {
		registryURL = resolveRegistryURL(m)
	}
	if registryURL == "" {
		return "", fmt.Errorf("registry URL required (pass --registry, set AXIOM_REGISTRY, or configure [registry] url)")
	}
	tarBytes, sum, err := CreatePackageTarGz(root)
	if err != nil {
		return "", err
	}
	u := fmt.Sprintf("%s/api/v1/packages/%s/%s", strings.TrimRight(registryURL, "/"), m.Name, m.Version)
	req, err := http.NewRequest(http.MethodPut, u, bytes.NewReader(tarBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/gzip")
	req.Header.Set("X-Axiom-Sha256", sum)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return "", fmt.Errorf("publish failed (%d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return sum, nil
}

func AxiomVerify(root string) error {
	m, err := LoadAxiomManifest(root)
	if err != nil {
		return err
	}
	lock, err := LoadAxiomLockfile(root)
	if err != nil {
		if len(m.Deps) == 0 && os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("missing or invalid %s: %w (run 'axiom-pm install')", AxiomLockFile, err)
	}
	if lock.Version < 3 {
		return fmt.Errorf("unsupported axiom.lock version %d", lock.Version)
	}
	for name := range m.Deps {
		if _, ok := lock.Packages[name]; !ok {
			return fmt.Errorf("axiom.lock missing dependency '%s'; run 'axiom-pm install'", name)
		}
	}
	var pubKey ed25519.PublicKey
	if lock.SigningPublicKey != "" {
		if decoded, err := base64.StdEncoding.DecodeString(lock.SigningPublicKey); err == nil && len(decoded) == ed25519.PublicKeySize {
			pubKey = ed25519.PublicKey(decoded)
		}
	}
	for name, locked := range lock.Packages {
		pkgDir := filepath.Join(root, ".bazic", "pkg", name)
		sum, err := checksumDir(pkgDir)
		if err != nil {
			return fmt.Errorf("verify '%s': %w", name, err)
		}
		if sum != locked.SHA256 {
			return fmt.Errorf("integrity mismatch for '%s': expected %s got %s; run 'axiom-pm install'", name, locked.SHA256, sum)
		}
		if len(pubKey) == ed25519.PublicKeySize && locked.Signature != "" {
			sig, err := base64.StdEncoding.DecodeString(locked.Signature)
			if err != nil || !ed25519.Verify(pubKey, axiomLockSignPayload(name, locked), sig) {
				return fmt.Errorf("ed25519 signature verification failed for '%s'", name)
			}
		}
	}
	return nil
}

type AuditReport struct {
	PackagesChecked int        `json:"packages_checked"`
	IntegrityErrors []string   `json:"integrity_errors,omitempty"`
	Advisories      []Advisory `json:"advisories,omitempty"`
}

func AxiomAudit(root string) (*AuditReport, error) {
	lock, err := LoadAxiomLockfile(root)
	if err != nil {
		return nil, err
	}
	rep := &AuditReport{}
	names := make([]string, 0, len(lock.Packages))
	for k := range lock.Packages {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, name := range names {
		rep.PackagesChecked++
		pkg := lock.Packages[name]
		pkgDir := filepath.Join(root, ".bazic", "pkg", name)
		sum, err := checksumDir(pkgDir)
		if err != nil {
			rep.IntegrityErrors = append(rep.IntegrityErrors, fmt.Sprintf("%s: missing or unreadable (%v)", name, err))
		} else if sum != pkg.SHA256 {
			rep.IntegrityErrors = append(rep.IntegrityErrors, fmt.Sprintf("%s: sha256 mismatch (lock=%s actual=%s)", name, pkg.SHA256[:12], sum[:12]))
		}
		for _, adv := range pkg.Advisories {
			advCopy := adv
			if advCopy.Title != "" {
				advCopy.Title = fmt.Sprintf("[%s@%s] %s", name, pkg.Version, advCopy.Title)
			}
			rep.Advisories = append(rep.Advisories, advCopy)
		}
	}
	return rep, nil
}

func AxiomTree(root string) (string, error) {
	m, err := LoadAxiomManifest(root)
	if err != nil {
		return "", err
	}
	lock, _ := LoadAxiomLockfile(root)
	var b strings.Builder
	b.WriteString(fmt.Sprintf("%s@%s\n", m.Name, m.Version))
	if lock == nil || len(lock.Packages) == 0 {
		b.WriteString("  (no locked dependencies; run 'axiom-pm install')\n")
		return b.String(), nil
	}
	names := make([]string, 0, len(lock.Packages))
	for k := range lock.Packages {
		names = append(names, k)
	}
	sort.Strings(names)
	for i, name := range names {
		pkg := lock.Packages[name]
		branch := "├── "
		if i == len(names)-1 {
			branch = "└── "
		}
		ver := pkg.Version
		if ver == "" && pkg.Rev != "" {
			if len(pkg.Rev) > 8 {
				ver = "git:" + pkg.Rev[:8]
			} else {
				ver = "git:" + pkg.Rev
			}
		}
		if ver == "" {
			ver = pkg.SourceKind
		}
		shortSum := pkg.SHA256
		if len(shortSum) > 12 {
			shortSum = shortSum[:12]
		}
		b.WriteString(fmt.Sprintf("%s%s (%s) [%s sha256:%s]\n", branch, name, ver, pkg.SourceKind, shortSum))
	}
	return b.String(), nil
}

func axiomLockSignPayload(name string, pkg AxiomLockedPkg) []byte {
	return []byte(name + "|" + pkg.Version + "|" + pkg.SourceKind + "|" + pkg.Source + "|" + pkg.Rev + "|" + pkg.SHA256)
}

func signAxiomLockedPkg(name string, pkg AxiomLockedPkg, priv ed25519.PrivateKey) string {
	sig := ed25519.Sign(priv, axiomLockSignPayload(name, pkg))
	return base64.StdEncoding.EncodeToString(sig)
}
