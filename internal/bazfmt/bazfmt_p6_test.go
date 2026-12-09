package bazfmt

import (
	"strings"
	"testing"
)

func TestFormatPreservesDocAndHeaderCommentsAndNormalizesCRLF(t *testing.T) {
	src := "// File header comment\r\n\r\n/// Adds two integers.\r\npub fn add(a: int, b: int): int {\r\nreturn a + b\r\n}\r\n"
	out, err := Format(src)
	if err != nil {
		t.Fatalf("Format failed: %v", err)
	}
	if strings.Contains(out, "\r") {
		t.Fatalf("expected LF-only output, got CR")
	}
	for _, want := range []string{
		"// File header comment",
		"/// Adds two integers.",
		"pub fn add(a: int, b: int): int {",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected %q in formatted output:\n%s", want, out)
		}
	}
	// Idempotency check
	out2, err := Format(out)
	if err != nil {
		t.Fatalf("second Format failed: %v", err)
	}
	if out != out2 {
		t.Fatalf("Format is not idempotent:\n--- first ---\n%s\n--- second ---\n%s", out, out2)
	}
}
