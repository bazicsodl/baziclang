package compiler

import (
	"fmt"
	"strings"

	"baziclang/internal/ast"
	"baziclang/internal/source"
	baztypes "baziclang/internal/types"
)

type asyncDesugarer struct {
	counter int
	structs map[string]*ast.StructDecl
	enums   map[string]*ast.EnumDecl
}

// desugarAsync lowers `async fn` declarations and `await expr` expressions
// into standard `Task[T]` values backed by `__std_thread_spawn` / `__std_thread_join`
// and a single-element result box `[]T`. Because this runs after sema and before
// monomorphization / HIR / MIR, both the Go and LLVM backends support async/await
// uniformly with zero codegen duplication.
func desugarAsync(prog *ast.Program) {
	if prog == nil {
		return
	}
	d := &asyncDesugarer{
		structs: map[string]*ast.StructDecl{},
		enums:   map[string]*ast.EnumDecl{},
	}
	for _, decl := range prog.Decls {
		switch td := decl.(type) {
		case *ast.StructDecl:
			d.structs[td.Name] = td
			if td.InternalName != "" {
				d.structs[td.InternalName] = td
			}
		case *ast.EnumDecl:
			d.enums[td.Name] = td
			if td.InternalName != "" {
				d.enums[td.InternalName] = td
			}
		}
	}

	out := make([]ast.Decl, 0, len(prog.Decls))
	for _, decl := range prog.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok {
			out = append(out, decl)
			continue
		}
		if fn.Body != nil {
			fn.Body = d.rewriteBlock(fn.Body)
		}
		if !fn.IsAsync {
			out = append(out, fn)
			continue
		}
		implFn, wrapperFn := d.lowerAsyncFunc(fn)
		out = append(out, implFn, wrapperFn)
	}
	prog.Decls = out
}

func (d *asyncDesugarer) lowerAsyncFunc(fn *ast.FuncDecl) (*ast.FuncDecl, *ast.FuncDecl) {
	span := fn.Span()
	ni := ast.NodeInfo{Range: span}

	innerRet := fn.ReturnType
	isVoid := innerRet == ast.TypeVoid || innerRet == ""
	if isVoid {
		innerRet = ast.TypeBool
	}

	implName := "__async_impl_" + fn.Name
	implInternal := ""
	if fn.InternalName != "" {
		implInternal = "__async_impl_" + fn.InternalName
	}

	implFn := &ast.FuncDecl{
		NodeInfo:        fn.NodeInfo,
		Public:          false,
		IsExtern:        false,
		IsAsync:         false,
		PackageID:       fn.PackageID,
		Name:            implName,
		InternalName:    implInternal,
		TypeParams:      append([]string(nil), fn.TypeParams...),
		TypeParamBounds: fn.TypeParamBounds,
		Params:          append([]ast.Param(nil), fn.Params...),
		ReturnType:      fn.ReturnType,
		Body:            fn.Body,
	}

	callCallee := implInternal
	if callCallee == "" {
		callCallee = implName
	}
	callArgs := make([]ast.Expr, 0, len(fn.Params))
	for _, p := range fn.Params {
		callArgs = append(callArgs, &ast.IdentExpr{
			NodeInfo: ni,
			Name:     p.Name,
		})
	}
	implCall := &ast.CallExpr{
		NodeInfo:   ni,
		Callee:     callCallee,
		Args:       callArgs,
		ReturnType: fn.ReturnType,
	}

	boxType := baztypes.Array(innerRet)
	taskType := ast.Type("Task[" + string(innerRet) + "]")

	var closureStmts []ast.Stmt
	if isVoid {
		closureStmts = []ast.Stmt{
			&ast.ExprStmt{NodeInfo: ni, Expr: implCall},
			&ast.AssignStmt{
				NodeInfo: ni,
				Target: &ast.IndexExpr{
					NodeInfo: ni,
					Target:   &ast.IdentExpr{NodeInfo: ni, Name: "__async_box"},
					Index:    &ast.IntExpr{NodeInfo: ni, Value: 0},
				},
				Value: &ast.BoolExpr{NodeInfo: ni, Value: true},
			},
		}
	} else {
		closureStmts = []ast.Stmt{
			&ast.AssignStmt{
				NodeInfo: ni,
				Target: &ast.IndexExpr{
					NodeInfo: ni,
					Target:   &ast.IdentExpr{NodeInfo: ni, Name: "__async_box"},
					Index:    &ast.IntExpr{NodeInfo: ni, Value: 0},
				},
				Value: implCall,
			},
		}
	}

	captures := make([]ast.CaptureVar, 0, 1+len(fn.Params))
	captures = append(captures, ast.CaptureVar{Name: "__async_box", Type: boxType})
	for _, p := range fn.Params {
		captures = append(captures, ast.CaptureVar{Name: p.Name, Type: p.Type})
	}

	spawnClosure := &ast.FuncLitExpr{
		NodeInfo:   ni,
		Params:     nil,
		ReturnType: ast.TypeVoid,
		Body:       &ast.BlockStmt{NodeInfo: ni, Stmts: closureStmts},
		Captures:   captures,
	}

	wrapperBody := &ast.BlockStmt{
		NodeInfo: ni,
		Stmts: []ast.Stmt{
			&ast.LetStmt{
				NodeInfo: ni,
				Name:     "__async_box",
				Type:     boxType,
				Init: &ast.ArrayLitExpr{
					NodeInfo: ni,
					ElemType: innerRet,
					Elements: []ast.Expr{d.zeroExpr(innerRet, span, 0)},
				},
			},
			&ast.LetStmt{
				NodeInfo: ni,
				Name:     "__async_tid",
				Type:     ast.TypeInt,
				Init: &ast.CallExpr{
					NodeInfo:   ni,
					Callee:     "__std_thread_spawn",
					Args:       []ast.Expr{spawnClosure},
					ReturnType: ast.TypeInt,
				},
			},
			&ast.ReturnStmt{
				NodeInfo: ni,
				Value: &ast.StructLitExpr{
					NodeInfo: ni,
					TypeName: string(taskType),
					Fields: []ast.StructLitField{
						{
							Range: span,
							Name:  "thread_id",
							Value: &ast.IdentExpr{NodeInfo: ni, Name: "__async_tid"},
						},
						{
							Range: span,
							Name:  "result",
							Value: &ast.IdentExpr{NodeInfo: ni, Name: "__async_box"},
						},
					},
				},
			},
		},
	}

	wrapperFn := &ast.FuncDecl{
		NodeInfo:        fn.NodeInfo,
		Public:          fn.Public,
		IsExtern:        false,
		IsAsync:         false,
		PackageID:       fn.PackageID,
		Name:            fn.Name,
		InternalName:    fn.InternalName,
		TypeParams:      append([]string(nil), fn.TypeParams...),
		TypeParamBounds: fn.TypeParamBounds,
		Params:          append([]ast.Param(nil), fn.Params...),
		ReturnType:      taskType,
		Body:            wrapperBody,
	}

	return implFn, wrapperFn
}

func (d *asyncDesugarer) rewriteBlock(b *ast.BlockStmt) *ast.BlockStmt {
	if b == nil {
		return nil
	}
	out := make([]ast.Stmt, 0, len(b.Stmts))
	for _, st := range b.Stmts {
		var prefix []ast.Stmt
		rewritten := d.rewriteStmt(st, &prefix)
		out = append(out, prefix...)
		if rewritten != nil {
			out = append(out, rewritten)
		}
	}
	b.Stmts = out
	return b
}

func (d *asyncDesugarer) rewriteStmt(st ast.Stmt, prefix *[]ast.Stmt) ast.Stmt {
	switch s := st.(type) {
	case *ast.BlockStmt:
		return d.rewriteBlock(s)
	case *ast.LetStmt:
		if s.Init != nil {
			s.Init = d.rewriteExpr(s.Init, prefix)
		}
		return s
	case *ast.AssignStmt:
		if s.Target != nil {
			s.Target = d.rewriteExpr(s.Target, prefix)
		}
		if s.Value != nil {
			s.Value = d.rewriteExpr(s.Value, prefix)
		}
		return s
	case *ast.IfStmt:
		s.Cond = d.rewriteExpr(s.Cond, prefix)
		s.Then = d.rewriteBlock(s.Then)
		s.Else = d.rewriteBlock(s.Else)
		return s
	case *ast.WhileStmt:
		var condPrefix []ast.Stmt
		newCond := d.rewriteExpr(s.Cond, &condPrefix)
		s.Body = d.rewriteBlock(s.Body)
		if len(condPrefix) > 0 {
			ni := ast.NodeInfo{Range: s.Span()}
			loopStmts := make([]ast.Stmt, 0, len(condPrefix)+1+len(s.Body.Stmts))
			loopStmts = append(loopStmts, condPrefix...)
			loopStmts = append(loopStmts, &ast.IfStmt{
				NodeInfo: ni,
				Cond:     &ast.UnaryExpr{NodeInfo: ni, Op: "!", Right: newCond},
				Then: &ast.BlockStmt{
					NodeInfo: ni,
					Stmts:    []ast.Stmt{&ast.BreakStmt{NodeInfo: ni}},
				},
			})
			loopStmts = append(loopStmts, s.Body.Stmts...)
			s.Cond = &ast.BoolExpr{NodeInfo: ni, Value: true}
			s.Body = &ast.BlockStmt{NodeInfo: ni, Stmts: loopStmts}
		} else {
			s.Cond = newCond
		}
		return s
	case *ast.ForInStmt:
		if s.Iterable != nil {
			s.Iterable = d.rewriteExpr(s.Iterable, prefix)
		}
		if s.RangeStart != nil {
			s.RangeStart = d.rewriteExpr(s.RangeStart, prefix)
		}
		if s.RangeEnd != nil {
			s.RangeEnd = d.rewriteExpr(s.RangeEnd, prefix)
		}
		s.Body = d.rewriteBlock(s.Body)
		return s
	case *ast.MatchStmt:
		s.Subject = d.rewriteExpr(s.Subject, prefix)
		for i := range s.Arms {
			if s.Arms[i].Guard != nil {
				s.Arms[i].Guard = d.rewriteExpr(s.Arms[i].Guard, prefix)
			}
			s.Arms[i].Body = d.rewriteBlock(s.Arms[i].Body)
		}
		return s
	case *ast.ReturnStmt:
		if s.Value != nil {
			s.Value = d.rewriteExpr(s.Value, prefix)
		}
		return s
	case *ast.ExprStmt:
		if s.Expr != nil {
			s.Expr = d.rewriteExpr(s.Expr, prefix)
		}
		return s
	default:
		return st
	}
}

func (d *asyncDesugarer) rewriteExpr(expr ast.Expr, prefix *[]ast.Stmt) ast.Expr {
	if expr == nil {
		return nil
	}
	switch e := expr.(type) {
	case *ast.AwaitExpr:
		ni := ast.NodeInfo{Range: e.Span()}
		innerExpr := d.rewriteExpr(e.Expr, prefix)
		d.counter++
		taskVar := fmt.Sprintf("__await_task_%d", d.counter)
		resType := e.ResultType
		if resType == "" || resType == ast.TypeVoid {
			resType = ast.TypeBool
		}
		taskType := ast.Type("Task[" + string(resType) + "]")
		*prefix = append(*prefix,
			&ast.LetStmt{
				NodeInfo: ni,
				Name:     taskVar,
				Type:     taskType,
				Init:     innerExpr,
			},
			&ast.ExprStmt{
				NodeInfo: ni,
				Expr: &ast.CallExpr{
					NodeInfo: ni,
					Callee:   "__std_thread_join",
					Args: []ast.Expr{
						&ast.FieldAccessExpr{
							NodeInfo: ni,
							Object:   &ast.IdentExpr{NodeInfo: ni, Name: taskVar},
							Field:    "thread_id",
						},
					},
					ReturnType: ast.TypeBool,
				},
			},
		)
		return &ast.IndexExpr{
			NodeInfo: ni,
			Target: &ast.FieldAccessExpr{
				NodeInfo: ni,
				Object:   &ast.IdentExpr{NodeInfo: ni, Name: taskVar},
				Field:    "result",
			},
			Index: &ast.IntExpr{NodeInfo: ni, Value: 0},
		}
	case *ast.UnaryExpr:
		e.Right = d.rewriteExpr(e.Right, prefix)
		return e
	case *ast.BinaryExpr:
		e.Left = d.rewriteExpr(e.Left, prefix)
		e.Right = d.rewriteExpr(e.Right, prefix)
		return e
	case *ast.CallExpr:
		if e.CalleeExpr != nil {
			e.CalleeExpr = d.rewriteExpr(e.CalleeExpr, prefix)
		}
		if e.Receiver != nil {
			e.Receiver = d.rewriteExpr(e.Receiver, prefix)
		}
		for i := range e.Args {
			e.Args[i] = d.rewriteExpr(e.Args[i], prefix)
		}
		return e
	case *ast.FieldAccessExpr:
		e.Object = d.rewriteExpr(e.Object, prefix)
		return e
	case *ast.StructLitExpr:
		for i := range e.Fields {
			e.Fields[i].Value = d.rewriteExpr(e.Fields[i].Value, prefix)
		}
		return e
	case *ast.ArrayLitExpr:
		for i := range e.Elements {
			e.Elements[i] = d.rewriteExpr(e.Elements[i], prefix)
		}
		return e
	case *ast.MapLitExpr:
		for i := range e.Entries {
			e.Entries[i].Key = d.rewriteExpr(e.Entries[i].Key, prefix)
			e.Entries[i].Value = d.rewriteExpr(e.Entries[i].Value, prefix)
		}
		return e
	case *ast.IndexExpr:
		e.Target = d.rewriteExpr(e.Target, prefix)
		e.Index = d.rewriteExpr(e.Index, prefix)
		return e
	case *ast.SliceExpr:
		e.Target = d.rewriteExpr(e.Target, prefix)
		if e.Start != nil {
			e.Start = d.rewriteExpr(e.Start, prefix)
		}
		if e.End != nil {
			e.End = d.rewriteExpr(e.End, prefix)
		}
		return e
	case *ast.TryExpr:
		e.Expr = d.rewriteExpr(e.Expr, prefix)
		return e
	case *ast.MatchExpr:
		e.Subject = d.rewriteExpr(e.Subject, prefix)
		for i := range e.Arms {
			if e.Arms[i].Guard != nil {
				e.Arms[i].Guard = d.rewriteExpr(e.Arms[i].Guard, prefix)
			}
			e.Arms[i].Value = d.rewriteExpr(e.Arms[i].Value, prefix)
		}
		return e
	case *ast.FuncLitExpr:
		e.Body = d.rewriteBlock(e.Body)
		return e
	default:
		return expr
	}
}

func (d *asyncDesugarer) zeroExpr(t ast.Type, span source.Span, depth int) ast.Expr {
	ni := ast.NodeInfo{Range: span}
	if depth > 6 {
		return &ast.NilExpr{NodeInfo: ni}
	}
	switch t {
	case ast.TypeInt:
		return &ast.IntExpr{NodeInfo: ni, Value: 0}
	case ast.TypeFloat:
		return &ast.FloatExpr{NodeInfo: ni, Value: 0}
	case ast.TypeBool, ast.TypeVoid, "":
		return &ast.BoolExpr{NodeInfo: ni, Value: false}
	case ast.TypeString:
		return &ast.StringExpr{NodeInfo: ni, Value: ""}
	}
	if elem, ok := baztypes.ArrayElem(t); ok {
		return &ast.ArrayLitExpr{NodeInfo: ni, ElemType: elem}
	}
	if k, v, ok := baztypes.MapParts(t); ok {
		return &ast.MapLitExpr{NodeInfo: ni, KeyType: k, ValueType: v}
	}
	if ed, ok := d.enums[string(t)]; ok && len(ed.Variants) > 0 {
		v0 := ed.Variants[0]
		if ed.HasPayloads() {
			pts := ed.VariantPayloads[v0]
			args := make([]ast.Expr, 0, len(pts))
			for _, pt := range pts {
				args = append(args, d.zeroExpr(pt, span, depth+1))
			}
			if len(args) > 0 {
				return &ast.CallExpr{
					NodeInfo:    ni,
					Callee:      v0,
					Args:        args,
					ReturnType:  t,
					EnumType:    string(t),
					EnumVariant: v0,
				}
			}
		}
		return &ast.IdentExpr{NodeInfo: ni, Name: v0, EnumType: string(t)}
	}
	base, args, isGen := splitGenericASTType(string(t))
	lookup := string(t)
	if isGen {
		lookup = base
	}
	if sd, ok := d.structs[lookup]; ok {
		subst := map[string]ast.Type{}
		if isGen && len(sd.TypeParams) == len(args) {
			for i, tp := range sd.TypeParams {
				subst[tp] = args[i]
			}
		}
		fields := make([]ast.StructLitField, 0, len(sd.Fields))
		for _, f := range sd.Fields {
			ft := substTypeSimple(f.Type, subst)
			fields = append(fields, ast.StructLitField{
				Range: span,
				Name:  f.Name,
				Value: d.zeroExpr(ft, span, depth+1),
			})
		}
		return &ast.StructLitExpr{
			NodeInfo: ni,
			TypeName: string(t),
			Fields:   fields,
		}
	}
	return &ast.NilExpr{NodeInfo: ni}
}

func splitGenericASTType(s string) (string, []ast.Type, bool) {
	open := strings.IndexByte(s, '[')
	if open <= 0 || !strings.HasSuffix(s, "]") {
		return "", nil, false
	}
	base := s[:open]
	inner := s[open+1 : len(s)-1]
	var parts []ast.Type
	depth := 0
	start := 0
	for i := 0; i < len(inner); i++ {
		switch inner[i] {
		case '[':
			depth++
		case ']':
			depth--
		case ',':
			if depth == 0 {
				parts = append(parts, ast.Type(strings.TrimSpace(inner[start:i])))
				start = i + 1
			}
		}
	}
	if start < len(inner) {
		parts = append(parts, ast.Type(strings.TrimSpace(inner[start:])))
	}
	return base, parts, len(parts) > 0
}

func substTypeSimple(t ast.Type, subst map[string]ast.Type) ast.Type {
	if len(subst) == 0 {
		return t
	}
	if rep, ok := subst[string(t)]; ok {
		return rep
	}
	if elem, ok := baztypes.ArrayElem(t); ok {
		return baztypes.Array(substTypeSimple(elem, subst))
	}
	if k, v, ok := baztypes.MapParts(t); ok {
		return baztypes.Map(substTypeSimple(k, subst), substTypeSimple(v, subst))
	}
	if base, args, ok := splitGenericASTType(string(t)); ok {
		out := make([]string, len(args))
		for i, a := range args {
			out[i] = string(substTypeSimple(a, subst))
		}
		return ast.Type(base + "[" + strings.Join(out, ",") + "]")
	}
	return t
}
