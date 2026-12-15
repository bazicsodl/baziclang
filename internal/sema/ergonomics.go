package sema

import (
	"baziclang/internal/ast"
	baztypes "baziclang/internal/types"
)

// rewriteBuiltinMethod lowers fluent method calls on core built-in types
// (string, []T, Map[K,V]) into their canonical builtin/stdlib calls so both
// Go and LLVM backends support them with zero overhead.
func (c *Checker) rewriteBuiltinMethod(ex *ast.CallExpr, receiverType ast.Type) (ast.Type, bool, error) {
	if len(ex.ArgNames) > 0 {
		return ast.TypeInvalid, false, nil
	}
	if receiverType == ast.TypeString {
		switch ex.Method {
		case "len":
			ex.Callee = "len"
		case "trim":
			ex.Callee = "trim_space"
		case "lower":
			ex.Callee = "to_lower"
		case "upper":
			ex.Callee = "to_upper"
		case "contains":
			ex.Callee = "contains"
		case "starts_with":
			ex.Callee = "starts_with"
		case "ends_with":
			ex.Callee = "ends_with"
		case "replace":
			ex.Callee = "replace"
		case "repeat":
			ex.Callee = "repeat"
		case "index_of":
			ex.Callee = "__std_str_index_of"
		case "slice":
			ex.Callee = "__std_str_slice"
		case "split":
			if sig, status := c.resolveFunction("str_split"); status == typeLookupFound {
				ex.Callee = firstNonEmpty(sig.InternalName, "str_split")
				ex.Args = append([]ast.Expr{ex.Receiver}, ex.Args...)
				ex.Receiver = nil
				ex.Method = ""
				t, err := c.checkCallExpr("str_split", ex.Args, sig)
				return t, true, err
			}
			return ast.TypeInvalid, false, nil
		default:
			return ast.TypeInvalid, false, nil
		}
		ex.Args = append([]ast.Expr{ex.Receiver}, ex.Args...)
		ex.Receiver = nil
		ex.Method = ""
		t, err := c.exprType(ex)
		return t, true, err
	}

	if baztypes.IsArray(receiverType) {
		switch ex.Method {
		case "len":
			ex.Callee = "len"
		case "push":
			ex.Callee = "push"
		default:
			return ast.TypeInvalid, false, nil
		}
		ex.Args = append([]ast.Expr{ex.Receiver}, ex.Args...)
		ex.Receiver = nil
		ex.Method = ""
		t, err := c.exprType(ex)
		return t, true, err
	}

	if baztypes.IsMap(receiverType) {
		switch ex.Method {
		case "len":
			ex.Callee = "len"
		case "has":
			ex.Callee = "has"
		case "keys":
			ex.Callee = "keys"
		case "delete":
			ex.Callee = "delete"
		default:
			return ast.TypeInvalid, false, nil
		}
		ex.Args = append([]ast.Expr{ex.Receiver}, ex.Args...)
		ex.Receiver = nil
		ex.Method = ""
		t, err := c.exprType(ex)
		return t, true, err
	}

	return ast.TypeInvalid, false, nil
}

// normalizeCallArgs resolves named arguments and default parameter values onto ex.Args
// in canonical positional order, clearing ex.ArgNames before HIR/MIR lowering.
// When receiverOffset is 1 (method call with prepended receiver), ex.Args[0] is already
// the receiver and ex.ArgNames corresponds to ex.Args[1:].
func (c *Checker) normalizeCallArgs(ex *ast.CallExpr, visibleName string, sig FuncSig, receiverOffset int) error {
	hasNamed := len(ex.ArgNames) > 0
	hasDefaults := false
	for _, d := range sig.ParamDefaults {
		if d != nil {
			hasDefaults = true
			break
		}
	}
	if !hasNamed && (!hasDefaults || len(ex.Args) == len(sig.Params)) {
		return nil
	}
	if len(sig.ParamNames) != len(sig.Params) {
		if hasNamed {
			return c.nodeError(ex, "named arguments are not supported for builtin '%s'", visibleName)
		}
		return nil
	}

	nParams := len(sig.Params)
	resolved := make([]ast.Expr, nParams)
	filled := make([]bool, nParams)

	if receiverOffset == 1 {
		if nParams == 0 || len(ex.Args) == 0 {
			return nil
		}
		resolved[0] = ex.Args[0]
		filled[0] = true
	}

	userArgs := ex.Args[receiverOffset:]
	nameIdx := map[string]int{}
	for i := receiverOffset; i < nParams; i++ {
		nameIdx[sig.ParamNames[i]] = i
	}

	sawNamed := false
	posSlot := receiverOffset
	for i, arg := range userArgs {
		argName := ""
		if i < len(ex.ArgNames) {
			argName = ex.ArgNames[i]
		}
		if argName == "" {
			if sawNamed {
				return c.nodeError(arg, "positional argument cannot follow named argument in call to '%s'", visibleName)
			}
			if posSlot >= nParams {
				return c.nodeError(arg, "function '%s' expects at most %d args, got %d", visibleName, nParams-receiverOffset, len(userArgs))
			}
			resolved[posSlot] = arg
			filled[posSlot] = true
			posSlot++
			continue
		}
		sawNamed = true
		slot, ok := nameIdx[argName]
		if !ok {
			return c.nodeError(arg, "unknown named argument '%s' in call to '%s'", argName, visibleName)
		}
		if filled[slot] {
			return c.nodeError(arg, "argument '%s' passed more than once in call to '%s'", argName, visibleName)
		}
		resolved[slot] = arg
		filled[slot] = true
	}

	for i := receiverOffset; i < nParams; i++ {
		if filled[i] {
			continue
		}
		if i < len(sig.ParamDefaults) && sig.ParamDefaults[i] != nil {
			resolved[i] = cloneDefaultExpr(sig.ParamDefaults[i])
			filled[i] = true
			continue
		}
		return c.nodeError(ex, "missing required argument '%s' in call to '%s'", sig.ParamNames[i], visibleName)
	}

	ex.Args = resolved
	ex.ArgNames = nil
	return nil
}

func cloneDefaultExpr(e ast.Expr) ast.Expr {
	if e == nil {
		return nil
	}
	switch x := e.(type) {
	case *ast.IntExpr:
		cp := *x
		return &cp
	case *ast.FloatExpr:
		cp := *x
		return &cp
	case *ast.BoolExpr:
		cp := *x
		return &cp
	case *ast.StringExpr:
		cp := *x
		return &cp
	case *ast.NilExpr:
		cp := *x
		return &cp
	case *ast.IdentExpr:
		cp := *x
		return &cp
	case *ast.UnaryExpr:
		cp := *x
		cp.Right = cloneDefaultExpr(x.Right)
		return &cp
	case *ast.BinaryExpr:
		cp := *x
		cp.Left = cloneDefaultExpr(x.Left)
		cp.Right = cloneDefaultExpr(x.Right)
		return &cp
	case *ast.ArrayLitExpr:
		cp := *x
		cp.Elements = make([]ast.Expr, len(x.Elements))
		for i, el := range x.Elements {
			cp.Elements[i] = cloneDefaultExpr(el)
		}
		return &cp
	case *ast.MapLitExpr:
		cp := *x
		cp.Entries = make([]ast.MapLitEntry, len(x.Entries))
		for i, en := range x.Entries {
			cp.Entries[i] = ast.MapLitEntry{
				Range: en.Range,
				Key:   cloneDefaultExpr(en.Key),
				Value: cloneDefaultExpr(en.Value),
			}
		}
		return &cp
	case *ast.StructLitExpr:
		cp := *x
		cp.Fields = make([]ast.StructLitField, len(x.Fields))
		for i, f := range x.Fields {
			cp.Fields[i] = ast.StructLitField{
				Range: f.Range,
				Name:  f.Name,
				Value: cloneDefaultExpr(f.Value),
			}
		}
		return &cp
	case *ast.CallExpr:
		cp := *x
		cp.Receiver = cloneDefaultExpr(x.Receiver)
		cp.CalleeExpr = cloneDefaultExpr(x.CalleeExpr)
		cp.Args = make([]ast.Expr, len(x.Args))
		for i, a := range x.Args {
			cp.Args[i] = cloneDefaultExpr(a)
		}
		if len(x.ArgNames) > 0 {
			cp.ArgNames = append([]string(nil), x.ArgNames...)
		}
		return &cp
	default:
		return e
	}
}
