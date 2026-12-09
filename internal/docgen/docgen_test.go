package docgen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractAndRenderMarkdownAndHTML(t *testing.T) {
	src := `/// Represents a 2D coordinate.
pub struct Point {
    x: float
    y: float
}

/// Geometric shape variants.
pub enum Shape {
    Circle(float),
    Point
}

/// Computes Euclidean distance squared from origin.
pub fn dist_sq(p: Point): float {
    return p.x * p.x + p.y * p.y
}

fn private_helper(): int {
    return 1
}
`
	tmp := t.TempDir()
	f := filepath.Join(tmp, "geom.bz")
	if err := os.WriteFile(f, []byte(src), 0644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	md, err := Generate(f, Options{Format: "md"})
	if err != nil {
		t.Fatalf("Generate md failed: %v", err)
	}
	for _, want := range []string{
		"pub struct Point",
		"Represents a 2D coordinate.",
		"Circle(float)",
		"pub fn dist_sq(p: Point): float",
		"Computes Euclidean distance squared",
	} {
		if !strings.Contains(md, want) {
			t.Fatalf("expected markdown doc to contain %q\n%s", want, md)
		}
	}
	if strings.Contains(md, "private_helper") {
		t.Fatalf("did not expect private_helper without IncludePrivate")
	}

	htmlOut, err := Generate(f, Options{Format: "html", IncludePrivate: true})
	if err != nil {
		t.Fatalf("Generate html failed: %v", err)
	}
	if !strings.Contains(htmlOut, "<!doctype html>") || !strings.Contains(htmlOut, "private_helper") {
		t.Fatalf("unexpected html output:\n%s", htmlOut)
	}
}
