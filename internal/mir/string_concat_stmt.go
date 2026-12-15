package mir

import "baziclang/internal/ast"

func optimizeStringConcatValuePairs(index *typeIndex, fn *FuncDecl) {
	if fn == nil || fn.Body == nil {
		return
	}
	rewriteStringConcatValuePairsInBlock(fn.Body)
	ctx := newFuncTypeContext(index, fn)
	fuseStrcatIntInBlock(ctx, fn.Body)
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

func fuseStrcatIntInBlock(ctx *typeContext, b *Block) {
	if b == nil {
		return
	}
	for _, stmt := range b.Stmts {
		WalkStmtChildBlocks(stmt, func(child *Block) {
			fuseStrcatIntInBlock(ctx, child)
		})
	}
	// Fuse `tmp = str(int_val)` followed by `__std_strcat3(pre, tmp, suf)` into `__std_strcat3_int(pre, int_val, suf)`
	strIntDefs := map[string]Expr{}
	for i := 0; i < len(b.Stmts); i++ {
		if cs, ok := b.Stmts[i].(*CallStmt); ok {
			if cs.Func == "str" && len(cs.Args) == 1 && ctx != nil {
				if argTy, okTy := ctx.inferExprType(cs.Args[0]); okTy && argTy.String() == string(ast.TypeInt) {
					strIntDefs[cs.Name] = cs.Args[0]
				}
				continue
			}
			if cs.Func == "__std_strcat3" && len(cs.Args) == 3 {
				if id, okId := cs.Args[1].(*IdentExpr); okId {
					if intArg, found := strIntDefs[id.Name]; found {
						b.Stmts[i] = &CallStmt{
							NodeInfo: cs.NodeInfo,
							Name:     cs.Name,
							Type:     cs.Type,
							Func:     "__std_strcat3_int",
							Args:     []Expr{cs.Args[0], intArg, cs.Args[2]},
							IsConst:  cs.IsConst,
						}
					}
				}
			}
		}
		// Invalidate cached int expr if reassigned before use
		if as, ok := b.Stmts[i].(*AssignStmt); ok {
			if tgt, okT := as.Target.(*IdentExpr); okT {
				for k, v := range strIntDefs {
					if exprUsesName(v, tgt.Name) || k == tgt.Name {
						delete(strIntDefs, k)
					}
				}
			}
		}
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
