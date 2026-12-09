package main

import (
	"strings"
	"testing"
)

func TestWorkspaceHoverCompletionAndCrossFileDefinition(t *testing.T) {
	libText := `/// Computes the square of n.
pub fn square(n: int): int {
    return n * n
}
`
	appText := `fn main(): void {
    let x = square(4)
    println(x)
}
`
	docs := map[string]*docState{
		"file:///lib.bz": {Text: libText, Symbols: indexSymbols(libText)},
		"file:///app.bz": {Text: appText, Symbols: indexSymbols(appText)},
	}

	// Hover from app.bz resolves AST signature + /// doc comment from lib.bz
	h := hoverForWorkspace("file:///app.bz", "square", docs)
	if !strings.Contains(h, "pub fn square(n: int): int") || !strings.Contains(h, "Computes the square of n.") {
		t.Fatalf("unexpected workspace hover: %q", h)
	}

	// Cross-file definition from app.bz jumps to lib.bz
	defs := findDefinitions("file:///app.bz", "square", docs)
	if len(defs) != 1 || defs[0].URI != "file:///lib.bz" {
		t.Fatalf("expected cross-file definition in file:///lib.bz, got %+v", defs)
	}

	// Completion includes workspace symbol 'square'
	items := completionItemsWithWorkspace(docs)
	found := false
	for _, it := range items {
		if it.Label == "square" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected workspace symbol 'square' in completion items")
	}
}
