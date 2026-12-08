package mir

type exprChildrenWalker interface {
	walkExprChildren(func(Expr) bool) bool
}

type exprChildrenRewriter interface {
	rewriteExprChildren(func(Expr) Expr)
}

func (e *UnaryExpr) walkExprChildren(visit func(Expr) bool) bool {
	return walkExpr(e.Right, visit)
}

func (e *UnaryExpr) rewriteExprChildren(rewrite func(Expr) Expr) {
	e.Right = RewriteExpr(e.Right, rewrite)
}

func (e *BinaryExpr) walkExprChildren(visit func(Expr) bool) bool {
	return walkExpr(e.Left, visit) && walkExpr(e.Right, visit)
}

func (e *BinaryExpr) rewriteExprChildren(rewrite func(Expr) Expr) {
	e.Left = RewriteExpr(e.Left, rewrite)
	e.Right = RewriteExpr(e.Right, rewrite)
}

func (e *CallExpr) walkExprChildren(visit func(Expr) bool) bool {
	for _, arg := range e.Args {
		if !walkExpr(arg, visit) {
			return false
		}
	}
	return true
}

func (e *CallExpr) rewriteExprChildren(rewrite func(Expr) Expr) {
	e.Args = mapSlice(e.Args, func(arg Expr) Expr {
		return RewriteExpr(arg, rewrite)
	})
}

func (e *FieldAccessExpr) walkExprChildren(visit func(Expr) bool) bool {
	return walkExpr(e.Object, visit)
}

func (e *FieldAccessExpr) rewriteExprChildren(rewrite func(Expr) Expr) {
	e.Object = RewriteExpr(e.Object, rewrite)
}

func (e *StructLitExpr) walkExprChildren(visit func(Expr) bool) bool {
	for _, field := range e.Fields {
		if !walkExpr(field.Value, visit) {
			return false
		}
	}
	return true
}

func (e *StructLitExpr) rewriteExprChildren(rewrite func(Expr) Expr) {
	e.Fields = mapSlice(e.Fields, func(field StructLitField) StructLitField {
		field.Value = RewriteExpr(field.Value, rewrite)
		return field
	})
}

func (e *ArrayLitExpr) walkExprChildren(visit func(Expr) bool) bool {
	for _, el := range e.Elements {
		if !walkExpr(el, visit) {
			return false
		}
	}
	return true
}

func (e *ArrayLitExpr) rewriteExprChildren(rewrite func(Expr) Expr) {
	e.Elements = mapSlice(e.Elements, func(el Expr) Expr {
		return RewriteExpr(el, rewrite)
	})
}

func (e *MapLitExpr) walkExprChildren(visit func(Expr) bool) bool {
	for _, entry := range e.Entries {
		if !walkExpr(entry.Key, visit) {
			return false
		}
		if !walkExpr(entry.Value, visit) {
			return false
		}
	}
	return true
}

func (e *MapLitExpr) rewriteExprChildren(rewrite func(Expr) Expr) {
	e.Entries = mapSlice(e.Entries, func(entry MapLitEntry) MapLitEntry {
		entry.Key = RewriteExpr(entry.Key, rewrite)
		entry.Value = RewriteExpr(entry.Value, rewrite)
		return entry
	})
}

func (e *IndexExpr) walkExprChildren(visit func(Expr) bool) bool {
	return walkExpr(e.Target, visit) && walkExpr(e.Index, visit)
}

func (e *IndexExpr) rewriteExprChildren(rewrite func(Expr) Expr) {
	e.Target = RewriteExpr(e.Target, rewrite)
	e.Index = RewriteExpr(e.Index, rewrite)
}

func (e *SliceExpr) walkExprChildren(visit func(Expr) bool) bool {
	if !walkExpr(e.Target, visit) {
		return false
	}
	if !walkExpr(e.Start, visit) {
		return false
	}
	return walkExpr(e.End, visit)
}

func (e *SliceExpr) rewriteExprChildren(rewrite func(Expr) Expr) {
	e.Target = RewriteExpr(e.Target, rewrite)
	e.Start = RewriteExpr(e.Start, rewrite)
	e.End = RewriteExpr(e.End, rewrite)
}

func (e *MatchExpr) walkExprChildren(visit func(Expr) bool) bool {
	if !walkExpr(e.Subject, visit) {
		return false
	}
	for _, arm := range e.Arms {
		if !walkExpr(arm.Guard, visit) {
			return false
		}
		if !walkExpr(arm.Value, visit) {
			return false
		}
	}
	return true
}

func (e *MatchExpr) rewriteExprChildren(rewrite func(Expr) Expr) {
	e.Subject = RewriteExpr(e.Subject, rewrite)
	e.Arms = mapSlice(e.Arms, func(arm MatchExprArm) MatchExprArm {
		arm.Guard = RewriteExpr(arm.Guard, rewrite)
		arm.Value = RewriteExpr(arm.Value, rewrite)
		return arm
	})
}

func (e *ClosureExpr) walkExprChildren(visit func(Expr) bool) bool {
	for _, capExpr := range e.Captures {
		if !walkExpr(capExpr, visit) {
			return false
		}
	}
	return true
}

func (e *ClosureExpr) rewriteExprChildren(rewrite func(Expr) Expr) {
	e.Captures = mapSlice(e.Captures, func(capExpr Expr) Expr {
		return RewriteExpr(capExpr, rewrite)
	})
}

func (e *IndirectCallExpr) walkExprChildren(visit func(Expr) bool) bool {
	if !walkExpr(e.Callee, visit) {
		return false
	}
	for _, arg := range e.Args {
		if !walkExpr(arg, visit) {
			return false
		}
	}
	return true
}

func (e *IndirectCallExpr) rewriteExprChildren(rewrite func(Expr) Expr) {
	e.Callee = RewriteExpr(e.Callee, rewrite)
	e.Args = mapSlice(e.Args, func(arg Expr) Expr {
		return RewriteExpr(arg, rewrite)
	})
}

func WalkExpr(e Expr, visit func(Expr)) {
	if visit == nil {
		return
	}
	walkExpr(e, func(expr Expr) bool {
		visit(expr)
		return true
	})
}

func AnyExpr(e Expr, pred func(Expr) bool) bool {
	if pred == nil {
		return false
	}
	found := false
	walkExpr(e, func(expr Expr) bool {
		if pred(expr) {
			found = true
			return false
		}
		return true
	})
	return found
}

func RewriteExpr(e Expr, rewrite func(Expr) Expr) Expr {
	if e == nil || rewrite == nil {
		return e
	}
	if ex, ok := e.(exprChildrenRewriter); ok {
		ex.rewriteExprChildren(rewrite)
	}
	return rewrite(e)
}

func walkExpr(e Expr, visit func(Expr) bool) bool {
	if e == nil {
		return true
	}
	if !visit(e) {
		return false
	}
	if ex, ok := e.(exprChildrenWalker); ok {
		return ex.walkExprChildren(visit)
	}
	return true
}
