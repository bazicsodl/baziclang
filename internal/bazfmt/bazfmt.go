package bazfmt

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"baziclang/internal/ast"
	"baziclang/internal/lexer"
	"baziclang/internal/parser"
)

func Format(src string) (string, error) {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	tokens, err := lexer.New(src).Tokenize()
	if err != nil {
		return "", err
	}
	prog, err := parser.New(tokens).ParseProgram()
	if err != nil {
		return "", err
	}
	commentLines := extractLineComments(src)
	emittedComment := map[int]bool{}
	writeLeadingComments := func(b *strings.Builder, targetLine int) {
		if targetLine <= 1 {
			return
		}
		var group []int
		for ln := targetLine - 1; ln >= 1; ln-- {
			if _, ok := commentLines[ln]; ok && !emittedComment[ln] {
				group = append(group, ln)
				continue
			}
			break
		}
		for i := len(group) - 1; i >= 0; i-- {
			ln := group[i]
			emittedComment[ln] = true
			b.WriteString(commentLines[ln])
			b.WriteByte('\n')
		}
	}

	var b strings.Builder
	firstDeclLine := 0
	if prog.Package != nil && prog.Package.Span().Start.Line > 0 {
		firstDeclLine = prog.Package.Span().Start.Line
	} else if len(prog.Decls) > 0 {
		firstDeclLine = prog.Decls[0].Span().Start.Line
	}
	// Preserve top-of-file header comments separated by a blank line before the first decl.
	if firstDeclLine > 1 {
		headerEnd := firstDeclLine - 1
		for headerEnd >= 1 {
			if _, ok := commentLines[headerEnd]; ok {
				headerEnd--
			} else {
				break
			}
		}
		var headerLines []int
		for ln := 1; ln <= headerEnd; ln++ {
			if _, ok := commentLines[ln]; ok {
				headerLines = append(headerLines, ln)
			}
		}
		if len(headerLines) > 0 {
			for _, ln := range headerLines {
				emittedComment[ln] = true
				b.WriteString(commentLines[ln])
				b.WriteByte('\n')
			}
			b.WriteByte('\n')
		}
	}
	if prog.Package != nil {
		writeLeadingComments(&b, prog.Package.Span().Start.Line)
		b.WriteString("package ")
		b.WriteString(prog.Package.Name)
		if len(prog.Decls) > 0 {
			b.WriteString("\n\n")
		}
	}
	for i, d := range prog.Decls {
		if i > 0 {
			b.WriteString("\n\n")
		}
		writeLeadingComments(&b, d.Span().Start.Line)
		if err := writeDecl(&b, d, 0); err != nil {
			return "", err
		}
	}
	out := b.String()
	if out != "" && !strings.HasSuffix(out, "\n") {
		out += "\n"
	}
	return out, nil
}

func extractLineComments(src string) map[int]string {
	out := map[int]string{}
	lines := strings.Split(src, "\n")
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "//") {
			out[i+1] = trimmed
		}
	}
	return out
}

func FormatFile(path string) (bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	formatted, err := Format(string(data))
	if err != nil {
		return false, err
	}
	if string(data) == formatted {
		return false, nil
	}
	if err := os.WriteFile(path, []byte(formatted), 0644); err != nil {
		return false, err
	}
	return true, nil
}

func CollectBZFiles(target string) ([]string, error) {
	abs, err := filepath.Abs(target)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		if filepath.Ext(abs) != ".bz" {
			return nil, fmt.Errorf("fmt target must be a .bz file or directory")
		}
		return []string{abs}, nil
	}
	out := []string{}
	err = filepath.WalkDir(abs, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == ".bazic" {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(d.Name(), ".bazic_") {
			return nil
		}
		if filepath.Ext(d.Name()) == ".bz" {
			out = append(out, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(out)
	return out, nil
}

func writeDecl(b *strings.Builder, d ast.Decl, indent int) error {
	switch decl := d.(type) {
	case *ast.ImportDecl:
		line := "import " + quote(decl.Path)
		if decl.Alias != "" {
			line += " as " + decl.Alias
		}
		indentWrite(b, indent, line)
	case *ast.StructDecl:
		prefix := ""
		if decl.Public {
			prefix = "pub "
		}
		if len(decl.TypeParams) > 0 {
			indentWrite(b, indent, fmt.Sprintf("%sstruct %s[%s] {", prefix, decl.Name, strings.Join(decl.TypeParams, ", ")))
		} else {
			indentWrite(b, indent, fmt.Sprintf("%sstruct %s {", prefix, decl.Name))
		}
		for _, f := range decl.Fields {
			indentWrite(b, indent+1, fmt.Sprintf("%s: %s", f.Name, f.Type))
		}
		indentWrite(b, indent, "}")
	case *ast.InterfaceDecl:
		prefix := ""
		if decl.Public {
			prefix = "pub "
		}
		indentWrite(b, indent, fmt.Sprintf("%sinterface %s {", prefix, decl.Name))
		for _, m := range decl.Methods {
			params := formatParams(m.Params)
			if m.Return == ast.TypeVoid {
				indentWrite(b, indent+1, fmt.Sprintf("fn %s(%s)", m.Name, params))
			} else {
				indentWrite(b, indent+1, fmt.Sprintf("fn %s(%s): %s", m.Name, params, m.Return))
			}
		}
		indentWrite(b, indent, "}")
	case *ast.ImplDecl:
		indentWrite(b, indent, fmt.Sprintf("impl %s: %s", decl.StructType, decl.InterfaceName))
	case *ast.EnumDecl:
		prefix := ""
		if decl.Public {
			prefix = "pub "
		}
		vParts := make([]string, 0, len(decl.Variants))
		for _, v := range decl.Variants {
			if pts := decl.VariantPayloads[v]; len(pts) > 0 {
				ts := make([]string, 0, len(pts))
				for _, pt := range pts {
					ts = append(ts, string(pt))
				}
				vParts = append(vParts, fmt.Sprintf("%s(%s)", v, strings.Join(ts, ", ")))
			} else {
				vParts = append(vParts, v)
			}
		}
		indentWrite(b, indent, fmt.Sprintf("%senum %s { %s }", prefix, decl.Name, strings.Join(vParts, ", ")))
	case *ast.FuncDecl:
		head := "fn " + decl.Name
		if decl.IsAsync {
			head = "async " + head
		}
		if decl.IsExtern {
			abi := decl.ExternABI
			if abi == "" {
				abi = "C"
			}
			head = fmt.Sprintf("extern %q %s", abi, head)
		}
		if decl.Public {
			head = "pub " + head
		}
		if len(decl.TypeParams) > 0 {
			head += "[" + strings.Join(decl.TypeParams, ", ") + "]"
		}
		head += "(" + formatParams(decl.Params) + ")"
		head += ": " + string(decl.ReturnType)
		if decl.IsExtern || decl.Body == nil {
			indentWrite(b, indent, head)
			return nil
		}
		indentWrite(b, indent, head+" {")
		for _, st := range decl.Body.Stmts {
			if err := writeStmt(b, st, indent+1); err != nil {
				return err
			}
		}
		indentWrite(b, indent, "}")
	case *ast.GlobalLetDecl:
		rhs, err := formatExpr(decl.Init)
		if err != nil {
			return err
		}
		kw := "let"
		if decl.IsConst {
			kw = "const"
		}
		if decl.Public {
			kw = "pub " + kw
		}
		if decl.Type == ast.TypeInvalid {
			indentWrite(b, indent, fmt.Sprintf("%s %s = %s", kw, decl.Name, rhs))
		} else {
			indentWrite(b, indent, fmt.Sprintf("%s %s: %s = %s", kw, decl.Name, decl.Type, rhs))
		}
	default:
		return fmt.Errorf("formatter: unsupported declaration")
	}
	return nil
}

func writeStmt(b *strings.Builder, s ast.Stmt, indent int) error {
	switch st := s.(type) {
	case *ast.LetStmt:
		rhs, err := formatExpr(st.Init)
		if err != nil {
			return err
		}
		kw := "let"
		if st.IsConst {
			kw = "const"
		}
		if st.Type == ast.TypeInvalid {
			indentWrite(b, indent, fmt.Sprintf("%s %s = %s", kw, st.Name, rhs))
		} else {
			indentWrite(b, indent, fmt.Sprintf("%s %s: %s = %s", kw, st.Name, st.Type, rhs))
		}
	case *ast.AssignStmt:
		rhs, err := formatExpr(st.Value)
		if err != nil {
			return err
		}
		target, err := formatAssignTarget(st.Target)
		if err != nil {
			return err
		}
		if st.Op != "" {
			indentWrite(b, indent, fmt.Sprintf("%s %s= %s", target, st.Op, rhs))
		} else {
			indentWrite(b, indent, fmt.Sprintf("%s = %s", target, rhs))
		}
	case *ast.ExprStmt:
		e, err := formatExpr(st.Expr)
		if err != nil {
			return err
		}
		indentWrite(b, indent, e)
	case *ast.ReturnStmt:
		if st.Value == nil {
			indentWrite(b, indent, "return")
		} else {
			e, err := formatExpr(st.Value)
			if err != nil {
				return err
			}
			indentWrite(b, indent, "return "+e)
		}
	case *ast.IfStmt:
		cond, err := formatExpr(st.Cond)
		if err != nil {
			return err
		}
		indentWrite(b, indent, "if "+cond+" {")
		for _, x := range st.Then.Stmts {
			if err := writeStmt(b, x, indent+1); err != nil {
				return err
			}
		}
		if st.Else == nil {
			indentWrite(b, indent, "}")
			return nil
		}
		indentWrite(b, indent, "} else {")
		for _, x := range st.Else.Stmts {
			if err := writeStmt(b, x, indent+1); err != nil {
				return err
			}
		}
		indentWrite(b, indent, "}")
	case *ast.WhileStmt:
		cond, err := formatExpr(st.Cond)
		if err != nil {
			return err
		}
		indentWrite(b, indent, "while "+cond+" {")
		for _, x := range st.Body.Stmts {
			if err := writeStmt(b, x, indent+1); err != nil {
				return err
			}
		}
		indentWrite(b, indent, "}")
	case *ast.ForInStmt:
		var head string
		if st.RangeStart != nil {
			s, err := formatExpr(st.RangeStart)
			if err != nil {
				return err
			}
			e, err := formatExpr(st.RangeEnd)
			if err != nil {
				return err
			}
			head = fmt.Sprintf("for %s in %s..%s {", st.ItemName, s, e)
		} else {
			it, err := formatExpr(st.Iterable)
			if err != nil {
				return err
			}
			head = fmt.Sprintf("for %s in %s {", st.ItemName, it)
		}
		indentWrite(b, indent, head)
		for _, x := range st.Body.Stmts {
			if err := writeStmt(b, x, indent+1); err != nil {
				return err
			}
		}
		indentWrite(b, indent, "}")
	case *ast.BreakStmt:
		indentWrite(b, indent, "break")
	case *ast.ContinueStmt:
		indentWrite(b, indent, "continue")
	case *ast.MatchStmt:
		subject, err := formatExpr(st.Subject)
		if err != nil {
			return err
		}
		indentWrite(b, indent, "match "+subject+" {")
		for _, arm := range st.Arms {
			head := arm.Variant
			if len(arm.Bindings) > 0 {
				head += "(" + strings.Join(arm.Bindings, ", ") + ")"
			}
			if arm.Guard != nil {
				g, err := formatExpr(arm.Guard)
				if err != nil {
					return err
				}
				head += " if " + g
			}
			indentWrite(b, indent+1, head+": {")
			for _, x := range arm.Body.Stmts {
				if err := writeStmt(b, x, indent+2); err != nil {
					return err
				}
			}
			indentWrite(b, indent+1, "}")
		}
		indentWrite(b, indent, "}")
	default:
		return fmt.Errorf("formatter: unsupported statement")
	}
	return nil
}

func formatExpr(e ast.Expr) (string, error) {
	switch ex := e.(type) {
	case *ast.IdentExpr:
		return ex.Name, nil
	case *ast.IntExpr:
		return fmt.Sprintf("%d", ex.Value), nil
	case *ast.FloatExpr:
		return fmt.Sprintf("%g", ex.Value), nil
	case *ast.BoolExpr:
		if ex.Value {
			return "true", nil
		}
		return "false", nil
	case *ast.StringExpr:
		return quote(ex.Value), nil
	case *ast.NilExpr:
		return "nil", nil
	case *ast.UnaryExpr:
		r, err := formatExpr(ex.Right)
		if err != nil {
			return "", err
		}
		return ex.Op + r, nil
	case *ast.BinaryExpr:
		l, err := formatExpr(ex.Left)
		if err != nil {
			return "", err
		}
		r, err := formatExpr(ex.Right)
		if err != nil {
			return "", err
		}
		return "(" + l + " " + ex.Op + " " + r + ")", nil
	case *ast.CallExpr:
		args := make([]string, 0, len(ex.Args))
		for i, a := range ex.Args {
			s, err := formatExpr(a)
			if err != nil {
				return "", err
			}
			if i < len(ex.ArgNames) && ex.ArgNames[i] != "" {
				s = ex.ArgNames[i] + ": " + s
			}
			args = append(args, s)
		}
		if ex.Callee != "" {
			return ex.Callee + "(" + strings.Join(args, ", ") + ")", nil
		}
		if ex.CalleeExpr != nil {
			callee, err := formatExpr(ex.CalleeExpr)
			if err != nil {
				return "", err
			}
			return callee + "(" + strings.Join(args, ", ") + ")", nil
		}
		if ex.Receiver != nil {
			recv, err := formatExpr(ex.Receiver)
			if err != nil {
				return "", err
			}
			return recv + "." + ex.Method + "(" + strings.Join(args, ", ") + ")", nil
		}
		return "", fmt.Errorf("formatter: unresolved call expression")
	case *ast.FieldAccessExpr:
		base, err := formatExpr(ex.Object)
		if err != nil {
			return "", err
		}
		return base + "." + ex.Field, nil
	case *ast.StructLitExpr:
		fields := append([]ast.StructLitField{}, ex.Fields...)
		sort.SliceStable(fields, func(i, j int) bool { return fields[i].Name < fields[j].Name })
		parts := make([]string, 0, len(fields))
		for _, f := range fields {
			v, err := formatExpr(f.Value)
			if err != nil {
				return "", err
			}
			parts = append(parts, fmt.Sprintf("%s: %s", f.Name, v))
		}
		return fmt.Sprintf("%s { %s }", ex.TypeName, strings.Join(parts, ", ")), nil
	case *ast.ArrayLitExpr:
		parts := make([]string, 0, len(ex.Elements))
		for _, el := range ex.Elements {
			s, err := formatExpr(el)
			if err != nil {
				return "", err
			}
			parts = append(parts, s)
		}
		return "[" + strings.Join(parts, ", ") + "]", nil
	case *ast.MapLitExpr:
		if len(ex.Entries) == 0 {
			return fmt.Sprintf("Map[%s, %s]{}", ex.KeyType, ex.ValueType), nil
		}
		parts := make([]string, 0, len(ex.Entries))
		for _, entry := range ex.Entries {
			k, err := formatExpr(entry.Key)
			if err != nil {
				return "", err
			}
			v, err := formatExpr(entry.Value)
			if err != nil {
				return "", err
			}
			parts = append(parts, k+": "+v)
		}
		return fmt.Sprintf("Map[%s, %s] { %s }", ex.KeyType, ex.ValueType, strings.Join(parts, ", ")), nil
	case *ast.IndexExpr:
		target, err := formatExpr(ex.Target)
		if err != nil {
			return "", err
		}
		idx, err := formatExpr(ex.Index)
		if err != nil {
			return "", err
		}
		return target + "[" + idx + "]", nil
	case *ast.SliceExpr:
		target, err := formatExpr(ex.Target)
		if err != nil {
			return "", err
		}
		startStr := ""
		if ex.Start != nil {
			startStr, err = formatExpr(ex.Start)
			if err != nil {
				return "", err
			}
		}
		endStr := ""
		if ex.End != nil {
			endStr, err = formatExpr(ex.End)
			if err != nil {
				return "", err
			}
		}
		return fmt.Sprintf("%s[%s..%s]", target, startStr, endStr), nil
	case *ast.TryExpr:
		inner, err := formatExpr(ex.Expr)
		if err != nil {
			return "", err
		}
		return inner + "?", nil
	case *ast.AwaitExpr:
		inner, err := formatExpr(ex.Expr)
		if err != nil {
			return "", err
		}
		return "await " + inner, nil
	case *ast.FuncLitExpr:
		params := make([]string, 0, len(ex.Params))
		for _, p := range ex.Params {
			params = append(params, fmt.Sprintf("%s: %s", p.Name, p.Type))
		}
		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("fn(%s): %s {\n", strings.Join(params, ", "), ex.ReturnType))
		for _, st := range ex.Body.Stmts {
			if err := writeStmt(&sb, st, 1); err != nil {
				return "", err
			}
		}
		sb.WriteString("}")
		return sb.String(), nil
	case *ast.MatchExpr:
		subject, err := formatExpr(ex.Subject)
		if err != nil {
			return "", err
		}
		parts := make([]string, 0, len(ex.Arms))
		for _, arm := range ex.Arms {
			head := arm.Variant
			if len(arm.Bindings) > 0 {
				head += "(" + strings.Join(arm.Bindings, ", ") + ")"
			}
			if arm.Guard != nil {
				g, err := formatExpr(arm.Guard)
				if err != nil {
					return "", err
				}
				head += " if " + g
			}
			v, err := formatExpr(arm.Value)
			if err != nil {
				return "", err
			}
			parts = append(parts, fmt.Sprintf("%s: %s", head, v))
		}
		return fmt.Sprintf("match %s { %s }", subject, strings.Join(parts, ", ")), nil
	default:
		return "", fmt.Errorf("formatter: unsupported expression")
	}
}

func formatAssignTarget(e ast.Expr) (string, error) {
	switch ex := e.(type) {
	case *ast.IdentExpr:
		return ex.Name, nil
	case *ast.FieldAccessExpr, *ast.IndexExpr:
		return formatExpr(ex)
	default:
		return "", fmt.Errorf("formatter: invalid assignment target")
	}
}

func formatParams(params []ast.Param) string {
	out := make([]string, 0, len(params))
	for _, p := range params {
		entry := fmt.Sprintf("%s: %s", p.Name, p.Type)
		if p.Default != nil {
			if defStr, err := formatExpr(p.Default); err == nil {
				entry += " = " + defStr
			}
		}
		out = append(out, entry)
	}
	return strings.Join(out, ", ")
}

func indentWrite(b *strings.Builder, indent int, s string) {
	for i := 0; i < indent; i++ {
		b.WriteString("    ")
	}
	b.WriteString(s)
	b.WriteString("\n")
}

func quote(s string) string {
	var b strings.Builder
	b.WriteString(`"`)
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteString(`"`)
	return b.String()
}
