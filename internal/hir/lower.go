package hir

import (
	"fmt"

	"baziclang/internal/ast"
	baztypes "baziclang/internal/types"
)

func Lower(p *ast.Program) (*Program, error) {
	if p == nil {
		return nil, fmt.Errorf("hir: nil program")
	}
	l := &hirLowerer{
		payloadEnums: map[string]payloadEnumInfo{},
		subst:        map[string]payloadFieldSubst{},
	}
	for _, decl := range p.Decls {
		if ed, ok := decl.(*ast.EnumDecl); ok && ed.HasPayloads() {
			name := firstNonEmpty(ed.InternalName, ed.Name)
			payloads := map[string][]baztypes.Type{}
			for v, pts := range ed.VariantPayloads {
				bpts := make([]baztypes.Type, 0, len(pts))
				for _, pt := range pts {
					bpts = append(bpts, baztypes.MustParse(pt))
				}
				payloads[v] = bpts
			}
			l.payloadEnums[name] = payloadEnumInfo{
				name:        name,
				tagEnumName: "__enum_tag_" + name,
				variants:    append([]string{}, ed.Variants...),
				payloads:    payloads,
			}
		}
	}
	out := &Program{
		NodeInfo: NodeInfo{Range: p.Span()},
		Decls:    make([]Decl, 0, len(p.Decls)),
	}
	for _, decl := range p.Decls {
		if ed, ok := decl.(*ast.EnumDecl); ok && ed.HasPayloads() {
			name := firstNonEmpty(ed.InternalName, ed.Name)
			info := l.payloadEnums[name]
			tagVariants := make([]string, 0, len(info.variants))
			fields := make([]StructField, 0, 1+len(info.variants))
			fields = append(fields, StructField{Range: ed.Span(), Name: "__tag", Type: baztypes.MustParse(ast.Type(info.tagEnumName))})
			for _, v := range info.variants {
				tagVariants = append(tagVariants, payloadTagVariant(info.name, v))
				for i, pt := range info.payloads[v] {
					fields = append(fields, StructField{Range: ed.Span(), Name: payloadFieldName(v, i), Type: pt})
				}
			}
			out.Decls = append(out.Decls, &EnumDecl{
				NodeInfo: NodeInfo{Range: ed.Span()},
				Name:     info.tagEnumName,
				Variants: tagVariants,
			})
			out.Decls = append(out.Decls, &StructDecl{
				NodeInfo: NodeInfo{Range: ed.Span()},
				Name:     info.name,
				Fields:   fields,
			})
			continue
		}
		lowered, err := l.lowerDecl(decl)
		if err != nil {
			return nil, err
		}
		out.Decls = append(out.Decls, lowered)
	}
	return out, nil
}

type payloadEnumInfo struct {
	name        string
	tagEnumName string
	variants    []string
	payloads    map[string][]baztypes.Type
}

type payloadFieldSubst struct {
	subj  string
	field string
}

func payloadTagVariant(enumName, variant string) string {
	return "__tag_" + enumName + "_" + variant
}

func payloadFieldName(variant string, idx int) string {
	return fmt.Sprintf("__p_%s_%d", variant, idx)
}

type hirLowerer struct {
	tryCounter   int
	matchCounter int
	pending      []Stmt
	payloadEnums map[string]payloadEnumInfo
	subst        map[string]payloadFieldSubst
}

func (l *hirLowerer) cloneSubst() map[string]payloadFieldSubst {
	out := make(map[string]payloadFieldSubst, len(l.subst))
	for k, v := range l.subst {
		out[k] = v
	}
	return out
}

func (l *hirLowerer) lowerPayloadEnumCtor(info NodeInfo, enumName, variant string, args []Expr) (Expr, error) {
	pe, ok := l.payloadEnums[enumName]
	if !ok {
		return nil, fmt.Errorf("hir: unknown payload enum '%s'", enumName)
	}
	fields := make([]StructLitField, 0, 1+len(args))
	fields = append(fields, StructLitField{
		Range: info.Range,
		Name:  "__tag",
		Value: &IdentExpr{NodeInfo: info, Name: payloadTagVariant(pe.name, variant)},
	})
	for _, v := range pe.variants {
		for i, pt := range pe.payloads[v] {
			var val Expr = &ZeroExpr{NodeInfo: info, Type: pt}
			if v == variant && i < len(args) {
				val = args[i]
			}
			fields = append(fields, StructLitField{
				Range: info.Range,
				Name:  payloadFieldName(v, i),
				Value: val,
			})
		}
	}
	return &StructLitExpr{
		NodeInfo: info,
		TypeName: pe.name,
		Fields:   fields,
	}, nil
}

func (l *hirLowerer) lowerDecl(d ast.Decl) (Decl, error) {
	switch decl := d.(type) {
	case *ast.ImportDecl:
		return &ImportDecl{NodeInfo: NodeInfo{Range: decl.Span()}, Path: decl.Path, Alias: decl.Alias, ExplicitAlias: decl.ExplicitAlias}, nil
	case *ast.StructDecl:
		fields := make([]StructField, 0, len(decl.Fields))
		for _, field := range decl.Fields {
			fields = append(fields, StructField{Range: field.Range, Name: field.Name, Type: baztypes.MustParse(field.Type)})
		}
		return &StructDecl{
			NodeInfo:        NodeInfo{Range: decl.Span()},
			Name:            firstNonEmpty(decl.InternalName, decl.Name),
			TypeParams:      append([]string{}, decl.TypeParams...),
			TypeParamBounds: cloneTypeMap(decl.TypeParamBounds),
			Fields:          fields,
		}, nil
	case *ast.InterfaceDecl:
		methods := make([]InterfaceMethod, 0, len(decl.Methods))
		for _, method := range decl.Methods {
			params := make([]Param, 0, len(method.Params))
			for _, param := range method.Params {
				params = append(params, Param{Range: param.Range, Name: param.Name, Type: baztypes.MustParse(param.Type)})
			}
			methods = append(methods, InterfaceMethod{Range: method.Range, Name: method.Name, Params: params, Return: baztypes.MustParse(method.Return)})
		}
		return &InterfaceDecl{NodeInfo: NodeInfo{Range: decl.Span()}, Name: firstNonEmpty(decl.InternalName, decl.Name), Methods: methods}, nil
	case *ast.ImplDecl:
		return &ImplDecl{
			NodeInfo:      NodeInfo{Range: decl.Span()},
			StructType:    baztypes.MustParse(decl.StructType),
			InterfaceName: decl.InterfaceName,
		}, nil
	case *ast.EnumDecl:
		return &EnumDecl{NodeInfo: NodeInfo{Range: decl.Span()}, Name: firstNonEmpty(decl.InternalName, decl.Name), Variants: append([]string{}, decl.Variants...)}, nil
	case *ast.FuncDecl:
		params := make([]Param, 0, len(decl.Params))
		for _, param := range decl.Params {
			params = append(params, Param{Range: param.Range, Name: param.Name, Type: baztypes.MustParse(param.Type)})
		}
		if decl.IsExtern {
			return &FuncDecl{
				NodeInfo:   NodeInfo{Range: decl.Span()},
				IsExtern:   true,
				ExternABI:  decl.ExternABI,
				Name:       decl.Name,
				Params:     params,
				ReturnType: baztypes.MustParse(decl.ReturnType),
				Body:       nil,
			}, nil
		}
		body, err := l.lowerBlock(decl.Body)
		if err != nil {
			return nil, err
		}
		return &FuncDecl{
			NodeInfo:        NodeInfo{Range: decl.Span()},
			Name:            firstNonEmpty(decl.InternalName, decl.Name),
			TypeParams:      append([]string{}, decl.TypeParams...),
			TypeParamBounds: cloneTypeMap(decl.TypeParamBounds),
			Params:          params,
			ReturnType:      baztypes.MustParse(decl.ReturnType),
			Body:            body,
		}, nil
	case *ast.GlobalLetDecl:
		init, err := l.lowerExpr(decl.Init)
		if err != nil {
			return nil, err
		}
		return &GlobalLetDecl{
			NodeInfo: NodeInfo{Range: decl.Span()},
			Name:     firstNonEmpty(decl.InternalName, decl.Name),
			Type:     baztypes.MustParse(decl.Type),
			Init:     init,
			IsConst:  decl.IsConst,
		}, nil
	default:
		return nil, fmt.Errorf("hir: unsupported declaration %T", d)
	}
}

func (l *hirLowerer) lowerBlock(b *ast.BlockStmt) (*BlockStmt, error) {
	if b == nil {
		return nil, nil
	}
	prevPending := l.pending
	l.pending = nil
	defer func() { l.pending = prevPending }()
	out := &BlockStmt{NodeInfo: NodeInfo{Range: b.Span()}, Stmts: make([]Stmt, 0, len(b.Stmts))}
	for _, stmt := range b.Stmts {
		l.pending = nil
		lowered, err := l.lowerStmt(stmt)
		if err != nil {
			return nil, err
		}
		if len(l.pending) > 0 {
			out.Stmts = append(out.Stmts, l.pending...)
			l.pending = nil
		}
		out.Stmts = append(out.Stmts, lowered)
	}
	return out, nil
}

func (l *hirLowerer) lowerStmt(s ast.Stmt) (Stmt, error) {
	switch st := s.(type) {
	case *ast.BlockStmt:
		return l.lowerBlock(st)
	case *ast.LetStmt:
		init, err := l.lowerExpr(st.Init)
		if err != nil {
			return nil, err
		}
		return &LetStmt{NodeInfo: NodeInfo{Range: st.Span()}, Name: st.Name, Type: baztypes.MustParse(st.Type), Init: init, IsConst: st.IsConst}, nil
	case *ast.AssignStmt:
		target, err := l.lowerExpr(st.Target)
		if err != nil {
			return nil, err
		}
		value, err := l.lowerExpr(st.Value)
		if err != nil {
			return nil, err
		}
		if st.Op != "" {
			lhs, err := l.lowerExpr(st.Target)
			if err != nil {
				return nil, err
			}
			value = &BinaryExpr{
				NodeInfo: NodeInfo{Range: st.Span()},
				Left:     lhs,
				Op:       st.Op,
				Right:    value,
			}
		}
		return &AssignStmt{NodeInfo: NodeInfo{Range: st.Span()}, Target: target, Value: value}, nil
	case *ast.IfStmt:
		cond, err := l.lowerExpr(st.Cond)
		if err != nil {
			return nil, err
		}
		thenBlock, err := l.lowerBlock(st.Then)
		if err != nil {
			return nil, err
		}
		elseBlock, err := l.lowerBlock(st.Else)
		if err != nil {
			return nil, err
		}
		return &IfStmt{NodeInfo: NodeInfo{Range: st.Span()}, Cond: cond, Then: thenBlock, Else: elseBlock}, nil
	case *ast.WhileStmt:
		savedPending := l.pending
		l.pending = nil
		cond, err := l.lowerExpr(st.Cond)
		condPending := l.pending
		l.pending = savedPending
		if err != nil {
			return nil, err
		}
		body, err := l.lowerBlock(st.Body)
		if err != nil {
			return nil, err
		}
		if len(condPending) > 0 {
			info := NodeInfo{Range: st.Span()}
			loopStmts := make([]Stmt, 0, len(condPending)+1+len(body.Stmts))
			loopStmts = append(loopStmts, condPending...)
			loopStmts = append(loopStmts, &IfStmt{
				NodeInfo: info,
				Cond:     &UnaryExpr{NodeInfo: info, Op: "!", Right: cond},
				Then:     &BlockStmt{NodeInfo: info, Stmts: []Stmt{&BreakStmt{NodeInfo: info}}},
			})
			loopStmts = append(loopStmts, body.Stmts...)
			return &WhileStmt{
				NodeInfo: info,
				Cond:     &BoolExpr{NodeInfo: info, Value: true},
				Body:     &BlockStmt{NodeInfo: body.NodeInfo, Stmts: loopStmts},
			}, nil
		}
		return &WhileStmt{NodeInfo: NodeInfo{Range: st.Span()}, Cond: cond, Body: body}, nil
	case *ast.BreakStmt:
		return &BreakStmt{NodeInfo: NodeInfo{Range: st.Span()}}, nil
	case *ast.ContinueStmt:
		return &ContinueStmt{NodeInfo: NodeInfo{Range: st.Span()}}, nil
	case *ast.ForInStmt:
		return l.lowerForInStmt(st)
	case *ast.MatchStmt:
		subject, err := l.lowerExpr(st.Subject)
		if err != nil {
			return nil, err
		}
		if pe, isPayload := l.payloadEnums[st.SubjectEnum]; isPayload {
			l.matchCounter++
			subjTmp := fmt.Sprintf("__match_subj_%d", l.matchCounter)
			info := NodeInfo{Range: st.Span()}
			arms := make([]MatchArm, 0, len(st.Arms))
			for _, arm := range st.Arms {
				if arm.Variant == "_" {
					for _, v := range arm.WildcardVariants {
						body, err := l.lowerBlock(arm.Body)
						if err != nil {
							return nil, err
						}
						arms = append(arms, MatchArm{Range: arm.Range, Variant: payloadTagVariant(pe.name, v), Body: body})
					}
					continue
				}
				pts := pe.payloads[arm.Variant]
				var guard Expr
				if arm.Guard != nil {
					prevSubst := l.subst
					l.subst = l.cloneSubst()
					for j, bName := range arm.Bindings {
						if bName != "_" && j < len(pts) {
							l.subst[bName] = payloadFieldSubst{subj: subjTmp, field: payloadFieldName(arm.Variant, j)}
						}
					}
					guard, err = l.lowerExpr(arm.Guard)
					l.subst = prevSubst
					if err != nil {
						return nil, err
					}
				}
				prevSubst := l.subst
				if len(arm.Bindings) > 0 {
					l.subst = l.cloneSubst()
					for _, bName := range arm.Bindings {
						delete(l.subst, bName)
					}
				}
				body, err := l.lowerBlock(arm.Body)
				l.subst = prevSubst
				if err != nil {
					return nil, err
				}
				if len(arm.Bindings) > 0 {
					prefix := make([]Stmt, 0, len(arm.Bindings)+len(body.Stmts))
					for j, bName := range arm.Bindings {
						if bName == "_" || j >= len(pts) {
							continue
						}
						prefix = append(prefix, &LetStmt{
							NodeInfo: NodeInfo{Range: arm.Range},
							Name:     bName,
							Type:     pts[j],
							Init: &FieldAccessExpr{
								NodeInfo: NodeInfo{Range: arm.Range},
								Object:   &IdentExpr{NodeInfo: NodeInfo{Range: arm.Range}, Name: subjTmp},
								Field:    payloadFieldName(arm.Variant, j),
							},
							IsConst: true,
						})
					}
					body.Stmts = append(prefix, body.Stmts...)
				}
				arms = append(arms, MatchArm{Range: arm.Range, Variant: payloadTagVariant(pe.name, arm.Variant), Guard: guard, Body: body})
			}
			return &BlockStmt{
				NodeInfo: info,
				Stmts: []Stmt{
					&LetStmt{
						NodeInfo: info,
						Name:     subjTmp,
						Type:     baztypes.MustParse(ast.Type(pe.name)),
						Init:     subject,
						IsConst:  true,
					},
					&MatchStmt{
						NodeInfo: info,
						Subject:  &FieldAccessExpr{NodeInfo: info, Object: &IdentExpr{NodeInfo: info, Name: subjTmp}, Field: "__tag"},
						Arms:     arms,
					},
				},
			}, nil
		}
		arms := make([]MatchArm, 0, len(st.Arms))
		for _, arm := range st.Arms {
			if arm.Variant == "_" {
				for _, v := range arm.WildcardVariants {
					body, err := l.lowerBlock(arm.Body)
					if err != nil {
						return nil, err
					}
					arms = append(arms, MatchArm{Range: arm.Range, Variant: v, Body: body})
				}
				continue
			}
			guard, err := l.lowerOptionalExpr(arm.Guard)
			if err != nil {
				return nil, err
			}
			body, err := l.lowerBlock(arm.Body)
			if err != nil {
				return nil, err
			}
			arms = append(arms, MatchArm{Range: arm.Range, Variant: arm.Variant, Guard: guard, Body: body})
		}
		return &MatchStmt{NodeInfo: NodeInfo{Range: st.Span()}, Subject: subject, Arms: arms}, nil
	case *ast.ReturnStmt:
		value, err := l.lowerOptionalExpr(st.Value)
		if err != nil {
			return nil, err
		}
		return &ReturnStmt{NodeInfo: NodeInfo{Range: st.Span()}, Value: value}, nil
	case *ast.ExprStmt:
		expr, err := l.lowerExpr(st.Expr)
		if err != nil {
			return nil, err
		}
		return &ExprStmt{NodeInfo: NodeInfo{Range: st.Span()}, Expr: expr}, nil
	default:
		return nil, fmt.Errorf("hir: unsupported statement %T", s)
	}
}

func (l *hirLowerer) lowerForInStmt(st *ast.ForInStmt) (Stmt, error) {
	body, err := l.lowerBlock(st.Body)
	if err != nil {
		return nil, err
	}
	info := NodeInfo{Range: st.Span()}
	intType := baztypes.MustParse(ast.TypeInt)
	if st.RangeStart != nil {
		startExpr, err := l.lowerExpr(st.RangeStart)
		if err != nil {
			return nil, err
		}
		endExpr, err := l.lowerExpr(st.RangeEnd)
		if err != nil {
			return nil, err
		}
		loopBodyStmts := make([]Stmt, 0, len(body.Stmts)+2)
		if st.ItemName != "_" {
			loopBodyStmts = append(loopBodyStmts, &LetStmt{
				NodeInfo: info,
				Name:     st.ItemName,
				Type:     intType,
				Init:     &IdentExpr{NodeInfo: info, Name: "__for_cur"},
				IsConst:  true,
			})
		}
		loopBodyStmts = append(loopBodyStmts, &AssignStmt{
			NodeInfo: info,
			Target:   &IdentExpr{NodeInfo: info, Name: "__for_cur"},
			Value: &BinaryExpr{
				NodeInfo: info,
				Left:     &IdentExpr{NodeInfo: info, Name: "__for_cur"},
				Op:       "+",
				Right:    &IntExpr{NodeInfo: info, Value: 1},
			},
		})
		loopBodyStmts = append(loopBodyStmts, body.Stmts...)
		return &BlockStmt{
			NodeInfo: info,
			Stmts: []Stmt{
				&LetStmt{NodeInfo: info, Name: "__for_cur", Type: intType, Init: startExpr},
				&LetStmt{NodeInfo: info, Name: "__for_end", Type: intType, Init: endExpr, IsConst: true},
				&WhileStmt{
					NodeInfo: info,
					Cond: &BinaryExpr{
						NodeInfo: info,
						Left:     &IdentExpr{NodeInfo: info, Name: "__for_cur"},
						Op:       "<",
						Right:    &IdentExpr{NodeInfo: info, Name: "__for_end"},
					},
					Body: &BlockStmt{NodeInfo: body.NodeInfo, Stmts: loopBodyStmts},
				},
			},
		}, nil
	}
	iterExpr, err := l.lowerExpr(st.Iterable)
	if err != nil {
		return nil, err
	}
	itemType := baztypes.MustParse(st.ItemType)
	arrType := baztypes.MustParse(baztypes.Array(st.ItemType))
	loopBodyStmts := make([]Stmt, 0, len(body.Stmts)+2)
	if st.ItemName != "_" {
		loopBodyStmts = append(loopBodyStmts, &LetStmt{
			NodeInfo: info,
			Name:     st.ItemName,
			Type:     itemType,
			Init: &IndexExpr{
				NodeInfo: info,
				Target:   &IdentExpr{NodeInfo: info, Name: "__for_arr"},
				Index:    &IdentExpr{NodeInfo: info, Name: "__for_idx"},
			},
			IsConst: true,
		})
	}
	loopBodyStmts = append(loopBodyStmts, &AssignStmt{
		NodeInfo: info,
		Target:   &IdentExpr{NodeInfo: info, Name: "__for_idx"},
		Value: &BinaryExpr{
			NodeInfo: info,
			Left:     &IdentExpr{NodeInfo: info, Name: "__for_idx"},
			Op:       "+",
			Right:    &IntExpr{NodeInfo: info, Value: 1},
		},
	})
	loopBodyStmts = append(loopBodyStmts, body.Stmts...)
	return &BlockStmt{
		NodeInfo: info,
		Stmts: []Stmt{
			&LetStmt{NodeInfo: info, Name: "__for_arr", Type: arrType, Init: iterExpr, IsConst: true},
			&LetStmt{
				NodeInfo: info,
				Name:     "__for_len",
				Type:     intType,
				Init:     &CallExpr{NodeInfo: info, Func: "len", Args: []Expr{&IdentExpr{NodeInfo: info, Name: "__for_arr"}}},
				IsConst:  true,
			},
			&LetStmt{NodeInfo: info, Name: "__for_idx", Type: intType, Init: &IntExpr{NodeInfo: info, Value: 0}},
			&WhileStmt{
				NodeInfo: info,
				Cond: &BinaryExpr{
					NodeInfo: info,
					Left:     &IdentExpr{NodeInfo: info, Name: "__for_idx"},
					Op:       "<",
					Right:    &IdentExpr{NodeInfo: info, Name: "__for_len"},
				},
				Body: &BlockStmt{NodeInfo: body.NodeInfo, Stmts: loopBodyStmts},
			},
		},
	}, nil
}

func (l *hirLowerer) lowerExpr(e ast.Expr) (Expr, error) {
	switch ex := e.(type) {
	case *ast.IdentExpr:
		if ex.IsFuncRef {
			return &FuncRefExpr{
				NodeInfo: NodeInfo{Range: ex.Span()},
				Name:     firstNonEmpty(ex.Resolved, ex.Name),
				Type:     baztypes.MustParse(ex.FuncType),
			}, nil
		}
		if ex.EnumType != "" {
			return l.lowerPayloadEnumCtor(NodeInfo{Range: ex.Span()}, ex.EnumType, ex.Name, nil)
		}
		if sub, ok := l.subst[ex.Name]; ok {
			info := NodeInfo{Range: ex.Span()}
			return &FieldAccessExpr{
				NodeInfo: info,
				Object:   &IdentExpr{NodeInfo: info, Name: sub.subj},
				Field:    sub.field,
			}, nil
		}
		return &IdentExpr{NodeInfo: NodeInfo{Range: ex.Span()}, Name: firstNonEmpty(ex.Resolved, ex.Name)}, nil
	case *ast.IntExpr:
		return &IntExpr{NodeInfo: NodeInfo{Range: ex.Span()}, Value: ex.Value}, nil
	case *ast.FloatExpr:
		return &FloatExpr{NodeInfo: NodeInfo{Range: ex.Span()}, Value: ex.Value}, nil
	case *ast.BoolExpr:
		return &BoolExpr{NodeInfo: NodeInfo{Range: ex.Span()}, Value: ex.Value}, nil
	case *ast.StringExpr:
		return &StringExpr{NodeInfo: NodeInfo{Range: ex.Span()}, Value: ex.Value}, nil
	case *ast.NilExpr:
		return &NilExpr{NodeInfo: NodeInfo{Range: ex.Span()}}, nil
	case *ast.UnaryExpr:
		right, err := l.lowerExpr(ex.Right)
		if err != nil {
			return nil, err
		}
		return &UnaryExpr{NodeInfo: NodeInfo{Range: ex.Span()}, Op: ex.Op, Right: right}, nil
	case *ast.BinaryExpr:
		left, err := l.lowerExpr(ex.Left)
		if err != nil {
			return nil, err
		}
		if ex.Op == "&&" || ex.Op == "||" {
			saved := l.pending
			l.pending = nil
			right, err := l.lowerExpr(ex.Right)
			rhsPending := l.pending
			l.pending = saved
			if err != nil {
				return nil, err
			}
			if len(rhsPending) > 0 {
				l.tryCounter++
				scName := fmt.Sprintf("__try_sc_%d", l.tryCounter)
				info := NodeInfo{Range: ex.Span()}
				l.pending = append(l.pending, &LetStmt{
					NodeInfo: info,
					Name:     scName,
					Type:     baztypes.MustParse(ast.TypeBool),
					Init:     left,
				})
				var cond Expr = &IdentExpr{NodeInfo: info, Name: scName}
				if ex.Op == "||" {
					cond = &UnaryExpr{NodeInfo: info, Op: "!", Right: cond}
				}
				thenStmts := append(rhsPending, &AssignStmt{
					NodeInfo: info,
					Target:   &IdentExpr{NodeInfo: info, Name: scName},
					Value:    right,
				})
				l.pending = append(l.pending, &IfStmt{
					NodeInfo: info,
					Cond:     cond,
					Then:     &BlockStmt{NodeInfo: info, Stmts: thenStmts},
				})
				return &IdentExpr{NodeInfo: info, Name: scName}, nil
			}
			return &BinaryExpr{NodeInfo: NodeInfo{Range: ex.Span()}, Left: left, Op: ex.Op, Right: right}, nil
		}
		right, err := l.lowerExpr(ex.Right)
		if err != nil {
			return nil, err
		}
		return &BinaryExpr{NodeInfo: NodeInfo{Range: ex.Span()}, Left: left, Op: ex.Op, Right: right}, nil
	case *ast.CallExpr:
		if ex.EnumType != "" {
			args := make([]Expr, 0, len(ex.Args))
			for _, arg := range ex.Args {
				lowered, err := l.lowerExpr(arg)
				if err != nil {
					return nil, err
				}
				args = append(args, lowered)
			}
			return l.lowerPayloadEnumCtor(NodeInfo{Range: ex.Span()}, ex.EnumType, ex.EnumVariant, args)
		}
		if ex.CalleeExpr != nil {
			callee, err := l.lowerExpr(ex.CalleeExpr)
			if err != nil {
				return nil, err
			}
			args := make([]Expr, 0, len(ex.Args))
			for _, arg := range ex.Args {
				lowered, err := l.lowerExpr(arg)
				if err != nil {
					return nil, err
				}
				args = append(args, lowered)
			}
			return &IndirectCallExpr{
				NodeInfo:   NodeInfo{Range: ex.Span()},
				Callee:     callee,
				Args:       args,
				ReturnType: baztypes.MustParse(ex.ReturnType),
			}, nil
		}
		if ex.Receiver != nil || ex.Method != "" || ex.Callee == "" {
			return nil, fmt.Errorf("hir: unresolved call expression at %d:%d", ex.Span().Start.Line, ex.Span().Start.Col)
		}
		args := make([]Expr, 0, len(ex.Args))
		for _, arg := range ex.Args {
			lowered, err := l.lowerExpr(arg)
			if err != nil {
				return nil, err
			}
			args = append(args, lowered)
		}
		return &CallExpr{NodeInfo: NodeInfo{Range: ex.Span()}, Func: ex.Callee, Args: args}, nil
	case *ast.FieldAccessExpr:
		if ex.ResolvedGlobal != "" {
			return &IdentExpr{NodeInfo: NodeInfo{Range: ex.Span()}, Name: ex.ResolvedGlobal}, nil
		}
		object, err := l.lowerExpr(ex.Object)
		if err != nil {
			return nil, err
		}
		return &FieldAccessExpr{NodeInfo: NodeInfo{Range: ex.Span()}, Object: object, Field: ex.Field}, nil
	case *ast.StructLitExpr:
		fields := make([]StructLitField, 0, len(ex.Fields))
		for _, field := range ex.Fields {
			value, err := l.lowerExpr(field.Value)
			if err != nil {
				return nil, err
			}
			fields = append(fields, StructLitField{Range: field.Range, Name: field.Name, Value: value})
		}
		return &StructLitExpr{NodeInfo: NodeInfo{Range: ex.Span()}, TypeName: ex.TypeName, Fields: fields}, nil
	case *ast.ArrayLitExpr:
		elems := make([]Expr, 0, len(ex.Elements))
		for _, el := range ex.Elements {
			lowered, err := l.lowerExpr(el)
			if err != nil {
				return nil, err
			}
			elems = append(elems, lowered)
		}
		return &ArrayLitExpr{
			NodeInfo: NodeInfo{Range: ex.Span()},
			ElemType: baztypes.MustParse(ex.ElemType),
			Elements: elems,
		}, nil
	case *ast.MapLitExpr:
		entries := make([]MapLitEntry, 0, len(ex.Entries))
		for _, entry := range ex.Entries {
			k, err := l.lowerExpr(entry.Key)
			if err != nil {
				return nil, err
			}
			v, err := l.lowerExpr(entry.Value)
			if err != nil {
				return nil, err
			}
			entries = append(entries, MapLitEntry{Range: entry.Range, Key: k, Value: v})
		}
		return &MapLitExpr{
			NodeInfo:  NodeInfo{Range: ex.Span()},
			KeyType:   baztypes.MustParse(ex.KeyType),
			ValueType: baztypes.MustParse(ex.ValueType),
			Entries:   entries,
		}, nil
	case *ast.IndexExpr:
		target, err := l.lowerExpr(ex.Target)
		if err != nil {
			return nil, err
		}
		idx, err := l.lowerExpr(ex.Index)
		if err != nil {
			return nil, err
		}
		return &IndexExpr{NodeInfo: NodeInfo{Range: ex.Span()}, Target: target, Index: idx}, nil
	case *ast.SliceExpr:
		target, err := l.lowerExpr(ex.Target)
		if err != nil {
			return nil, err
		}
		startExpr, err := l.lowerOptionalExpr(ex.Start)
		if err != nil {
			return nil, err
		}
		endExpr, err := l.lowerOptionalExpr(ex.End)
		if err != nil {
			return nil, err
		}
		return &SliceExpr{NodeInfo: NodeInfo{Range: ex.Span()}, Target: target, Start: startExpr, End: endExpr}, nil
	case *ast.TryExpr:
		inner, err := l.lowerExpr(ex.Expr)
		if err != nil {
			return nil, err
		}
		l.tryCounter++
		tmpName := fmt.Sprintf("__try_res_%d", l.tryCounter)
		info := NodeInfo{Range: ex.Span()}
		l.pending = append(l.pending, &LetStmt{
			NodeInfo: info,
			Name:     tmpName,
			Type:     baztypes.MustParse(ex.ResultType),
			Init:     inner,
			IsConst:  true,
		})
		l.pending = append(l.pending, &IfStmt{
			NodeInfo: info,
			Cond: &UnaryExpr{
				NodeInfo: info,
				Op:       "!",
				Right:    &FieldAccessExpr{NodeInfo: info, Object: &IdentExpr{NodeInfo: info, Name: tmpName}, Field: "is_ok"},
			},
			Then: &BlockStmt{
				NodeInfo: info,
				Stmts: []Stmt{
					&ReturnStmt{
						NodeInfo: info,
						Value: &StructLitExpr{
							NodeInfo: info,
							TypeName: string(ex.ReturnType),
							Fields: []StructLitField{
								{Range: ex.Span(), Name: "is_ok", Value: &BoolExpr{NodeInfo: info, Value: false}},
								{Range: ex.Span(), Name: "value", Value: &ZeroExpr{NodeInfo: info, Type: baztypes.MustParse(ex.ReturnOkType)}},
								{Range: ex.Span(), Name: "err", Value: &FieldAccessExpr{NodeInfo: info, Object: &IdentExpr{NodeInfo: info, Name: tmpName}, Field: "err"}},
							},
						},
					},
				},
			},
		})
		return &FieldAccessExpr{NodeInfo: info, Object: &IdentExpr{NodeInfo: info, Name: tmpName}, Field: "value"}, nil
	case *ast.MatchExpr:
		if ex.ResolvedType == ast.TypeInvalid {
			return nil, fmt.Errorf("hir: unresolved match expression type at %d:%d", ex.Span().Start.Line, ex.Span().Start.Col)
		}
		subject, err := l.lowerExpr(ex.Subject)
		if err != nil {
			return nil, err
		}
		if pe, isPayload := l.payloadEnums[ex.SubjectEnum]; isPayload {
			l.matchCounter++
			subjTmp := fmt.Sprintf("__match_subj_%d", l.matchCounter)
			info := NodeInfo{Range: ex.Span()}
			l.pending = append(l.pending, &LetStmt{
				NodeInfo: info,
				Name:     subjTmp,
				Type:     baztypes.MustParse(ast.Type(pe.name)),
				Init:     subject,
				IsConst:  true,
			})
			arms := make([]MatchExprArm, 0, len(ex.Arms))
			for _, arm := range ex.Arms {
				if arm.Variant == "_" {
					for _, v := range arm.WildcardVariants {
						value, err := l.lowerExpr(arm.Value)
						if err != nil {
							return nil, err
						}
						arms = append(arms, MatchExprArm{Range: arm.Range, Variant: payloadTagVariant(pe.name, v), Value: value})
					}
					continue
				}
				pts := pe.payloads[arm.Variant]
				prevSubst := l.subst
				l.subst = l.cloneSubst()
				for j, bName := range arm.Bindings {
					if bName != "_" && j < len(pts) {
						l.subst[bName] = payloadFieldSubst{subj: subjTmp, field: payloadFieldName(arm.Variant, j)}
					}
				}
				guard, err := l.lowerOptionalExpr(arm.Guard)
				if err != nil {
					l.subst = prevSubst
					return nil, err
				}
				value, err := l.lowerExpr(arm.Value)
				l.subst = prevSubst
				if err != nil {
					return nil, err
				}
				arms = append(arms, MatchExprArm{Range: arm.Range, Variant: payloadTagVariant(pe.name, arm.Variant), Guard: guard, Value: value})
			}
			return &MatchExpr{
				NodeInfo: info,
				Subject:  &FieldAccessExpr{NodeInfo: info, Object: &IdentExpr{NodeInfo: info, Name: subjTmp}, Field: "__tag"},
				Arms:     arms,
				Type:     baztypes.MustParse(ex.ResolvedType),
			}, nil
		}
		arms := make([]MatchExprArm, 0, len(ex.Arms))
		for _, arm := range ex.Arms {
			if arm.Variant == "_" {
				for _, v := range arm.WildcardVariants {
					value, err := l.lowerExpr(arm.Value)
					if err != nil {
						return nil, err
					}
					arms = append(arms, MatchExprArm{Range: arm.Range, Variant: v, Value: value})
				}
				continue
			}
			guard, err := l.lowerOptionalExpr(arm.Guard)
			if err != nil {
				return nil, err
			}
			value, err := l.lowerExpr(arm.Value)
			if err != nil {
				return nil, err
			}
			arms = append(arms, MatchExprArm{Range: arm.Range, Variant: arm.Variant, Guard: guard, Value: value})
		}
		return &MatchExpr{NodeInfo: NodeInfo{Range: ex.Span()}, Subject: subject, Arms: arms, Type: baztypes.MustParse(ex.ResolvedType)}, nil
	case *ast.FuncLitExpr:
		params := make([]Param, 0, len(ex.Params))
		for _, param := range ex.Params {
			params = append(params, Param{Range: param.Range, Name: param.Name, Type: baztypes.MustParse(param.Type)})
		}
		captures := make([]CaptureVar, 0, len(ex.Captures))
		for _, capVar := range ex.Captures {
			captures = append(captures, CaptureVar{Name: capVar.Name, Type: baztypes.MustParse(capVar.Type)})
		}
		body, err := l.lowerBlock(ex.Body)
		if err != nil {
			return nil, err
		}
		return &FuncLitExpr{
			NodeInfo:   NodeInfo{Range: ex.Span()},
			Params:     params,
			ReturnType: baztypes.MustParse(ex.ReturnType),
			Captures:   captures,
			Body:       body,
		}, nil
	default:
		return nil, fmt.Errorf("hir: unsupported expression %T", e)
	}
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func (l *hirLowerer) lowerOptionalExpr(e ast.Expr) (Expr, error) {
	if e == nil {
		return nil, nil
	}
	return l.lowerExpr(e)
}

func cloneTypeMap(in map[string]ast.Type) map[string]baztypes.Type {
	if in == nil {
		return nil
	}
	out := make(map[string]baztypes.Type, len(in))
	for k, v := range in {
		out[k] = baztypes.MustParse(v)
	}
	return out
}
