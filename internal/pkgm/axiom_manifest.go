package pkgm

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const AxiomManifestFile = "axiom.toml"
const AxiomLockFile = "axiom.lock"

// AxiomDepSpec represents a single dependency in axiom.toml.
type AxiomDepSpec struct {
	Version string // SemVer constraint for registry deps (e.g. "^1.2.0")
	Path    string // Local filesystem path
	Git     string // Git repository URL or local path
	Rev     string // Optional git commit hash
	Tag     string // Optional git tag
	Branch  string // Optional git branch
}

func (d AxiomDepSpec) Kind() string {
	if d.Path != "" {
		return "local_path"
	}
	if d.Git != "" {
		return "git"
	}
	return "registry"
}

// NativeConfig describes native C/C++ build and link metadata in axiom.toml [native].
type NativeConfig struct {
	Libs        []string
	LibDirs     []string
	IncludeDirs []string
	CSources    []string
	CFlags      []string
	LDFlags     []string
	PkgConfig   []string
}

func (n NativeConfig) IsEmpty() bool {
	return len(n.Libs) == 0 &&
		len(n.LibDirs) == 0 &&
		len(n.IncludeDirs) == 0 &&
		len(n.CSources) == 0 &&
		len(n.CFlags) == 0 &&
		len(n.LDFlags) == 0 &&
		len(n.PkgConfig) == 0
}

// AxiomManifest is the official axiom-pm project manifest (axiom.toml).
type AxiomManifest struct {
	Name        string
	Version     string
	Description string
	License     string
	Entry       string
	RegistryURL string
	Deps        map[string]AxiomDepSpec
	Native      NativeConfig
}

func HasAxiomManifest(root string) bool {
	_, err := os.Stat(filepath.Join(root, AxiomManifestFile))
	return err == nil
}

func LoadAxiomManifest(root string) (*AxiomManifest, error) {
	p := filepath.Join(root, AxiomManifestFile)
	data, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	return ParseAxiomTOML(string(data))
}

func SaveAxiomManifest(root string, m *AxiomManifest) error {
	if m.Version == "" {
		m.Version = "0.1.0"
	}
	if m.Entry == "" {
		m.Entry = "src/main.bz"
	}
	content := FormatAxiomTOML(m)
	return os.WriteFile(filepath.Join(root, AxiomManifestFile), []byte(content), 0644)
}

func FormatAxiomTOML(m *AxiomManifest) string {
	var b strings.Builder
	b.WriteString("[package]\n")
	b.WriteString(fmt.Sprintf("name = %q\n", m.Name))
	ver := m.Version
	if ver == "" {
		ver = "0.1.0"
	}
	b.WriteString(fmt.Sprintf("version = %q\n", ver))
	if m.Description != "" {
		b.WriteString(fmt.Sprintf("description = %q\n", m.Description))
	}
	if m.License != "" {
		b.WriteString(fmt.Sprintf("license = %q\n", m.License))
	}
	entry := m.Entry
	if entry == "" {
		entry = "src/main.bz"
	}
	b.WriteString(fmt.Sprintf("entry = %q\n", entry))

	if m.RegistryURL != "" {
		b.WriteString("\n[registry]\n")
		b.WriteString(fmt.Sprintf("url = %q\n", m.RegistryURL))
	}

	b.WriteString("\n[dependencies]\n")
	names := make([]string, 0, len(m.Deps))
	for k := range m.Deps {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		d := m.Deps[k]
		switch d.Kind() {
		case "local_path":
			b.WriteString(fmt.Sprintf("%s = { path = %q }\n", k, filepath.ToSlash(d.Path)))
		case "git":
			parts := []string{fmt.Sprintf("git = %q", d.Git)}
			if d.Tag != "" {
				parts = append(parts, fmt.Sprintf("tag = %q", d.Tag))
			}
			if d.Branch != "" {
				parts = append(parts, fmt.Sprintf("branch = %q", d.Branch))
			}
			if d.Rev != "" {
				parts = append(parts, fmt.Sprintf("rev = %q", d.Rev))
			}
			b.WriteString(fmt.Sprintf("%s = { %s }\n", k, strings.Join(parts, ", ")))
		default:
			ver := d.Version
			if ver == "" {
				ver = "*"
			}
			b.WriteString(fmt.Sprintf("%s = %q\n", k, ver))
		}
	}

	if !m.Native.IsEmpty() {
		b.WriteString("\n[native]\n")
		writeTOMLStringArray(&b, "libs", m.Native.Libs)
		writeTOMLStringArray(&b, "lib_dirs", m.Native.LibDirs)
		writeTOMLStringArray(&b, "include_dirs", m.Native.IncludeDirs)
		writeTOMLStringArray(&b, "c_sources", m.Native.CSources)
		writeTOMLStringArray(&b, "cflags", m.Native.CFlags)
		writeTOMLStringArray(&b, "ldflags", m.Native.LDFlags)
		writeTOMLStringArray(&b, "pkg_config", m.Native.PkgConfig)
	}
	return b.String()
}

func writeTOMLStringArray(b *strings.Builder, key string, items []string) {
	if len(items) == 0 {
		return
	}
	quoted := make([]string, len(items))
	for i, s := range items {
		quoted[i] = fmt.Sprintf("%q", s)
	}
	b.WriteString(fmt.Sprintf("%s = [%s]\n", key, strings.Join(quoted, ", ")))
}

func ParseAxiomTOML(src string) (*AxiomManifest, error) {
	m := &AxiomManifest{
		Version: "0.1.0",
		Entry:   "src/main.bz",
		Deps:    map[string]AxiomDepSpec{},
	}
	section := ""
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	for lineNo, raw := range lines {
		line := stripTOMLComment(raw)
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.TrimSpace(line[1 : len(line)-1])
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq < 0 {
			return nil, fmt.Errorf("axiom.toml:%d: expected key = value", lineNo+1)
		}
		key := strings.TrimSpace(line[:eq])
		val := strings.TrimSpace(line[eq+1:])
		switch section {
		case "package":
			s, err := unquoteTOMLString(val)
			if err != nil {
				return nil, fmt.Errorf("axiom.toml:%d: %w", lineNo+1, err)
			}
			switch key {
			case "name":
				m.Name = s
			case "version":
				m.Version = s
			case "description":
				m.Description = s
			case "license":
				m.License = s
			case "entry":
				m.Entry = s
			}
		case "registry":
			s, err := unquoteTOMLString(val)
			if err != nil {
				return nil, fmt.Errorf("axiom.toml:%d: %w", lineNo+1, err)
			}
			if key == "url" {
				m.RegistryURL = s
			}
		case "dependencies":
			if err := validateAlias(key); err != nil {
				return nil, fmt.Errorf("axiom.toml:%d: %w", lineNo+1, err)
			}
			dep, err := parseTOMLDepSpec(val)
			if err != nil {
				return nil, fmt.Errorf("axiom.toml:%d: dependency '%s': %w", lineNo+1, key, err)
			}
			m.Deps[key] = dep
		case "native":
			arr, err := parseTOMLStringArray(val)
			if err != nil {
				return nil, fmt.Errorf("axiom.toml:%d: [native].%s: %w", lineNo+1, key, err)
			}
			switch key {
			case "libs":
				m.Native.Libs = arr
			case "lib_dirs":
				m.Native.LibDirs = arr
			case "include_dirs":
				m.Native.IncludeDirs = arr
			case "c_sources":
				m.Native.CSources = arr
			case "cflags":
				m.Native.CFlags = arr
			case "ldflags":
				m.Native.LDFlags = arr
			case "pkg_config":
				m.Native.PkgConfig = arr
			default:
				return nil, fmt.Errorf("axiom.toml:%d: unknown [native] field '%s'", lineNo+1, key)
			}
		}
	}
	if m.Name == "" {
		return nil, fmt.Errorf("axiom.toml: missing [package] name")
	}
	return m, nil
}

func stripTOMLComment(line string) string {
	inQuotes := false
	escaped := false
	for i := 0; i < len(line); i++ {
		c := line[i]
		if escaped {
			escaped = false
			continue
		}
		if c == '\\' && inQuotes {
			escaped = true
			continue
		}
		if c == '"' {
			inQuotes = !inQuotes
			continue
		}
		if c == '#' && !inQuotes {
			return line[:i]
		}
	}
	return line
}

func unquoteTOMLString(val string) (string, error) {
	val = strings.TrimSpace(val)
	if len(val) < 2 || val[0] != '"' || val[len(val)-1] != '"' {
		return "", fmt.Errorf("expected quoted string, got %q", val)
	}
	var out strings.Builder
	for i := 1; i < len(val)-1; i++ {
		if val[i] == '\\' && i+1 < len(val)-1 {
			i++
			switch val[i] {
			case 'n':
				out.WriteByte('\n')
			case 't':
				out.WriteByte('\t')
			case 'r':
				out.WriteByte('\r')
			case '"':
				out.WriteByte('"')
			case '\\':
				out.WriteByte('\\')
			default:
				out.WriteByte(val[i])
			}
		} else {
			out.WriteByte(val[i])
		}
	}
	return out.String(), nil
}

func parseTOMLDepSpec(val string) (AxiomDepSpec, error) {
	val = strings.TrimSpace(val)
	if strings.HasPrefix(val, "\"") {
		s, err := unquoteTOMLString(val)
		if err != nil {
			return AxiomDepSpec{}, err
		}
		return AxiomDepSpec{Version: s}, nil
	}
	if !strings.HasPrefix(val, "{") || !strings.HasSuffix(val, "}") {
		return AxiomDepSpec{}, fmt.Errorf("expected version string or inline table, got %q", val)
	}
	inner := strings.TrimSpace(val[1 : len(val)-1])
	spec := AxiomDepSpec{}
	if inner == "" {
		return spec, nil
	}
	pairs := splitTOMLInlineTable(inner)
	for _, pair := range pairs {
		eq := strings.IndexByte(pair, '=')
		if eq < 0 {
			return AxiomDepSpec{}, fmt.Errorf("invalid inline table entry %q", pair)
		}
		k := strings.TrimSpace(pair[:eq])
		v, err := unquoteTOMLString(strings.TrimSpace(pair[eq+1:]))
		if err != nil {
			return AxiomDepSpec{}, err
		}
		switch k {
		case "version":
			spec.Version = v
		case "path":
			spec.Path = v
		case "git":
			spec.Git = v
		case "rev":
			spec.Rev = v
		case "tag":
			spec.Tag = v
		case "branch":
			spec.Branch = v
		default:
			return AxiomDepSpec{}, fmt.Errorf("unknown dependency field '%s'", k)
		}
	}
	return spec, nil
}

func splitTOMLInlineTable(s string) []string {
	var out []string
	start := 0
	inQuotes := false
	escaped := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if escaped {
			escaped = false
			continue
		}
		if c == '\\' && inQuotes {
			escaped = true
			continue
		}
		if c == '"' {
			inQuotes = !inQuotes
			continue
		}
		if c == ',' && !inQuotes {
			part := strings.TrimSpace(s[start:i])
			if part != "" {
				out = append(out, part)
			}
			start = i + 1
		}
	}
	if tail := strings.TrimSpace(s[start:]); tail != "" {
		out = append(out, tail)
	}
	return out
}

func parseTOMLStringArray(val string) ([]string, error) {
	val = strings.TrimSpace(val)
	if strings.HasPrefix(val, "\"") {
		s, err := unquoteTOMLString(val)
		if err != nil {
			return nil, err
		}
		return []string{s}, nil
	}
	if !strings.HasPrefix(val, "[") || !strings.HasSuffix(val, "]") {
		return nil, fmt.Errorf("expected string array [...], got %q", val)
	}
	inner := strings.TrimSpace(val[1 : len(val)-1])
	if inner == "" {
		return nil, nil
	}
	parts := splitTOMLInlineTable(inner)
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		s, err := unquoteTOMLString(strings.TrimSpace(p))
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}

// CollectNativeBuildConfig merges [native] build metadata from projectRoot/axiom.toml
// and every installed package in projectRoot/.bazic/pkg/*/axiom.toml, resolving
// relative paths against each manifest's own directory.
func CollectNativeBuildConfig(projectRoot string) (NativeConfig, error) {
	var merged NativeConfig
	if strings.TrimSpace(projectRoot) == "" {
		return merged, nil
	}
	seenLibs := map[string]bool{}
	seenLibDirs := map[string]bool{}
	seenIncDirs := map[string]bool{}
	seenCSrc := map[string]bool{}
	seenCFlags := map[string]bool{}
	seenLDFlags := map[string]bool{}
	seenPkgCfg := map[string]bool{}

	appendUnique := func(dst *[]string, seen map[string]bool, items []string, baseDir string, resolvePath bool) {
		for _, item := range items {
			item = strings.TrimSpace(item)
			if item == "" {
				continue
			}
			v := item
			if resolvePath && !filepath.IsAbs(v) {
				v = filepath.Clean(filepath.Join(baseDir, filepath.FromSlash(v)))
			}
			if !seen[v] {
				seen[v] = true
				*dst = append(*dst, v)
			}
		}
	}

	addFromDir := func(dir string) error {
		if !HasAxiomManifest(dir) {
			return nil
		}
		m, err := LoadAxiomManifest(dir)
		if err != nil {
			return err
		}
		if m.Native.IsEmpty() {
			return nil
		}
		appendUnique(&merged.CSources, seenCSrc, m.Native.CSources, dir, true)
		appendUnique(&merged.IncludeDirs, seenIncDirs, m.Native.IncludeDirs, dir, true)
		appendUnique(&merged.LibDirs, seenLibDirs, m.Native.LibDirs, dir, true)
		appendUnique(&merged.Libs, seenLibs, m.Native.Libs, dir, false)
		appendUnique(&merged.CFlags, seenCFlags, m.Native.CFlags, dir, false)
		appendUnique(&merged.LDFlags, seenLDFlags, m.Native.LDFlags, dir, false)
		appendUnique(&merged.PkgConfig, seenPkgCfg, m.Native.PkgConfig, dir, false)
		return nil
	}

	if err := addFromDir(projectRoot); err != nil {
		return merged, err
	}
	pkgRoot := filepath.Join(projectRoot, ".bazic", "pkg")
	entries, err := os.ReadDir(pkgRoot)
	if err == nil {
		names := make([]string, 0, len(entries))
		for _, e := range entries {
			if e.IsDir() {
				names = append(names, e.Name())
			}
		}
		sort.Strings(names)
		for _, name := range names {
			if err := addFromDir(filepath.Join(pkgRoot, name)); err != nil {
				return merged, err
			}
		}
	}
	return merged, nil
}
