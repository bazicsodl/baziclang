package bazlint

import (
	"testing"

	"baziclang/internal/lexer"
	"baziclang/internal/parser"
)

func TestASTBackedLintRulesAndCommentMasking(t *testing.T) {
	src := `// print("comment should not trigger BL001")
fn check_rules(x: int): int {
    let x = 5;
    if (x == x) {
    }
    return x;
    let dead = 10;
}
`
	toks, err := lexer.New(src).Tokenize()
	if err != nil {
		t.Fatalf("lex err: %v", err)
	}
	if _, err := parser.New(toks).ParseProgram(); err != nil {
		t.Fatalf("parse err: %v", err)
	}
	issues := lintFile("sample.bz", src)
	gotRules := map[string]bool{}
	for _, iss := range issues {
		gotRules[iss.Rule] = true
	}
	if gotRules["BL001"] {
		t.Fatalf("commented print() should not trigger BL001")
	}
	for _, want := range []string{"BL007", "BL008", "BL009", "BL010"} {
		if !gotRules[want] {
			t.Fatalf("expected AST lint rule %s in issues: %+v", want, issues)
		}
	}
}
