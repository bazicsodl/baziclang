package codegenllvm

import (
	"fmt"
	"strings"

	"baziclang/internal/ast"
	baztypes "baziclang/internal/types"
)

type monoCtx struct {
	prog           *ast.Program
	genericFuncs   map[string]*ast.FuncDecl
	genericStructs map[string]*ast.StructDecl
	structs        map[string]*ast.StructDecl
	funcs          map[string]*ast.FuncDecl
	enums          map[string]map[string]bool
	enumPayloads   map[string]map[string][]ast.Type
	outDecls       []ast.Decl
	emittedFuncs   map[string]bool
	emittedStructs map[string]bool
}

func monomorphizeProgram(p *ast.Program) *ast.Program {
	m := &monoCtx{
		prog:           p,
		genericFuncs:   map[string]*ast.FuncDecl{},
		genericStructs: map[string]*ast.StructDecl{},
		structs:        map[string]*ast.StructDecl{},
		funcs:          map[string]*ast.FuncDecl{},
		enums:          map[string]map[string]bool{},
		enumPayloads:   map[string]map[string][]ast.Type{},
		outDecls:       []ast.Decl{},
		emittedFuncs:   map[string]bool{},
		emittedStructs: map[string]bool{},
	}
	m.indexDecls()
	m.emitNonGenericDecls()
	m.processFunctions()
	return &ast.Program{
		NodeInfo: p.NodeInfo,
		Package:  p.Package,
		Imports:  append([]ast.ImportRef{}, p.Imports...),
		Decls:    m.outDecls,
	}
}

func (m *monoCtx) indexDecls() {
	for _, d := range m.prog.Decls {
		switch decl := d.(type) {
		case *ast.StructDecl:
			if len(decl.TypeParams) > 0 {
				m.genericStructs[decl.Name] = decl
				if decl.InternalName != "" {
					m.genericStructs[decl.InternalName] = decl
				}
			} else {
				m.structs[decl.Name] = decl
				if decl.InternalName != "" {
					m.structs[decl.InternalName] = decl
				}
			}
		case *ast.FuncDecl:
			if len(decl.TypeParams) > 0 {
				m.genericFuncs[decl.Name] = decl
				if decl.InternalName != "" {
					m.genericFuncs[decl.InternalName] = decl
				}
			} else {
				m.funcs[decl.Name] = decl
				if decl.InternalName != "" {
					m.funcs[decl.InternalName] = decl
				}
			}
		case *ast.EnumDecl:
			vars := map[string]bool{}
			for _, v := range decl.Variants {
				vars[v] = true
			}
			m.enums[decl.Name] = vars
			if decl.HasPayloads() {
				m.enumPayloads[decl.Name] = decl.VariantPayloads
			}
			if decl.InternalName != "" {
				m.enums[decl.InternalName] = vars
				if decl.HasPayloads() {
					m.enumPayloads[decl.InternalName] = decl.VariantPayloads
				}
			}
		}
	}
}

func (m *monoCtx) emitNonGenericDecls() {
	for _, d := range m.prog.Decls {
		switch decl := d.(type) {
		case *ast.EnumDecl:
			if decl.HasPayloads() {
				normPayloads := make(map[string][]ast.Type, len(decl.VariantPayloads))
				for v, pts := range decl.VariantPayloads {
					npts := make([]ast.Type, 0, len(pts))
					for _, pt := range pts {
						npts = append(npts, m.normalizeType(pt))
					}
					normPayloads[v] = npts
				}
				m.outDecls = append(m.outDecls, &ast.EnumDecl{
					NodeInfo:        decl.NodeInfo,
					Public:          decl.Public,
					PackageID:       decl.PackageID,
					Name:            decl.Name,
					InternalName:    decl.InternalName,
					Variants:        append([]string{}, decl.Variants...),
					VariantPayloads: normPayloads,
				})
			} else {
				m.outDecls = append(m.outDecls, d)
			}
		case *ast.InterfaceDecl, *ast.ImplDecl:
			m.outDecls = append(m.outDecls, d)
		case *ast.StructDecl:
			if len(decl.TypeParams) == 0 {
				m.outDecls = append(m.outDecls, d)
				m.emittedStructs[decl.Name] = true
				if decl.InternalName != "" {
					m.emittedStructs[decl.InternalName] = true
				}
			}
		case *ast.GlobalLetDecl:
			newDecl, _ := m.rewriteGlobal(decl, nil)
			m.outDecls = append(m.outDecls, newDecl)
		case *ast.FuncDecl:
			if len(decl.TypeParams) == 0 {
				newFn := m.rewriteFunc(decl, nil)
				m.outDecls = append(m.outDecls, newFn)
				m.markFuncEmitted(newFn)
			}
		}
	}
}

func (m *monoCtx) processFunctions() {
	// Iterate until no new specialized funcs are added.
	changed := true
	for changed {
		changed = false
		for name, fn := range m.funcs {
			if m.emittedFuncs[name] {
				continue
			}
			if fn != nil && fn.InternalName != "" && m.emittedFuncs[fn.InternalName] {
				m.markFuncEmitted(fn)
				continue
			}
			newFn := m.rewriteFunc(fn, nil)
			m.outDecls = append(m.outDecls, newFn)
			m.markFuncEmitted(newFn)
			changed = true
		}
		for name, fn := range m.genericFuncs {
			_ = name
			_ = fn
		}
	}
}

func (m *monoCtx) rewriteGlobal(g *ast.GlobalLetDecl, mapping map[string]ast.Type) (*ast.GlobalLetDecl, ast.Type) {
	expr, typ := m.rewriteExpr(g.Init, mapping, map[string]ast.Type{})
	rawType := g.Type
	if rawType == ast.TypeInvalid {
		rawType = typ
	} else {
		rawType = substituteType(rawType, mapping)
	}
	normType := m.normalizeType(rawType)
	return &ast.GlobalLetDecl{
		NodeInfo:     g.NodeInfo,
		Public:       g.Public,
		PackageID:    g.PackageID,
		Name:         g.Name,
		InternalName: g.InternalName,
		Type:         normType,
		Init:         expr,
		IsConst:      g.IsConst,
	}, normType
}

func (m *monoCtx) rewriteFunc(fn *ast.FuncDecl, mapping map[string]ast.Type) *ast.FuncDecl {
	env := map[string]ast.Type{}
	params := make([]ast.Param, 0, len(fn.Params))
	for _, p := range fn.Params {
		raw := substituteType(p.Type, mapping)
		norm := m.normalizeType(raw)
		env[p.Name] = raw
		params = append(params, ast.Param{Name: p.Name, Type: norm})
	}
	rawRet := substituteType(fn.ReturnType, mapping)
	normRet := m.normalizeType(rawRet)
	body := m.rewriteBlock(fn.Body, mapping, env)
	return &ast.FuncDecl{
		NodeInfo:     fn.NodeInfo,
		Public:       fn.Public,
		IsExtern:     fn.IsExtern,
		ExternABI:    fn.ExternABI,
		PackageID:    fn.PackageID,
		Name:         fn.Name,
		InternalName: fn.InternalName,
		TypeParams:   nil,
		Params:       params,
		ReturnType:   normRet,
		Body:         body,
	}
}

func (m *monoCtx) rewriteBlock(b *ast.BlockStmt, mapping map[string]ast.Type, env map[string]ast.Type) *ast.BlockStmt {
	if b == nil {
		return nil
	}
	local := cloneEnv(env)
	out := &ast.BlockStmt{Stmts: []ast.Stmt{}}
	for _, st := range b.Stmts {
		nst := m.rewriteStmt(st, mapping, local)
		if nst != nil {
			out.Stmts = append(out.Stmts, nst)
		}
	}
	return out
}

func (m *monoCtx) rewriteStmt(s ast.Stmt, mapping map[string]ast.Type, env map[string]ast.Type) ast.Stmt {
	switch st := s.(type) {
	case *ast.LetStmt:
		expr, typ := m.rewriteExpr(st.Init, mapping, env)
		raw := st.Type
		if raw == ast.TypeInvalid {
			raw = typ
		} else {
			raw = substituteType(raw, mapping)
		}
		norm := m.normalizeType(raw)
		env[st.Name] = raw
		return &ast.LetStmt{Name: st.Name, Type: norm, Init: expr, IsConst: st.IsConst}
	case *ast.AssignStmt:
		target, _ := m.rewriteExpr(st.Target, mapping, env)
		expr, _ := m.rewriteExpr(st.Value, mapping, env)
		return &ast.AssignStmt{NodeInfo: st.NodeInfo, Target: target, Op: st.Op, Value: expr}
	case *ast.ExprStmt:
		expr, _ := m.rewriteExpr(st.Expr, mapping, env)
		return &ast.ExprStmt{Expr: expr}
	case *ast.ReturnStmt:
		if st.Value == nil {
			return &ast.ReturnStmt{Value: nil}
		}
		expr, _ := m.rewriteExpr(st.Value, mapping, env)
		return &ast.ReturnStmt{Value: expr}
	case *ast.IfStmt:
		cond, _ := m.rewriteExpr(st.Cond, mapping, env)
		thenBlk := m.rewriteBlock(st.Then, mapping, env)
		var elseBlk *ast.BlockStmt
		if st.Else != nil {
			elseBlk = m.rewriteBlock(st.Else, mapping, env)
		}
		return &ast.IfStmt{Cond: cond, Then: thenBlk, Else: elseBlk}
	case *ast.WhileStmt:
		cond, _ := m.rewriteExpr(st.Cond, mapping, env)
		body := m.rewriteBlock(st.Body, mapping, env)
		return &ast.WhileStmt{NodeInfo: st.NodeInfo, Cond: cond, Body: body}
	case *ast.ForInStmt:
		var iterable, rangeStart, rangeEnd ast.Expr
		rawItem := substituteType(st.ItemType, mapping)
		if st.RangeStart != nil {
			rangeStart, _ = m.rewriteExpr(st.RangeStart, mapping, env)
			rangeEnd, _ = m.rewriteExpr(st.RangeEnd, mapping, env)
			rawItem = ast.TypeInt
		} else {
			var iterType ast.Type
			iterable, iterType = m.rewriteExpr(st.Iterable, mapping, env)
			if elem, ok := baztypes.ArrayElem(iterType); ok {
				rawItem = elem
			}
		}
		normItem := m.normalizeType(rawItem)
		bodyEnv := cloneEnv(env)
		bodyEnv[st.ItemName] = rawItem
		body := m.rewriteBlock(st.Body, mapping, bodyEnv)
		return &ast.ForInStmt{
			NodeInfo:   st.NodeInfo,
			ItemName:   st.ItemName,
			ItemType:   normItem,
			Iterable:   iterable,
			RangeStart: rangeStart,
			RangeEnd:   rangeEnd,
			Body:       body,
		}
	case *ast.BreakStmt:
		return &ast.BreakStmt{NodeInfo: st.NodeInfo}
	case *ast.ContinueStmt:
		return &ast.ContinueStmt{NodeInfo: st.NodeInfo}
	case *ast.MatchStmt:
		subj, _ := m.rewriteExpr(st.Subject, mapping, env)
		arms := make([]ast.MatchArm, 0, len(st.Arms))
		payloads := m.enumPayloads[st.SubjectEnum]
		for _, arm := range st.Arms {
			armEnv := cloneEnv(env)
			if pts := payloads[arm.Variant]; len(pts) > 0 {
				for j, bName := range arm.Bindings {
					if bName != "_" && j < len(pts) {
						armEnv[bName] = pts[j]
					}
				}
			}
			var guard ast.Expr
			if arm.Guard != nil {
				guard, _ = m.rewriteExpr(arm.Guard, mapping, armEnv)
			}
			body := m.rewriteBlock(arm.Body, mapping, armEnv)
			arms = append(arms, ast.MatchArm{Range: arm.Range, Variant: arm.Variant, Bindings: append([]string{}, arm.Bindings...), WildcardVariants: append([]string{}, arm.WildcardVariants...), Guard: guard, Body: body})
		}
		return &ast.MatchStmt{Subject: subj, SubjectEnum: st.SubjectEnum, Arms: arms}
	default:
		return nil
	}
}

func (m *monoCtx) rewriteExpr(e ast.Expr, mapping map[string]ast.Type, env map[string]ast.Type) (ast.Expr, ast.Type) {
	switch ex := e.(type) {
	case *ast.IntExpr:
		return ex, ast.TypeInt
	case *ast.FloatExpr:
		return ex, ast.TypeFloat
	case *ast.BoolExpr:
		return ex, ast.TypeBool
	case *ast.StringExpr:
		return ex, ast.TypeString
	case *ast.IdentExpr:
		if ex.IsFuncRef {
			rawFn := substituteType(ex.FuncType, mapping)
			normFn := m.normalizeType(rawFn)
			return &ast.IdentExpr{
				NodeInfo:  ex.NodeInfo,
				Name:      ex.Name,
				Resolved:  ex.Resolved,
				IsFuncRef: true,
				FuncType:  normFn,
			}, rawFn
		}
		if ex.EnumType != "" {
			return ex, ast.Type(ex.EnumType)
		}
		if t, ok := env[ex.Name]; ok {
			return ex, t
		}
		for enumName, vars := range m.enums {
			if vars[ex.Name] {
				return ex, ast.Type(enumName)
			}
		}
		return ex, ast.TypeInvalid
	case *ast.UnaryExpr:
		right, rt := m.rewriteExpr(ex.Right, mapping, env)
		return &ast.UnaryExpr{Op: ex.Op, Right: right}, rt
	case *ast.BinaryExpr:
		left, lt := m.rewriteExpr(ex.Left, mapping, env)
		right, rt := m.rewriteExpr(ex.Right, mapping, env)
		_ = rt
		return &ast.BinaryExpr{Left: left, Op: ex.Op, Right: right}, lt
	case *ast.StructLitExpr:
		rawType := substituteType(ast.Type(ex.TypeName), mapping)
		normType := m.normalizeType(rawType)
		fields := make([]ast.StructLitField, 0, len(ex.Fields))
		for _, f := range ex.Fields {
			val, _ := m.rewriteExpr(f.Value, mapping, env)
			fields = append(fields, ast.StructLitField{Name: f.Name, Value: val})
		}
		return &ast.StructLitExpr{TypeName: string(normType), Fields: fields}, rawType
	case *ast.FieldAccessExpr:
		obj, objType := m.rewriteExpr(ex.Object, mapping, env)
		fieldType := m.structFieldType(objType, ex.Field)
		return &ast.FieldAccessExpr{NodeInfo: ex.NodeInfo, Object: obj, Field: ex.Field, ResolvedGlobal: ex.ResolvedGlobal}, fieldType
	case *ast.ArrayLitExpr:
		elems := make([]ast.Expr, 0, len(ex.Elements))
		elemRaw := substituteType(ex.ElemType, mapping)
		for _, el := range ex.Elements {
			rel, rt := m.rewriteExpr(el, mapping, env)
			elems = append(elems, rel)
			if elemRaw == ast.TypeInvalid || elemRaw == "" {
				elemRaw = rt
			}
		}
		elemNorm := m.normalizeType(elemRaw)
		return &ast.ArrayLitExpr{NodeInfo: ex.NodeInfo, ElemType: elemNorm, Elements: elems}, baztypes.Array(elemRaw)
	case *ast.MapLitExpr:
		kRaw := substituteType(ex.KeyType, mapping)
		vRaw := substituteType(ex.ValueType, mapping)
		kNorm := m.normalizeType(kRaw)
		vNorm := m.normalizeType(vRaw)
		entries := make([]ast.MapLitEntry, 0, len(ex.Entries))
		for _, entry := range ex.Entries {
			rk, _ := m.rewriteExpr(entry.Key, mapping, env)
			rv, _ := m.rewriteExpr(entry.Value, mapping, env)
			entries = append(entries, ast.MapLitEntry{Range: entry.Range, Key: rk, Value: rv})
		}
		return &ast.MapLitExpr{
			NodeInfo:  ex.NodeInfo,
			KeyType:   kNorm,
			ValueType: vNorm,
			Entries:   entries,
		}, baztypes.Map(kRaw, vRaw)
	case *ast.IndexExpr:
		target, targetType := m.rewriteExpr(ex.Target, mapping, env)
		idx, _ := m.rewriteExpr(ex.Index, mapping, env)
		if elemType, ok := baztypes.ArrayElem(targetType); ok {
			return &ast.IndexExpr{NodeInfo: ex.NodeInfo, Target: target, Index: idx}, elemType
		}
		if _, valType, ok := baztypes.MapParts(targetType); ok {
			return &ast.IndexExpr{NodeInfo: ex.NodeInfo, Target: target, Index: idx}, valType
		}
		return &ast.IndexExpr{NodeInfo: ex.NodeInfo, Target: target, Index: idx}, ast.TypeInvalid
	case *ast.SliceExpr:
		target, targetType := m.rewriteExpr(ex.Target, mapping, env)
		var startExpr, endExpr ast.Expr
		if ex.Start != nil {
			startExpr, _ = m.rewriteExpr(ex.Start, mapping, env)
		}
		if ex.End != nil {
			endExpr, _ = m.rewriteExpr(ex.End, mapping, env)
		}
		return &ast.SliceExpr{NodeInfo: ex.NodeInfo, Target: target, Start: startExpr, End: endExpr}, targetType
	case *ast.CallExpr:
		args := make([]ast.Expr, 0, len(ex.Args))
		argTypes := make([]ast.Type, 0, len(ex.Args))
		for _, a := range ex.Args {
			ra, rt := m.rewriteExpr(a, mapping, env)
			args = append(args, ra)
			argTypes = append(argTypes, rt)
		}
		if ex.CalleeExpr != nil {
			callee, calleeType := m.rewriteExpr(ex.CalleeExpr, mapping, env)
			rawRet := substituteType(ex.ReturnType, mapping)
			if _, ret, ok := baztypes.FuncParts(calleeType); ok {
				rawRet = ret
			}
			normRet := m.normalizeType(rawRet)
			return &ast.CallExpr{NodeInfo: ex.NodeInfo, CalleeExpr: callee, Args: args, ReturnType: normRet}, rawRet
		}
		if ex.EnumType != "" {
			return &ast.CallExpr{NodeInfo: ex.NodeInfo, Callee: ex.Callee, Args: args, EnumType: ex.EnumType, EnumVariant: ex.EnumVariant}, ast.Type(ex.EnumType)
		}
		name := ex.Callee
		if name == "len" && len(argTypes) == 1 {
			return &ast.CallExpr{Callee: name, Args: args}, ast.TypeInt
		}
		if name == "push" && len(argTypes) == 2 {
			return &ast.CallExpr{Callee: name, Args: args}, argTypes[0]
		}
		if name == "array_fill" && len(argTypes) == 2 {
			return &ast.CallExpr{Callee: name, Args: args}, baztypes.Array(argTypes[1])
		}
		if name == "has" && len(argTypes) == 2 {
			return &ast.CallExpr{Callee: name, Args: args}, ast.TypeBool
		}
		if name == "delete" && len(argTypes) == 2 {
			return &ast.CallExpr{Callee: name, Args: args}, ast.TypeVoid
		}
		if name == "keys" && len(argTypes) == 1 {
			if kType, _, ok := baztypes.MapParts(argTypes[0]); ok {
				return &ast.CallExpr{Callee: name, Args: args}, baztypes.Array(kType)
			}
		}
		if gfn, ok := m.genericFuncs[name]; ok {
			mapping := m.inferTypeArgs(gfn, argTypes)
			specName := m.specializeFunc(gfn, mapping)
			retRaw := substituteType(gfn.ReturnType, mapping)
			return &ast.CallExpr{Callee: specName, Args: args}, retRaw
		}
		if sig, ok := m.funcs[name]; ok {
			return &ast.CallExpr{Callee: name, Args: args}, sig.ReturnType
		}
		return &ast.CallExpr{Callee: name, Args: args}, ast.TypeInvalid
	case *ast.FuncLitExpr:
		bodyEnv := cloneEnv(env)
		params := make([]ast.Param, 0, len(ex.Params))
		rawParamTypes := make([]ast.Type, 0, len(ex.Params))
		for _, p := range ex.Params {
			raw := substituteType(p.Type, mapping)
			norm := m.normalizeType(raw)
			bodyEnv[p.Name] = raw
			rawParamTypes = append(rawParamTypes, raw)
			params = append(params, ast.Param{Range: p.Range, Name: p.Name, Type: norm})
		}
		captures := make([]ast.CaptureVar, 0, len(ex.Captures))
		for _, capVar := range ex.Captures {
			raw := substituteType(capVar.Type, mapping)
			norm := m.normalizeType(raw)
			bodyEnv[capVar.Name] = raw
			captures = append(captures, ast.CaptureVar{Name: capVar.Name, Type: norm})
		}
		rawRet := substituteType(ex.ReturnType, mapping)
		normRet := m.normalizeType(rawRet)
		body := m.rewriteBlock(ex.Body, mapping, bodyEnv)
		return &ast.FuncLitExpr{
			NodeInfo:   ex.NodeInfo,
			Params:     params,
			ReturnType: normRet,
			Body:       body,
			Captures:   captures,
		}, baztypes.Func(rawParamTypes, rawRet)
	case *ast.TryExpr:
		inner, _ := m.rewriteExpr(ex.Expr, mapping, env)
		rawRes := substituteType(ex.ResultType, mapping)
		rawOk := substituteType(ex.OkType, mapping)
		rawErr := substituteType(ex.ErrType, mapping)
		rawRet := substituteType(ex.ReturnType, mapping)
		rawRetOk := substituteType(ex.ReturnOkType, mapping)
		return &ast.TryExpr{
			NodeInfo:     ex.NodeInfo,
			Expr:         inner,
			ResultType:   m.normalizeType(rawRes),
			OkType:       m.normalizeType(rawOk),
			ErrType:      m.normalizeType(rawErr),
			ReturnType:   m.normalizeType(rawRet),
			ReturnOkType: m.normalizeType(rawRetOk),
		}, rawOk
	case *ast.MatchExpr:
		subj, _ := m.rewriteExpr(ex.Subject, mapping, env)
		arms := make([]ast.MatchExprArm, 0, len(ex.Arms))
		payloads := m.enumPayloads[ex.SubjectEnum]
		for _, arm := range ex.Arms {
			armEnv := cloneEnv(env)
			if pts := payloads[arm.Variant]; len(pts) > 0 {
				for j, bName := range arm.Bindings {
					if bName != "_" && j < len(pts) {
						armEnv[bName] = pts[j]
					}
				}
			}
			var guard ast.Expr
			if arm.Guard != nil {
				guard, _ = m.rewriteExpr(arm.Guard, mapping, armEnv)
			}
			val, _ := m.rewriteExpr(arm.Value, mapping, armEnv)
			arms = append(arms, ast.MatchExprArm{Range: arm.Range, Variant: arm.Variant, Bindings: append([]string{}, arm.Bindings...), WildcardVariants: append([]string{}, arm.WildcardVariants...), Guard: guard, Value: val})
		}
		raw := substituteType(ex.ResolvedType, mapping)
		norm := m.normalizeType(raw)
		return &ast.MatchExpr{Subject: subj, SubjectEnum: ex.SubjectEnum, Arms: arms, ResolvedType: norm}, raw
	default:
		return ex, ast.TypeInvalid
	}
}

func (m *monoCtx) structFieldType(rawStruct ast.Type, field string) ast.Type {
	if rawStruct == ast.TypeInvalid {
		return ast.TypeInvalid
	}
	base, args, ok := baztypes.SplitGenericTypeStrings(string(rawStruct))
	if ok {
		generic := m.genericStructs[base]
		if generic == nil {
			return ast.TypeInvalid
		}
		bind := map[string]ast.Type{}
		for i, tp := range generic.TypeParams {
			bind[tp] = ast.Type(args[i])
		}
		for _, f := range generic.Fields {
			if f.Name == field {
				return substituteType(f.Type, bind)
			}
		}
		return ast.TypeInvalid
	}
	if s, ok := m.structs[string(rawStruct)]; ok {
		for _, f := range s.Fields {
			if f.Name == field {
				return f.Type
			}
		}
	}
	return ast.TypeInvalid
}

func (m *monoCtx) inferTypeArgs(fn *ast.FuncDecl, argTypes []ast.Type) map[string]ast.Type {
	bind := map[string]ast.Type{}
	for i, p := range fn.Params {
		if i >= len(argTypes) {
			break
		}
		unifyType(p.Type, argTypes[i], bind)
	}
	return bind
}

func (m *monoCtx) specializeFunc(fn *ast.FuncDecl, mapping map[string]ast.Type) string {
	keyParts := []string{fn.Name}
	for _, tp := range fn.TypeParams {
		keyParts = append(keyParts, encodeTypeForName(mapping[tp]))
	}
	specName := strings.Join(keyParts, "__")
	if m.emittedFuncs[specName] {
		return specName
	}
	clone := m.rewriteFuncWithName(fn, mapping, specName)
	m.outDecls = append(m.outDecls, clone)
	m.markFuncEmitted(clone)
	m.emittedFuncs[specName] = true
	m.funcs[specName] = clone
	return specName
}

func (m *monoCtx) rewriteFuncWithName(fn *ast.FuncDecl, mapping map[string]ast.Type, name string) *ast.FuncDecl {
	env := map[string]ast.Type{}
	params := make([]ast.Param, 0, len(fn.Params))
	for _, p := range fn.Params {
		raw := substituteType(p.Type, mapping)
		norm := m.normalizeType(raw)
		env[p.Name] = raw
		params = append(params, ast.Param{Name: p.Name, Type: norm})
	}
	rawRet := substituteType(fn.ReturnType, mapping)
	normRet := m.normalizeType(rawRet)
	body := m.rewriteBlock(fn.Body, mapping, env)
	return &ast.FuncDecl{
		NodeInfo:     fn.NodeInfo,
		Public:       fn.Public,
		PackageID:    fn.PackageID,
		Name:         name,
		InternalName: name,
		TypeParams:   nil,
		Params:       params,
		ReturnType:   normRet,
		Body:         body,
	}
}

func (m *monoCtx) normalizeType(t ast.Type) ast.Type {
	if t == ast.TypeInvalid || t == ast.TypeVoid || t == ast.TypeInt || t == ast.TypeFloat || t == ast.TypeBool || t == ast.TypeString || t == ast.TypeAny {
		return t
	}
	if _, ok := m.enums[string(t)]; ok {
		return t
	}
	base, args, ok := baztypes.SplitGenericTypeStrings(string(t))
	if ok {
		for i := range args {
			args[i] = string(m.normalizeType(ast.Type(args[i])))
		}
		if base == "Array" && len(args) == 1 {
			return baztypes.Array(ast.Type(args[0]))
		}
		if base == "Map" && len(args) == 2 {
			return baztypes.Map(ast.Type(args[0]), ast.Type(args[1]))
		}
		if base == "Fn" && len(args) >= 1 {
			params := make([]ast.Type, 0, len(args)-1)
			for _, a := range args[1:] {
				params = append(params, ast.Type(a))
			}
			return baztypes.Func(params, ast.Type(args[0]))
		}
		return ast.Type(m.ensureStruct(base, args))
	}
	return t
}

func (m *monoCtx) ensureStruct(base string, args []string) string {
	key := fmt.Sprintf("%s[%s]", base, strings.Join(args, ","))
	name := fmt.Sprintf("%s__%s", base, strings.Join(encodedArgs(args), "__"))
	if m.emittedStructs[name] {
		return name
	}
	gen := m.genericStructs[base]
	if gen == nil {
		return base
	}
	bind := map[string]ast.Type{}
	for i, tp := range gen.TypeParams {
		bind[tp] = ast.Type(args[i])
	}
	fields := make([]ast.StructField, 0, len(gen.Fields))
	for _, f := range gen.Fields {
		raw := substituteType(f.Type, bind)
		norm := m.normalizeType(raw)
		fields = append(fields, ast.StructField{Name: f.Name, Type: norm})
	}
	_ = key
	decl := &ast.StructDecl{Name: name, TypeParams: nil, Fields: fields}
	m.outDecls = append(m.outDecls, decl)
	m.emittedStructs[name] = true
	m.structs[name] = decl
	if decl.InternalName != "" {
		m.structs[decl.InternalName] = decl
		m.emittedStructs[decl.InternalName] = true
	}
	return name
}

func encodedArgs(args []string) []string {
	out := make([]string, 0, len(args))
	for _, a := range args {
		out = append(out, encodeTypeForName(ast.Type(a)))
	}
	return out
}

func encodeTypeForName(t ast.Type) string {
	if t == "" {
		return "unknown"
	}
	base, args, ok := baztypes.SplitGenericTypeStrings(string(t))
	if ok {
		parts := []string{base}
		for _, a := range args {
			parts = append(parts, encodeTypeForName(ast.Type(a)))
		}
		return strings.Join(parts, "__")
	}
	return sanitizeName(string(t))
}

func sanitizeName(s string) string {
	var b strings.Builder
	lastUnderscore := false
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastUnderscore = false
			continue
		}
		if !lastUnderscore {
			b.WriteRune('_')
			lastUnderscore = true
		}
	}
	out := strings.Trim(b.String(), "_")
	if out == "" {
		return "type"
	}
	return out
}

func substituteType(t ast.Type, mapping map[string]ast.Type) ast.Type {
	if mapping == nil {
		return t
	}
	if v, ok := mapping[string(t)]; ok {
		return v
	}
	base, args, ok := baztypes.SplitGenericTypeStrings(string(t))
	if !ok {
		return t
	}
	outArgs := make([]string, 0, len(args))
	for _, a := range args {
		outArgs = append(outArgs, string(substituteType(ast.Type(a), mapping)))
	}
	return ast.Type(fmt.Sprintf("%s[%s]", base, strings.Join(outArgs, ",")))
}

func splitTopLevel(s string) []string {
	args, ok := baztypes.Args(ast.Type("X[" + s + "]"))
	if !ok {
		return nil
	}
	out := make([]string, 0, len(args))
	for _, arg := range args {
		out = append(out, string(arg))
	}
	return out
}

func unifyType(expected ast.Type, actual ast.Type, mapping map[string]ast.Type) {
	if mapping == nil {
		return
	}
	if _, ok := mapping[string(expected)]; ok {
		return
	}
	base, args, ok := baztypes.SplitGenericTypeStrings(string(expected))
	if ok {
		abase, aargs, aok := baztypes.SplitGenericTypeStrings(string(actual))
		if !aok || abase != base || len(args) != len(aargs) {
			return
		}
		for i := range args {
			unifyType(ast.Type(args[i]), ast.Type(aargs[i]), mapping)
		}
		return
	}
	mapping[string(expected)] = actual
}

func cloneEnv(env map[string]ast.Type) map[string]ast.Type {
	out := map[string]ast.Type{}
	for k, v := range env {
		out[k] = v
	}
	return out
}

func (m *monoCtx) markFuncEmitted(fn *ast.FuncDecl) {
	if fn == nil {
		return
	}
	m.emittedFuncs[fn.Name] = true
	if fn.InternalName != "" {
		m.emittedFuncs[fn.InternalName] = true
	}
}
