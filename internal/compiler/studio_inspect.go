package compiler

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"baziclang/internal/ast"
)

// instrumentStudioInspectAST wraps inspectable `bz_*` UI component calls in the entry
// file with `bz_with_ast(call, "<basename>:<line>:<col>:<callee>")` when
// BAZIC_STUDIO_INSPECT=1 is enabled, giving Bazic Studio exact AST-to-DOM mapping.
func instrumentStudioInspectAST(prog *ast.Program, entryFile string) {
	if prog == nil || strings.TrimSpace(os.Getenv("BAZIC_STUDIO_INSPECT")) != "1" {
		return
	}
	importsStd := false
	for _, d := range prog.Decls {
		if imp, ok := d.(*ast.ImportDecl); ok && imp.Path == "std" {
			importsStd = true
			break
		}
	}
	if !importsStd {
		return
	}
	base := filepath.Base(entryFile)
	var rewriteExpr func(e ast.Expr) ast.Expr
	var rewriteStmt func(s ast.Stmt)
	var rewriteBlock func(b *ast.BlockStmt)

	isInspectable := func(name string) bool {
		if !strings.HasPrefix(name, "bz_") {
			return false
		}
		switch name {
		case "bz_el", "bz_no_children", "bz_text", "bz_raw", "bz_fragment", "bz_empty",
			"bz_when", "bz_with_attr", "bz_with_id", "bz_with_key", "bz_with_ast",
			"bz_on_click", "bz_on_input", "bz_on_submit",
			"bz_escape_html", "bz_is_void_tag", "bz_default_css":
			return false
		}
		return true
	}

	rewriteExpr = func(e ast.Expr) ast.Expr {
		if e == nil {
			return nil
		}
		switch ex := e.(type) {
		case *ast.CallExpr:
			for i, a := range ex.Args {
				ex.Args[i] = rewriteExpr(a)
			}
			if isInspectable(ex.Callee) && ex.Span().Start.Line > 0 {
				sp := ex.Span()
				astID := fmt.Sprintf("%s:%d:%d:%s", base, sp.Start.Line, sp.Start.Col, ex.Callee)
				return &ast.CallExpr{
					NodeInfo: ex.NodeInfo,
					Callee:   "bz_with_ast",
					Args: []ast.Expr{
						ex,
						&ast.StringExpr{NodeInfo: ex.NodeInfo, Value: astID},
					},
				}
			}
			return ex
		case *ast.BinaryExpr:
			ex.Left = rewriteExpr(ex.Left)
			ex.Right = rewriteExpr(ex.Right)
		case *ast.UnaryExpr:
			ex.Right = rewriteExpr(ex.Right)
		case *ast.FieldAccessExpr:
			ex.Object = rewriteExpr(ex.Object)
		case *ast.IndexExpr:
			ex.Target = rewriteExpr(ex.Target)
			ex.Index = rewriteExpr(ex.Index)
		case *ast.ArrayLitExpr:
			for i, el := range ex.Elements {
				ex.Elements[i] = rewriteExpr(el)
			}
		case *ast.MapLitExpr:
			for i := range ex.Entries {
				ex.Entries[i].Key = rewriteExpr(ex.Entries[i].Key)
				ex.Entries[i].Value = rewriteExpr(ex.Entries[i].Value)
			}
		case *ast.StructLitExpr:
			for i := range ex.Fields {
				ex.Fields[i].Value = rewriteExpr(ex.Fields[i].Value)
			}
		case *ast.FuncLitExpr:
			rewriteBlock(ex.Body)
		case *ast.MatchExpr:
			ex.Subject = rewriteExpr(ex.Subject)
			for i := range ex.Arms {
				ex.Arms[i].Guard = rewriteExpr(ex.Arms[i].Guard)
				ex.Arms[i].Value = rewriteExpr(ex.Arms[i].Value)
			}
		}
		return e
	}

	rewriteStmt = func(s ast.Stmt) {
		if s == nil {
			return
		}
		switch st := s.(type) {
		case *ast.LetStmt:
			st.Init = rewriteExpr(st.Init)
		case *ast.AssignStmt:
			st.Target = rewriteExpr(st.Target)
			st.Value = rewriteExpr(st.Value)
		case *ast.ExprStmt:
			st.Expr = rewriteExpr(st.Expr)
		case *ast.ReturnStmt:
			st.Value = rewriteExpr(st.Value)
		case *ast.IfStmt:
			st.Cond = rewriteExpr(st.Cond)
			rewriteBlock(st.Then)
			rewriteBlock(st.Else)
		case *ast.WhileStmt:
			st.Cond = rewriteExpr(st.Cond)
			rewriteBlock(st.Body)
		case *ast.MatchStmt:
			st.Subject = rewriteExpr(st.Subject)
			for i := range st.Arms {
				st.Arms[i].Guard = rewriteExpr(st.Arms[i].Guard)
				rewriteBlock(st.Arms[i].Body)
			}
		}
	}

	rewriteBlock = func(b *ast.BlockStmt) {
		if b == nil {
			return
		}
		for _, st := range b.Stmts {
			rewriteStmt(st)
		}
	}

	for _, d := range prog.Decls {
		switch decl := d.(type) {
		case *ast.FuncDecl:
			rewriteBlock(decl.Body)
		case *ast.GlobalLetDecl:
			decl.Init = rewriteExpr(decl.Init)
		}
	}
}
