package pkgm

import (
	"fmt"
	"strconv"
	"strings"
)

// SemVer represents a Semantic Versioning 2.0.0 version.
type SemVer struct {
	Major      int
	Minor      int
	Patch      int
	Prerelease string
	Build      string
}

func ParseSemVer(raw string) (SemVer, error) {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "v")
	if s == "" {
		return SemVer{}, fmt.Errorf("empty semver")
	}
	var build, pre string
	if idx := strings.IndexByte(s, '+'); idx >= 0 {
		build = s[idx+1:]
		s = s[:idx]
	}
	if idx := strings.IndexByte(s, '-'); idx >= 0 {
		pre = s[idx+1:]
		s = s[:idx]
	}
	parts := strings.Split(s, ".")
	if len(parts) < 1 || len(parts) > 3 {
		return SemVer{}, fmt.Errorf("invalid semver '%s'", raw)
	}
	nums := [3]int{}
	for i, p := range parts {
		if p == "" {
			return SemVer{}, fmt.Errorf("invalid semver '%s'", raw)
		}
		v, err := strconv.Atoi(p)
		if err != nil || v < 0 {
			return SemVer{}, fmt.Errorf("invalid semver '%s'", raw)
		}
		nums[i] = v
	}
	return SemVer{
		Major:      nums[0],
		Minor:      nums[1],
		Patch:      nums[2],
		Prerelease: pre,
		Build:      build,
	}, nil
}

func (v SemVer) String() string {
	base := fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
	if v.Prerelease != "" {
		base += "-" + v.Prerelease
	}
	if v.Build != "" {
		base += "+" + v.Build
	}
	return base
}

// Compare returns -1 if v < o, 0 if v == o, +1 if v > o (per SemVer 2.0.0).
func (v SemVer) Compare(o SemVer) int {
	if v.Major != o.Major {
		return cmpInt(v.Major, o.Major)
	}
	if v.Minor != o.Minor {
		return cmpInt(v.Minor, o.Minor)
	}
	if v.Patch != o.Patch {
		return cmpInt(v.Patch, o.Patch)
	}
	if v.Prerelease == o.Prerelease {
		return 0
	}
	if v.Prerelease == "" {
		return 1
	}
	if o.Prerelease == "" {
		return -1
	}
	ap := strings.Split(v.Prerelease, ".")
	bp := strings.Split(o.Prerelease, ".")
	for i := 0; i < len(ap) && i < len(bp); i++ {
		if ap[i] == bp[i] {
			continue
		}
		ai, aErr := strconv.Atoi(ap[i])
		bi, bErr := strconv.Atoi(bp[i])
		switch {
		case aErr == nil && bErr == nil:
			return cmpInt(ai, bi)
		case aErr == nil:
			return -1
		case bErr == nil:
			return 1
		default:
			if ap[i] < bp[i] {
				return -1
			}
			return 1
		}
	}
	return cmpInt(len(ap), len(bp))
}

func cmpInt(a, b int) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

type versionAtom struct {
	op  string // "=", "!=", ">", ">=", "<", "<=", "^", "~", "*"
	ver SemVer
}

// VersionConstraint is a conjunction (AND) of version comparisons.
type VersionConstraint struct {
	Raw   string
	atoms []versionAtom
}

func ParseConstraint(raw string) (VersionConstraint, error) {
	s := strings.TrimSpace(raw)
	if s == "" || s == "*" || s == "latest" {
		return VersionConstraint{Raw: "*", atoms: []versionAtom{{op: "*"}}}, nil
	}
	parts := strings.Split(s, ",")
	atoms := make([]versionAtom, 0, len(parts))
	for _, part := range parts {
		p := strings.TrimSpace(part)
		if p == "" {
			continue
		}
		if p == "*" {
			atoms = append(atoms, versionAtom{op: "*"})
			continue
		}
		op := "="
		for _, candidate := range []string{">=", "<=", "!=", ">", "<", "^", "~", "="} {
			if strings.HasPrefix(p, candidate) {
				op = candidate
				p = strings.TrimSpace(p[len(candidate):])
				break
			}
		}
		v, err := ParseSemVer(p)
		if err != nil {
			return VersionConstraint{}, fmt.Errorf("invalid constraint '%s': %w", raw, err)
		}
		atoms = append(atoms, versionAtom{op: op, ver: v})
	}
	if len(atoms) == 0 {
		return VersionConstraint{}, fmt.Errorf("empty constraint '%s'", raw)
	}
	return VersionConstraint{Raw: raw, atoms: atoms}, nil
}

func (c VersionConstraint) Matches(v SemVer) bool {
	for _, a := range c.atoms {
		if !a.matches(v) {
			return false
		}
	}
	return true
}

func (a versionAtom) matches(v SemVer) bool {
	switch a.op {
	case "*":
		return v.Prerelease == ""
	case "=":
		return v.Compare(a.ver) == 0
	case "!=":
		return v.Compare(a.ver) != 0
	case ">":
		return v.Compare(a.ver) > 0
	case ">=":
		return v.Compare(a.ver) >= 0
	case "<":
		return v.Compare(a.ver) < 0
	case "<=":
		return v.Compare(a.ver) <= 0
	case "^":
		if v.Compare(a.ver) < 0 {
			return false
		}
		var upper SemVer
		if a.ver.Major > 0 {
			upper = SemVer{Major: a.ver.Major + 1}
		} else if a.ver.Minor > 0 {
			upper = SemVer{Major: 0, Minor: a.ver.Minor + 1}
		} else {
			upper = SemVer{Major: 0, Minor: 0, Patch: a.ver.Patch + 1}
		}
		return v.Compare(upper) < 0
	case "~":
		if v.Compare(a.ver) < 0 {
			return false
		}
		upper := SemVer{Major: a.ver.Major, Minor: a.ver.Minor + 1}
		return v.Compare(upper) < 0
	default:
		return false
	}
}
