package mir

import "testing"

func TestTreeShakeRemovesUnreachableAndKeepsClosures(t *testing.T) {
	prog := &Program{
		Decls: []Decl{
			&FuncDecl{
				Name: "main",
				CFG: &CFG{
					Entry: "entry",
					Blocks: []*BasicBlock{
						{
							Name: "entry",
							Instrs: []Stmt{
								&CallStmt{Func: "used_helper", Args: []Expr{&ClosureExpr{FuncName: "__closure_1"}}},
							},
						},
					},
				},
			},
			&FuncDecl{Name: "used_helper"},
			&FuncDecl{Name: "__closure_1"},
			&FuncDecl{Name: "unused_stdlib_fn"},
		},
	}
	shaken := TreeShake(prog)
	names := map[string]bool{}
	for _, d := range shaken.Decls {
		if fn, ok := d.(*FuncDecl); ok {
			names[fn.Name] = true
		}
	}
	if !names["main"] || !names["used_helper"] || !names["__closure_1"] {
		t.Fatalf("expected reachable functions kept, got %v", names)
	}
	if names["unused_stdlib_fn"] {
		t.Fatalf("expected unused_stdlib_fn to be eliminated, got %v", names)
	}
}

func TestTreeShakePreservesLibraryWithoutMain(t *testing.T) {
	prog := &Program{
		Decls: []Decl{
			&FuncDecl{Name: "exported_api"},
		},
	}
	shaken := TreeShake(prog)
	if len(shaken.Decls) != 1 {
		t.Fatalf("expected library program untouched, got %d decls", len(shaken.Decls))
	}
}
