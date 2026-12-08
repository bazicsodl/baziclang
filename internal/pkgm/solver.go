package pkgm

import (
	"fmt"
	"sort"
	"strings"
)

// PackageRelease describes a single version of a package in a registry index.
type PackageRelease struct {
	Name       string            `json:"name"`
	Version    string            `json:"version"`
	Tarball    string            `json:"tarball"`
	SHA256     string            `json:"sha256"`
	Deps       map[string]string `json:"deps,omitempty"`
	Yanked     bool              `json:"yanked,omitempty"`
	Advisories []Advisory        `json:"advisories,omitempty"`
}

// Advisory represents a security advisory published for a package version.
type Advisory struct {
	ID       string `json:"id"`
	Severity string `json:"severity"`
	Title    string `json:"title"`
	FixedIn  string `json:"fixed_in,omitempty"`
}

// RegistryIndex provides available releases for packages during dependency resolution.
type RegistryIndex interface {
	ListReleases(name string) ([]PackageRelease, error)
}

type constraintOrigin struct {
	requirer   string
	constraint VersionConstraint
}

// ResolvedGraph is the output of backtracking dependency resolution.
type ResolvedGraph struct {
	Selected map[string]PackageRelease
	Order    []string
}

// SolveDeps resolves a consistent set of package versions satisfying all root and transitive constraints.
// It prefers the newest valid SemVer release for each package and backtracks on diamond conflicts.
func SolveDeps(rootName string, rootReqs map[string]string, index RegistryIndex) (*ResolvedGraph, error) {
	parsedRoot := map[string][]constraintOrigin{}
	names := make([]string, 0, len(rootReqs))
	for k := range rootReqs {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, pkg := range names {
		c, err := ParseConstraint(rootReqs[pkg])
		if err != nil {
			return nil, fmt.Errorf("invalid dependency constraint for '%s': %w", pkg, err)
		}
		parsedRoot[pkg] = []constraintOrigin{{requirer: rootName, constraint: c}}
	}

	releaseCache := map[string][]PackageRelease{}
	getReleases := func(pkg string) ([]PackageRelease, error) {
		if rels, ok := releaseCache[pkg]; ok {
			return rels, nil
		}
		raw, err := index.ListReleases(pkg)
		if err != nil {
			return nil, err
		}
		filtered := make([]PackageRelease, 0, len(raw))
		for _, r := range raw {
			if r.Yanked {
				continue
			}
			if _, err := ParseSemVer(r.Version); err != nil {
				continue
			}
			r.Name = pkg
			filtered = append(filtered, r)
		}
		// Sort newest SemVer first.
		sort.Slice(filtered, func(i, j int) bool {
			vi, _ := ParseSemVer(filtered[i].Version)
			vj, _ := ParseSemVer(filtered[j].Version)
			return vi.Compare(vj) > 0
		})
		releaseCache[pkg] = filtered
		return filtered, nil
	}

	var lastConflict string
	var solve func(selected map[string]PackageRelease, reqs map[string][]constraintOrigin) (map[string]PackageRelease, bool, error)

	solve = func(selected map[string]PackageRelease, reqs map[string][]constraintOrigin) (map[string]PackageRelease, bool, error) {
		// Find next unresolved package in deterministic sorted order.
		var nextPkg string
		reqNames := make([]string, 0, len(reqs))
		for k := range reqs {
			reqNames = append(reqNames, k)
		}
		sort.Strings(reqNames)
		for _, pkg := range reqNames {
			if _, ok := selected[pkg]; !ok {
				nextPkg = pkg
				break
			}
		}
		if nextPkg == "" {
			return selected, true, nil
		}

		releases, err := getReleases(nextPkg)
		if err != nil {
			return nil, false, fmt.Errorf("lookup package '%s': %w", nextPkg, err)
		}
		if len(releases) == 0 {
			lastConflict = fmt.Sprintf("no non-yanked versions available for package '%s'", nextPkg)
			return nil, false, nil
		}

		origins := reqs[nextPkg]
		for _, cand := range releases {
			ver, _ := ParseSemVer(cand.Version)
			if !matchesAll(ver, origins) {
				continue
			}
			// Clone state for backtracking step.
			nextSelected := make(map[string]PackageRelease, len(selected)+1)
			for k, v := range selected {
				nextSelected[k] = v
			}
			nextSelected[nextPkg] = cand

			nextReqs := make(map[string][]constraintOrigin, len(reqs)+len(cand.Deps))
			for k, v := range reqs {
				cp := make([]constraintOrigin, len(v))
				copy(cp, v)
				nextReqs[k] = cp
			}

			compatible := true
			depNames := make([]string, 0, len(cand.Deps))
			for d := range cand.Deps {
				depNames = append(depNames, d)
			}
			sort.Strings(depNames)
			for _, depName := range depNames {
				c, err := ParseConstraint(cand.Deps[depName])
				if err != nil {
					return nil, false, fmt.Errorf("package '%s@%s' has invalid constraint for '%s': %w", nextPkg, cand.Version, depName, err)
				}
				origin := constraintOrigin{requirer: fmt.Sprintf("%s@%s", nextPkg, cand.Version), constraint: c}
				nextReqs[depName] = append(nextReqs[depName], origin)
				if chosen, ok := nextSelected[depName]; ok {
					chosenVer, _ := ParseSemVer(chosen.Version)
					if !c.Matches(chosenVer) {
						lastConflict = formatConflict(depName, nextReqs[depName])
						compatible = false
						break
					}
				}
			}
			if !compatible {
				continue
			}

			res, ok, err := solve(nextSelected, nextReqs)
			if err != nil {
				return nil, false, err
			}
			if ok {
				return res, true, nil
			}
		}
		if lastConflict == "" {
			lastConflict = formatConflict(nextPkg, origins)
		}
		return nil, false, nil
	}

	selected, ok, err := solve(map[string]PackageRelease{}, parsedRoot)
	if err != nil {
		return nil, err
	}
	if !ok {
		if lastConflict == "" {
			lastConflict = "unable to satisfy dependency constraints"
		}
		return nil, fmt.Errorf("dependency resolution failed: %s", lastConflict)
	}

	order := make([]string, 0, len(selected))
	for k := range selected {
		order = append(order, k)
	}
	sort.Strings(order)
	return &ResolvedGraph{Selected: selected, Order: order}, nil
}

func matchesAll(v SemVer, origins []constraintOrigin) bool {
	for _, o := range origins {
		if !o.constraint.Matches(v) {
			return false
		}
	}
	return true
}

func formatConflict(pkg string, origins []constraintOrigin) string {
	parts := make([]string, 0, len(origins))
	for _, o := range origins {
		parts = append(parts, fmt.Sprintf("%s requires %s", o.requirer, o.constraint.Raw))
	}
	return fmt.Sprintf("conflict on '%s' (%s)", pkg, strings.Join(parts, "; "))
}
