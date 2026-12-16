package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"baziclang/internal/ast"
	"baziclang/internal/diag"
	"baziclang/internal/lexer"
	"baziclang/internal/parser"
)

type DiagnosticJSON struct {
	Code     string `json:"code"`
	Severity string `json:"severity"`
	Kind     string `json:"kind"`
	Message  string `json:"message"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Col      int    `json:"col"`
	EndLine  int    `json:"end_line"`
	EndCol   int    `json:"end_col"`
	Snippet  string `json:"snippet,omitempty"`
}

type CheckBuildJSONResult struct {
	OK          bool             `json:"ok"`
	DurationMs  int64            `json:"duration_ms"`
	Out         string           `json:"out,omitempty"`
	Diagnostics []DiagnosticJSON `json:"diagnostics"`
}

type AstNodeJSON struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Name    string `json:"name"`
	File    string `json:"file"`
	Line    int    `json:"line"`
	Col     int    `json:"col"`
	EndLine int    `json:"end_line"`
	EndCol  int    `json:"end_col"`
	Snippet string `json:"snippet,omitempty"`
}

type AstMapResult struct {
	OK    bool          `json:"ok"`
	File  string        `json:"file"`
	Nodes []AstNodeJSON `json:"nodes"`
	Error string        `json:"error,omitempty"`
}

var reDiagArrow = regexp.MustCompile(`-->\s+(.+):(\d+):(\d+)`)

func diagnosticCodeForKind(kind string) string {
	k := strings.ToLower(strings.TrimSpace(kind))
	switch {
	case strings.Contains(k, "lex"):
		return "E_LEX"
	case strings.Contains(k, "parse"), strings.Contains(k, "syntax"):
		return "E_PARSE"
	case strings.Contains(k, "type"):
		return "E_TYPE"
	case strings.Contains(k, "import"), strings.Contains(k, "package"):
		return "E_IMPORT"
	default:
		return "E_COMPILE"
	}
}

func readSourceLine(filePath string, line int) string {
	if filePath == "" || line <= 0 {
		return ""
	}
	data, err := os.ReadFile(filePath)
	if err != nil {
		return ""
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	if line > len(lines) {
		return ""
	}
	return lines[line-1]
}

func buildDiagnosticsJSON(err error, fallbackFile string) []DiagnosticJSON {
	if err == nil {
		return []DiagnosticJSON{}
	}
	if derr, ok := diag.Extract(err); ok {
		file := derr.Span.Start.File
		if file == "" {
			if m := reDiagArrow.FindStringSubmatch(err.Error()); len(m) == 4 {
				file = m[1]
			} else {
				file = fallbackFile
			}
		}
		d := DiagnosticJSON{
			Code:     diagnosticCodeForKind(derr.Kind),
			Severity: "error",
			Kind:     derr.Kind,
			Message:  derr.Message,
			File:     file,
			Line:     derr.Span.Start.Line,
			Col:      derr.Span.Start.Col,
			EndLine:  derr.Span.End.Line,
			EndCol:   derr.Span.End.Col,
			Snippet:  readSourceLine(file, derr.Span.Start.Line),
		}
		if d.EndLine == 0 {
			d.EndLine = d.Line
		}
		if d.EndCol == 0 {
			d.EndCol = d.Col
		}
		return []DiagnosticJSON{d}
	}
	raw := err.Error()
	d := DiagnosticJSON{
		Code:     "E_COMPILE",
		Severity: "error",
		Kind:     "compile error",
		Message:  strings.Split(raw, "\n")[0],
		File:     fallbackFile,
	}
	if m := reDiagArrow.FindStringSubmatch(raw); len(m) == 4 {
		d.File = m[1]
		d.Line, _ = strconv.Atoi(m[2])
		d.Col, _ = strconv.Atoi(m[3])
		d.EndLine = d.Line
		d.EndCol = d.Col
		d.Snippet = readSourceLine(d.File, d.Line)
	}
	return []DiagnosticJSON{d}
}

func writeJSONStdout(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func astMapCmd(binaryName string, args []string) int {
	args = normalizeArgs(args, map[string]bool{"--json": false})
	fs := flag.NewFlagSet("ast-map", flag.ContinueOnError)
	asJSON := fs.Bool("json", true, "emit JSON output")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	input, err := defaultInputIfMissing(fs.NArg(), fs.Arg(0))
	if err != nil {
		fmt.Fprintf(os.Stderr, "usage: %s ast-map [--json] <file.bz>\n", binaryName)
		return 1
	}
	absPath, err := filepath.Abs(input)
	if err != nil {
		absPath = input
	}
	raw, err := os.ReadFile(absPath)
	if err != nil {
		if *asJSON {
			writeJSONStdout(AstMapResult{OK: false, File: absPath, Nodes: []AstNodeJSON{}, Error: err.Error()})
			return 1
		}
		return die(err.Error())
	}
	src := string(raw)
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	tokens, err := lexer.New(src).Tokenize()
	if err != nil {
		if *asJSON {
			writeJSONStdout(AstMapResult{OK: false, File: absPath, Nodes: []AstNodeJSON{}, Error: err.Error()})
			return 1
		}
		return die(err.Error())
	}
	prog, err := parser.New(tokens).ParseProgram()
	if err != nil {
		if *asJSON {
			writeJSONStdout(AstMapResult{OK: false, File: absPath, Nodes: []AstNodeJSON{}, Error: err.Error()})
			return 1
		}
		return die(err.Error())
	}

	baseFile := filepath.Base(absPath)
	nodes := make([]AstNodeJSON, 0, 32)
	addNode := func(kind, name string, sp ast.Node) {
		span := sp.Span()
		if span.Start.Line <= 0 {
			return
		}
		snip := ""
		if span.Start.Line <= len(lines) {
			snip = strings.TrimSpace(lines[span.Start.Line-1])
		}
		id := fmt.Sprintf("%s:%d:%d:%s", baseFile, span.Start.Line, span.Start.Col, name)
		nodes = append(nodes, AstNodeJSON{
			ID:      id,
			Kind:    kind,
			Name:    name,
			File:    absPath,
			Line:    span.Start.Line,
			Col:     span.Start.Col,
			EndLine: span.End.Line,
			EndCol:  span.End.Col,
			Snippet: snip,
		})
	}

	var walkExpr func(e ast.Expr)
	var walkStmt func(s ast.Stmt)
	var walkBlock func(b *ast.BlockStmt)

	walkExpr = func(e ast.Expr) {
		if e == nil {
			return
		}
		switch ex := e.(type) {
		case *ast.CallExpr:
			if strings.HasPrefix(ex.Callee, "bz_") && isStudioInspectableUICall(ex.Callee) {
				addNode("ui_component", ex.Callee, ex)
			} else if strings.HasPrefix(ex.Callee, "webapp_") {
				addNode("webapp_route", ex.Callee, ex)
			}
			for _, a := range ex.Args {
				walkExpr(a)
			}
		case *ast.BinaryExpr:
			walkExpr(ex.Left)
			walkExpr(ex.Right)
		case *ast.UnaryExpr:
			walkExpr(ex.Right)
		case *ast.FieldAccessExpr:
			walkExpr(ex.Object)
		case *ast.IndexExpr:
			walkExpr(ex.Target)
			walkExpr(ex.Index)
		case *ast.ArrayLitExpr:
			for _, el := range ex.Elements {
				walkExpr(el)
			}
		case *ast.MapLitExpr:
			for _, ent := range ex.Entries {
				walkExpr(ent.Key)
				walkExpr(ent.Value)
			}
		case *ast.StructLitExpr:
			for _, f := range ex.Fields {
				walkExpr(f.Value)
			}
		case *ast.FuncLitExpr:
			walkBlock(ex.Body)
		case *ast.MatchExpr:
			walkExpr(ex.Subject)
			for _, arm := range ex.Arms {
				walkExpr(arm.Guard)
				walkExpr(arm.Value)
			}
		}
	}

	walkStmt = func(s ast.Stmt) {
		if s == nil {
			return
		}
		switch st := s.(type) {
		case *ast.LetStmt:
			walkExpr(st.Init)
		case *ast.AssignStmt:
			walkExpr(st.Target)
			walkExpr(st.Value)
		case *ast.ExprStmt:
			walkExpr(st.Expr)
		case *ast.ReturnStmt:
			walkExpr(st.Value)
		case *ast.IfStmt:
			walkExpr(st.Cond)
			walkBlock(st.Then)
			walkBlock(st.Else)
		case *ast.WhileStmt:
			walkExpr(st.Cond)
			walkBlock(st.Body)
		case *ast.MatchStmt:
			walkExpr(st.Subject)
			for _, arm := range st.Arms {
				walkExpr(arm.Guard)
				walkBlock(arm.Body)
			}
		}
	}

	walkBlock = func(b *ast.BlockStmt) {
		if b == nil {
			return
		}
		for _, st := range b.Stmts {
			walkStmt(st)
		}
	}

	for _, d := range prog.Decls {
		switch decl := d.(type) {
		case *ast.FuncDecl:
			addNode("function", decl.Name, decl)
			walkBlock(decl.Body)
		case *ast.StructDecl:
			addNode("struct", decl.Name, decl)
		case *ast.EnumDecl:
			addNode("enum", decl.Name, decl)
		case *ast.GlobalLetDecl:
			addNode("global", decl.Name, decl)
			walkExpr(decl.Init)
		}
	}

	if *asJSON {
		writeJSONStdout(AstMapResult{OK: true, File: absPath, Nodes: nodes})
		return 0
	}
	for _, n := range nodes {
		fmt.Printf("%s [%s] %s (%d:%d)\n", n.ID, n.Kind, n.Name, n.Line, n.Col)
	}
	return 0
}

func isStudioInspectableUICall(name string) bool {
	switch name {
	case "bz_el", "bz_no_children", "bz_text", "bz_raw", "bz_fragment", "bz_empty",
		"bz_when", "bz_with_attr", "bz_with_id", "bz_with_key", "bz_with_ast",
		"bz_on_click", "bz_on_input", "bz_on_submit",
		"bz_escape_html", "bz_is_void_tag", "bz_default_css":
		return false
	}
	return strings.HasPrefix(name, "bz_")
}
