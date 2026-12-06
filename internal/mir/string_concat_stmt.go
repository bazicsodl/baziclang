package mir

import "baziclang/internal/ast"

func optimizeStringConcatValuePairs(fn *FuncDecl) {
	if fn == nil || fn.Body == nil {
		return
	}
	rewriteStringConcatValuePairsInBlock(fn.Body)
}

func rewriteStringConcatValuePairsInBlock(b *Block) {
	if b == nil {
		return
	}
	for _, stmt := range b.Stmts {
		WalkStmtChildBlocks(stmt, rewriteStringConcatValuePairsInBlock)
	}
	for i := 0; i+1 < len(b.Stmts); i++ {
		rewrite, ok := rewriteStringConcatValuePair(b.Stmts[i], b.Stmts[i+1])
		if !ok {
			continue
		}
		b.Stmts[i+1] = rewrite
	}
}

func rewriteStringConcatValuePair(first Stmt, second Stmt) (Stmt, bool) {
	firstInfo, ok := ValueStmtInfo(first)
	if !ok || firstInfo.Type.String() != string(ast.TypeString) {
		return nil, false
	}
	secondInfo, ok := ValueStmtInfo(second)
	if !ok || secondInfo.Type.String() != string(ast.TypeString) {
		return nil, false
	}
	firstBin, ok := firstInfo.Expr.(*BinaryExpr)
	if !ok || firstBin.Op != "+" {
		return nil, false
	}
	secondBin, ok := secondInfo.Expr.(*BinaryExpr)
	if !ok || secondBin.Op != "+" {
		return nil, false
	}
	left, ok := secondBin.Left.(*IdentExpr)
	if !ok || left.Name != firstInfo.Name {
		return nil, false
	}
	if exprUsesName(secondBin.Right, firstInfo.Name) {
		return nil, false
	}
	return &CallStmt{
		NodeInfo: NodeInfo{Range: second.Span()},
		Name:     secondInfo.Name,
		Type:     secondInfo.Type,
		Func:     "__std_strcat3",
		Args:     []Expr{firstBin.Left, firstBin.Right, secondBin.Right},
		IsConst:  secondInfo.IsConst,
	}, true
}
