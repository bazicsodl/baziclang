package mir

import (
	"fmt"

	"baziclang/internal/ast"
	baztypes "baziclang/internal/types"
)

func optimizeStringAccumulation(index *typeIndex, fn *FuncDecl) {
	if fn == nil || fn.Body == nil {
		return
	}
	opt := stringAccumOptimizer{
		stringType: baztypes.MustParse(ast.TypeString),
		used:       map[string]struct{}{},
	}
	if ctx := newFuncTypeContext(index, fn); ctx != nil {
		for name := range ctx.locals {
			opt.used[name] = struct{}{}
		}
	}
	opt.rewriteBlock(fn.Body)
}

type stringAccumOptimizer struct {
	stringType baztypes.Type
	used       map[string]struct{}
	counter    int
}

type stringAccumPair struct {
	index      int
	targetName string
	rhs        Expr
}

func (o *stringAccumOptimizer) rewriteBlock(b *Block) {
	if b == nil {
		return
	}
	for _, stmt := range b.Stmts {
		WalkStmtChildBlocks(stmt, o.rewriteBlock)
	}
	rewritten := make([]Stmt, 0, len(b.Stmts))
	for _, stmt := range b.Stmts {
		whileStmt, ok := stmt.(*WhileStmt)
		if !ok {
			rewritten = append(rewritten, stmt)
			continue
		}
		if expanded, ok := o.rewriteWhile(whileStmt); ok {
			rewritten = append(rewritten, expanded...)
			continue
		}
		rewritten = append(rewritten, stmt)
	}
	b.Stmts = rewritten
}

func (o *stringAccumOptimizer) rewriteWhile(st *WhileStmt) ([]Stmt, bool) {
	targetName, pairs, ok := findStringAccumPairs(st)
	if !ok || exprUsesName(st.Cond, targetName) {
		return nil, false
	}
	pairByIndex := map[int]stringAccumPair{}
	for _, pair := range pairs {
		pairByIndex[pair.index] = pair
	}
	for i, stmt := range st.Body.Stmts {
		if _, ok := pairByIndex[i]; ok {
			continue
		}
		if i > 0 {
			if _, ok := pairByIndex[i-1]; ok {
				continue
			}
		}
		if stmtTouchesName(stmt, targetName) {
			return nil, false
		}
	}
	sbName := o.freshName("sb")
	sbIdent := &IdentExpr{NodeInfo: NodeInfo{Range: st.Span()}, Name: sbName}
	targetIdent := &IdentExpr{NodeInfo: NodeInfo{Range: st.Span()}, Name: targetName}
	init := &LetStmt{
		NodeInfo: NodeInfo{Range: st.Span()},
		Name:     sbName,
		Type:     o.stringType,
		Init:     &CallExpr{NodeInfo: NodeInfo{Range: st.Span()}, Func: "__std_sb_new"},
	}
	seed := &AssignStmt{
		NodeInfo: NodeInfo{Range: st.Span()},
		Target:   sbIdent,
		Value: &CallExpr{
			NodeInfo: NodeInfo{Range: st.Span()},
			Func:     "__std_sb_append",
			Args:     []Expr{sbIdent, targetIdent},
		},
	}
	body := make([]Stmt, 0, len(st.Body.Stmts)-len(pairs))
	for i := 0; i < len(st.Body.Stmts); i++ {
		if pair, ok := pairByIndex[i]; ok {
			body = append(body, &AssignStmt{
				NodeInfo: NodeInfo{Range: st.Body.Stmts[i].Span()},
				Target:   sbIdent,
				Value: &CallExpr{
					NodeInfo: NodeInfo{Range: st.Body.Stmts[i].Span()},
					Func:     "__std_sb_append",
					Args:     []Expr{sbIdent, pair.rhs},
				},
			})
			i++
			continue
		}
		body = append(body, st.Body.Stmts[i])
	}
	st.Body.Stmts = body
	finalize := &AssignStmt{
		NodeInfo: NodeInfo{Range: st.Span()},
		Target:   targetIdent,
		Value: &CallExpr{
			NodeInfo: NodeInfo{Range: st.Span()},
			Func:     "__std_sb_string",
			Args:     []Expr{sbIdent},
		},
	}
	return []Stmt{init, seed, st, finalize}, true
}

func (o *stringAccumOptimizer) freshName(base string) string {
	if base == "" {
		base = "tmp"
	}
	for {
		o.counter++
		name := fmt.Sprintf("%s__mir%d", base, o.counter)
		if _, ok := o.used[name]; ok {
			continue
		}
		o.used[name] = struct{}{}
		return name
	}
}

func findStringAccumPairs(st *WhileStmt) (string, []stringAccumPair, bool) {
	if st == nil || st.Body == nil || len(st.Body.Stmts) < 2 {
		return "", nil, false
	}
	pairs := make([]stringAccumPair, 0)
	targetName := ""
	for i := 0; i+1 < len(st.Body.Stmts); i++ {
		if _, ok := StmtControlInfo(st.Body.Stmts[i]); ok {
			return "", nil, false
		}
		name, rhs, ok := matchStringAccumPair(st.Body.Stmts[i], st.Body.Stmts[i+1])
		if !ok {
			continue
		}
		if targetName == "" {
			targetName = name
		} else if targetName != name {
			return "", nil, false
		}
		pairs = append(pairs, stringAccumPair{index: i, targetName: name, rhs: rhs})
		i++
	}
	if targetName == "" || len(pairs) == 0 {
		return "", nil, false
	}
	return targetName, pairs, true
}

func matchStringAccumPair(valueStmt Stmt, assignStmt Stmt) (string, Expr, bool) {
	info, ok := ValueStmtInfo(valueStmt)
	if !ok || info.Type.String() != string(ast.TypeString) {
		return "", nil, false
	}
	bin, ok := info.Expr.(*BinaryExpr)
	if !ok || bin.Op != "+" {
		return "", nil, false
	}
	left, ok := bin.Left.(*IdentExpr)
	if !ok || exprUsesName(bin.Right, left.Name) {
		return "", nil, false
	}
	assign, ok := assignStmt.(*AssignStmt)
	if !ok {
		return "", nil, false
	}
	target, ok := assign.Target.(*IdentExpr)
	if !ok || target.Name != left.Name {
		return "", nil, false
	}
	value, ok := assign.Value.(*IdentExpr)
	if !ok || value.Name != info.Name {
		return "", nil, false
	}
	return left.Name, bin.Right, true
}

func exprUsesName(expr Expr, name string) bool {
	return AnyExpr(expr, func(expr Expr) bool {
		ident, ok := expr.(*IdentExpr)
		return ok && ident.Name == name
	})
}

func stmtTouchesName(stmt Stmt, name string) bool {
	if stmt == nil || name == "" {
		return false
	}
	if binding, ok := ValueStmtBindingName(stmt); ok && binding == name {
		return true
	}
	if info, ok := LinearStmtInfo(stmt); ok && info.Target != nil && assignTargetTouchesName(info.Target, name) {
		return true
	}
	touches := false
	WalkStmtExprs(stmt, func(expr Expr) {
		if !touches && exprUsesName(expr, name) {
			touches = true
		}
	})
	return touches
}

func assignTargetTouchesName(target Expr, name string) bool {
	switch ex := target.(type) {
	case *IdentExpr:
		return ex.Name == name
	case *FieldAccessExpr:
		return exprUsesName(ex.Object, name)
	case *IndexExpr:
		return exprUsesName(ex.Target, name) || exprUsesName(ex.Index, name)
	default:
		return false
	}
}
