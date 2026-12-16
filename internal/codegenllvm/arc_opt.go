package codegenllvm

import (
	"regexp"
	"strings"
)

type ARCStats struct {
	ImmortalElided int
	PairsElided    int
}

var (
	reImmortalStrDef = regexp.MustCompile(`^\s*(%[A-Za-z0-9_.]+)\s*=\s*getelementptr\s+inbounds\s+\(\[\d+\s+x\s+i8\],\s*ptr\s+@\.str\d+`)
	reRetainCall     = regexp.MustCompile(`^\s*call\s+void\s+@__bazic_rc_retain\(ptr\s+([^,)\s]+)\)(?:\s*,.*)?$`)
	reReleaseCall    = regexp.MustCompile(`^\s*call\s+void\s+@__bazic_rc_release\(ptr\s+([^,)\s]+)\)(?:\s*,.*)?$`)
	reAnyCall        = regexp.MustCompile(`\bcall\b[^@]*@([A-Za-z0-9_.$]+)`)
)

// readOnlyNonReleasingCallee returns true for runtime functions guaranteed never to
// decrement refcounts or mutate ARC ownership of any pointer.
func readOnlyNonReleasingCallee(name string) bool {
	switch name {
	case "strlen", "strcmp", "strncmp", "strstr", "memcmp",
		"bazic_len", "bazic_contains", "bazic_starts_with", "bazic_ends_with",
		"__std_str_index_of", "__std_str_byte_len", "__bazic_map_len", "__bazic_map_has",
		"__bazic_arr_bounds_check", "__bazic_slice_bounds_check",
		"llvm.sadd.with.overflow.i64", "llvm.ssub.with.overflow.i64", "llvm.smul.with.overflow.i64":
		return true
	default:
		return false
	}
}

// optimizeLLVMARC runs two sound intra-procedural ARC optimizations over emitted
// LLVM IR function bodies:
//  1. Immortal Literal & Null Elision: removes __bazic_rc_retain/__bazic_rc_release
//     on `null` and compile-time static string literals (@.strN).
//  2. Same-Block Cancelable Retain/Release Pair Elision: removes matching
//     retain(v) ... release(v) pairs within the same basic block when no intervening
//     instruction can escape or release `v`.
func optimizeLLVMARC(ir string) (string, ARCStats) {
	lines := strings.Split(ir, "\n")
	var stats ARCStats
	out := make([]string, 0, len(lines))

	i := 0
	for i < len(lines) {
		line := lines[i]
		if !strings.HasPrefix(line, "define ") {
			out = append(out, line)
			i++
			continue
		}
		// Collect full function body up to closing "}"
		fnStart := i
		i++
		for i < len(lines) {
			if lines[i] == "}" {
				i++
				break
			}
			i++
		}
		optFn, fnStats := optimizeFunctionARC(lines[fnStart:i])
		stats.ImmortalElided += fnStats.ImmortalElided
		stats.PairsElided += fnStats.PairsElided
		out = append(out, optFn...)
	}
	return strings.Join(out, "\n"), stats
}

func optimizeFunctionARC(fnLines []string) ([]string, ARCStats) {
	var stats ARCStats
	immortal := map[string]bool{"null": true}
	for _, line := range fnLines {
		if m := reImmortalStrDef.FindStringSubmatch(line); m != nil {
			immortal[m[1]] = true
		}
	}

	// Pass 1: Elide retain/release on immortal string literals and null.
	kept := make([]string, 0, len(fnLines))
	for _, line := range fnLines {
		if m := reRetainCall.FindStringSubmatch(line); m != nil {
			if immortal[m[1]] {
				stats.ImmortalElided++
				continue
			}
		}
		if m := reReleaseCall.FindStringSubmatch(line); m != nil {
			if immortal[m[1]] {
				stats.ImmortalElided++
				continue
			}
		}
		kept = append(kept, line)
	}

	// Pass 2: Same-block cancelable retain(v) ... release(v) elision.
	dead := make([]bool, len(kept))
	for idx := 0; idx < len(kept); idx++ {
		if dead[idx] {
			continue
		}
		m := reRetainCall.FindStringSubmatch(kept[idx])
		if m == nil {
			continue
		}
		reg := m[1]
		if !strings.HasPrefix(reg, "%") {
			continue
		}
		for j := idx + 1; j < len(kept); j++ {
			if dead[j] {
				continue
			}
			t := strings.TrimSpace(kept[j])
			if t == "" || strings.HasPrefix(t, ";") {
				continue
			}
			// Stop at basic block boundaries or control-flow terminators.
			if strings.HasSuffix(t, ":") || t == "}" ||
				strings.HasPrefix(t, "br ") || strings.HasPrefix(t, "ret ") ||
				strings.HasPrefix(t, "switch ") || strings.HasPrefix(t, "unreachable") {
				break
			}
			if rm := reReleaseCall.FindStringSubmatch(kept[j]); rm != nil && rm[1] == reg {
				dead[idx] = true
				dead[j] = true
				stats.PairsElided++
				break
			}
			// If `reg` is stored to memory, it escapes and needs the retain.
			if strings.HasPrefix(t, "store ") && strings.Contains(t, "ptr "+reg+",") {
				break
			}
			// If any call occurs that is not guaranteed read-only/non-releasing, stop conservatively.
			if cm := reAnyCall.FindStringSubmatch(t); cm != nil {
				if !readOnlyNonReleasingCallee(cm[1]) {
					break
				}
			}
		}
	}

	res := make([]string, 0, len(kept))
	for idx, line := range kept {
		if !dead[idx] {
			res = append(res, line)
		}
	}
	return res, stats
}
