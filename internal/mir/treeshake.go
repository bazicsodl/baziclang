package mir

import "strings"

// TreeShake removes unreachable FuncDecls from an executable MIR program starting from
// `main`, global initializers, interface implementations, and closure/fnref references.
// If the program does not define `main`, TreeShake returns it unchanged.
func TreeShake(p *Program) *Program {
	if p == nil {
		return nil
	}
	funcsByName := make(map[string]*FuncDecl, len(p.Decls))
	hasMain := false
	ifaceMethods := map[string]bool{}
	implStructs := map[string]bool{}

	for _, d := range p.Decls {
		switch decl := d.(type) {
		case *FuncDecl:
			funcsByName[decl.Name] = decl
			if decl.Name == "main" {
				hasMain = true
			}
		case *InterfaceDecl:
			for _, m := range decl.Methods {
				ifaceMethods[m.Name] = true
			}
		case *ImplDecl:
			st := strings.TrimSpace(decl.StructType.String())
			if st != "" {
				implStructs[st] = true
			}
		}
	}
	if !hasMain {
		return p
	}

	reachable := map[string]bool{}
	queue := make([]string, 0, 32)
	mark := func(name string) {
		if name == "" || reachable[name] {
			return
		}
		if _, ok := funcsByName[name]; !ok {
			return
		}
		reachable[name] = true
		queue = append(queue, name)
	}

	// Seed 1: entry point `main`.
	mark("main")

	// Seed 2: interface implementation methods (dynamic dispatch targets).
	if len(implStructs) > 0 && len(ifaceMethods) > 0 {
		for name := range funcsByName {
			for st := range implStructs {
				prefix := st + "_"
				if strings.HasPrefix(name, prefix) {
					if ifaceMethods[strings.TrimPrefix(name, prefix)] {
						mark(name)
					}
				}
			}
		}
	}

	// Seed 3: any function referenced by global variable initializers.
	for _, d := range p.Decls {
		if g, ok := d.(*GlobalLetDecl); ok && g.Init != nil {
			visitExprRefs(g.Init, mark)
		}
	}

	// Fixed-point BFS over reachable functions.
	for len(queue) > 0 {
		curName := queue[0]
		queue = queue[1:]
		fn := funcsByName[curName]
		if fn == nil {
			continue
		}
		if fn.Body != nil {
			visitBlockRefs(fn.Body, mark)
		}
		if fn.CFG != nil {
			for _, blk := range fn.CFG.Blocks {
				if blk == nil {
					continue
				}
				for _, instr := range blk.Instrs {
					visitStmtRefs(instr, mark)
				}
				visitTermRefs(blk.Term, mark)
			}
		}
	}

	outDecls := make([]Decl, 0, len(p.Decls))
	for _, d := range p.Decls {
		if fn, ok := d.(*FuncDecl); ok {
			if !reachable[fn.Name] {
				continue
			}
		}
		outDecls = append(outDecls, d)
	}
	return &Program{
		NodeInfo: p.NodeInfo,
		Decls:    outDecls,
	}
}

func visitBlockRefs(blk *Block, mark func(string)) {
	if blk == nil {
		return
	}
	for _, st := range blk.Stmts {
		visitStmtRefs(st, mark)
	}
}

func visitTermRefs(term Terminator, mark func(string)) {
	if term == nil {
		return
	}
	switch t := term.(type) {
	case *ReturnTerminator:
		visitExprRefs(t.Value, mark)
	case *CondTerminator:
		visitExprRefs(t.Cond, mark)
	case *MatchTerminator:
		visitExprRefs(t.Subject, mark)
		for _, arm := range t.Arms {
			visitExprRefs(arm.Guard, mark)
		}
	}
}

func visitStmtRefs(st Stmt, mark func(string)) {
	if st == nil {
		return
	}
	switch s := st.(type) {
	case *LetStmt:
		visitExprRefs(s.Init, mark)
	case *ConstStmt:
		visitExprRefs(s.Value, mark)
	case *CopyStmt:
		if s.Source != nil {
			mark(s.Source.Name)
		}
	case *UnaryOpStmt:
		visitExprRefs(s.Right, mark)
	case *BinaryOpStmt:
		visitExprRefs(s.Left, mark)
		visitExprRefs(s.Right, mark)
	case *CallStmt:
		mark(s.Func)
		for _, a := range s.Args {
			visitExprRefs(a, mark)
		}
	case *FieldAccessStmt:
		visitExprRefs(s.Object, mark)
	case *StructLitStmt:
		for _, f := range s.Fields {
			visitExprRefs(f.Value, mark)
		}
	case *MatchValueStmt:
		visitExprRefs(s.Subject, mark)
		for _, arm := range s.Arms {
			visitExprRefs(arm.Guard, mark)
			visitExprRefs(arm.Value, mark)
		}
	case *AssignStmt:
		visitExprRefs(s.Target, mark)
		visitExprRefs(s.Value, mark)
	case *IfStmt:
		visitExprRefs(s.Cond, mark)
		visitBlockRefs(s.Then, mark)
		visitBlockRefs(s.Else, mark)
	case *WhileStmt:
		visitExprRefs(s.Cond, mark)
		visitBlockRefs(s.Body, mark)
	case *MatchStmt:
		visitExprRefs(s.Subject, mark)
		for _, arm := range s.Arms {
			visitExprRefs(arm.Guard, mark)
			visitBlockRefs(arm.Body, mark)
		}
	case *ReturnStmt:
		visitExprRefs(s.Value, mark)
	case *ExprStmt:
		visitExprRefs(s.Expr, mark)
	}
}

func visitExprRefs(ex Expr, mark func(string)) {
	if ex == nil {
		return
	}
	switch e := ex.(type) {
	case *IdentExpr:
		mark(e.Name)
	case *StringExpr:
		// Conservatively retain functions referenced by name (e.g. route handler tables).
		if e.Value != "" && !strings.ContainsAny(e.Value, " \t\n\r/") {
			mark(e.Value)
		}
	case *UnaryExpr:
		visitExprRefs(e.Right, mark)
	case *BinaryExpr:
		visitExprRefs(e.Left, mark)
		visitExprRefs(e.Right, mark)
	case *CallExpr:
		mark(e.Func)
		for _, a := range e.Args {
			visitExprRefs(a, mark)
		}
	case *FieldAccessExpr:
		visitExprRefs(e.Object, mark)
	case *StructLitExpr:
		for _, f := range e.Fields {
			visitExprRefs(f.Value, mark)
		}
	case *ArrayLitExpr:
		for _, el := range e.Elements {
			visitExprRefs(el, mark)
		}
	case *MapLitExpr:
		for _, ent := range e.Entries {
			visitExprRefs(ent.Key, mark)
			visitExprRefs(ent.Value, mark)
		}
	case *IndexExpr:
		visitExprRefs(e.Target, mark)
		visitExprRefs(e.Index, mark)
	case *SliceExpr:
		visitExprRefs(e.Target, mark)
		visitExprRefs(e.Start, mark)
		visitExprRefs(e.End, mark)
	case *MatchExpr:
		visitExprRefs(e.Subject, mark)
		for _, arm := range e.Arms {
			visitExprRefs(arm.Guard, mark)
			visitExprRefs(arm.Value, mark)
		}
	case *ClosureExpr:
		mark(e.FuncName)
		for _, c := range e.Captures {
			visitExprRefs(c, mark)
		}
	case *IndirectCallExpr:
		visitExprRefs(e.Callee, mark)
		for _, a := range e.Args {
			visitExprRefs(a, mark)
		}
	case *FuncRefExpr:
		mark(e.Name)
	}
}
