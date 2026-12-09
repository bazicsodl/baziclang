package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"baziclang/internal/bazfmt"
	"baziclang/internal/diag"
	"baziclang/internal/docgen"
	"baziclang/internal/langsurface"
	"baziclang/internal/lexer"
	"baziclang/internal/parser"
	"baziclang/internal/sema"
)

type request struct {
	Jsonrpc string           `json:"jsonrpc"`
	ID      *json.RawMessage `json:"id,omitempty"`
	Method  string           `json:"method"`
	Params  json.RawMessage  `json:"params,omitempty"`
}

type response struct {
	Jsonrpc string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *respError      `json:"error,omitempty"`
}

type respError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type docState struct {
	Text    string
	Symbols map[string]position
}

type position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

type lspRange struct {
	Start position `json:"start"`
	End   position `json:"end"`
}

type diagnostic struct {
	Range    lspRange `json:"range"`
	Severity int      `json:"severity"`
	Message  string   `json:"message"`
	Source   string   `json:"source"`
}

type codeAction struct {
	Title       string         `json:"title"`
	Kind        string         `json:"kind,omitempty"`
	Diagnostics []diagnostic   `json:"diagnostics,omitempty"`
	Edit        *workspaceEdit `json:"edit,omitempty"`
	IsPreferred bool           `json:"isPreferred,omitempty"`
}

type codeActionParams struct {
	TextDocument struct {
		URI string `json:"uri"`
	} `json:"textDocument"`
	Range   lspRange `json:"range"`
	Context struct {
		Diagnostics []diagnostic `json:"diagnostics"`
	} `json:"context"`
}

type documentFormattingParams struct {
	TextDocument struct {
		URI string `json:"uri"`
	} `json:"textDocument"`
}

type publishDiagnosticsParams struct {
	URI         string       `json:"uri"`
	Diagnostics []diagnostic `json:"diagnostics"`
}

type completionItem struct {
	Label string `json:"label"`
	Kind  int    `json:"kind"`
}

type location struct {
	URI   string   `json:"uri"`
	Range lspRange `json:"range"`
}

type textEdit struct {
	Range   lspRange `json:"range"`
	NewText string   `json:"newText"`
}

type workspaceEdit struct {
	Changes map[string][]textEdit `json:"changes"`
}

type docSymbol struct {
	Name           string   `json:"name"`
	Kind           int      `json:"kind"`
	Range          lspRange `json:"range"`
	SelectionRange lspRange `json:"selectionRange"`
}

type hover struct {
	Contents string `json:"contents"`
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	docs := map[string]*docState{}
	shutdown := false
	for {
		msg, err := readMessage(reader)
		if err == io.EOF {
			return
		}
		if err != nil {
			continue
		}
		var req request
		if err := json.Unmarshal(msg, &req); err != nil {
			continue
		}
		switch req.Method {
		case "initialize":
			result := map[string]any{
				"capabilities": map[string]any{
					"textDocumentSync": 1,
					"completionProvider": map[string]any{
						"resolveProvider": false,
					},
					"definitionProvider":         true,
					"renameProvider":             true,
					"documentSymbolProvider":     true,
					"hoverProvider":              true,
					"codeActionProvider":         true,
					"documentFormattingProvider": true,
				},
			}
			writeResponse(req.ID, result)
		case "shutdown":
			shutdown = true
			writeResponse(req.ID, nil)
		case "exit":
			if shutdown {
				os.Exit(0)
			}
			os.Exit(1)
		case "textDocument/didOpen":
			var params struct {
				TextDocument struct {
					URI  string `json:"uri"`
					Text string `json:"text"`
				} `json:"textDocument"`
			}
			_ = json.Unmarshal(req.Params, &params)
			docs[params.TextDocument.URI] = &docState{
				Text:    params.TextDocument.Text,
				Symbols: indexSymbols(params.TextDocument.Text),
			}
			publishDiagnostics(params.TextDocument.URI, params.TextDocument.Text)
		case "textDocument/didChange":
			var params struct {
				TextDocument struct {
					URI string `json:"uri"`
				} `json:"textDocument"`
				ContentChanges []struct {
					Text string `json:"text"`
				} `json:"contentChanges"`
			}
			_ = json.Unmarshal(req.Params, &params)
			if len(params.ContentChanges) == 0 {
				continue
			}
			text := params.ContentChanges[len(params.ContentChanges)-1].Text
			docs[params.TextDocument.URI] = &docState{
				Text:    text,
				Symbols: indexSymbols(text),
			}
			publishDiagnostics(params.TextDocument.URI, text)
		case "textDocument/didSave":
			var params struct {
				TextDocument struct {
					URI string `json:"uri"`
				} `json:"textDocument"`
				Text string `json:"text"`
			}
			_ = json.Unmarshal(req.Params, &params)
			state := docs[params.TextDocument.URI]
			if state != nil {
				publishDiagnostics(params.TextDocument.URI, state.Text)
			}
		case "textDocument/completion":
			writeResponse(req.ID, completionItemsWithWorkspace(docs))
		case "textDocument/definition":
			var params struct {
				TextDocument struct {
					URI string `json:"uri"`
				} `json:"textDocument"`
				Position position `json:"position"`
			}
			_ = json.Unmarshal(req.Params, &params)
			state := docs[params.TextDocument.URI]
			if state == nil {
				writeResponse(req.ID, []location{})
				continue
			}
			word := wordAt(state.Text, params.Position)
			if word == "" {
				writeResponse(req.ID, []location{})
				continue
			}
			locs := findDefinitions(params.TextDocument.URI, word, docs)
			writeResponse(req.ID, locs)
		case "textDocument/rename":
			var params struct {
				TextDocument struct {
					URI string `json:"uri"`
				} `json:"textDocument"`
				Position position `json:"position"`
				NewName  string   `json:"newName"`
			}
			_ = json.Unmarshal(req.Params, &params)
			state := docs[params.TextDocument.URI]
			if state == nil {
				writeResponse(req.ID, workspaceEdit{Changes: map[string][]textEdit{}})
				continue
			}
			word := wordAt(state.Text, params.Position)
			if word == "" {
				writeResponse(req.ID, workspaceEdit{Changes: map[string][]textEdit{}})
				continue
			}
			edits := findWordEdits(state.Text, word, params.NewName)
			writeResponse(req.ID, workspaceEdit{Changes: map[string][]textEdit{
				params.TextDocument.URI: edits,
			}})
		case "textDocument/documentSymbol":
			var params struct {
				TextDocument struct {
					URI string `json:"uri"`
				} `json:"textDocument"`
			}
			_ = json.Unmarshal(req.Params, &params)
			state := docs[params.TextDocument.URI]
			if state == nil {
				writeResponse(req.ID, []docSymbol{})
				continue
			}
			symbols := indexDocSymbols(state.Text)
			writeResponse(req.ID, symbols)
		case "textDocument/hover":
			var params struct {
				TextDocument struct {
					URI string `json:"uri"`
				} `json:"textDocument"`
				Position position `json:"position"`
			}
			_ = json.Unmarshal(req.Params, &params)
			state := docs[params.TextDocument.URI]
			if state == nil {
				writeResponse(req.ID, hover{Contents: ""})
				continue
			}
			word := wordAt(state.Text, params.Position)
			if word == "" {
				writeResponse(req.ID, hover{Contents: ""})
				continue
			}
			msg := hoverForWorkspace(params.TextDocument.URI, word, docs)
			writeResponse(req.ID, hover{Contents: msg})
		case "textDocument/formatting":
			var params documentFormattingParams
			_ = json.Unmarshal(req.Params, &params)
			state := docs[params.TextDocument.URI]
			if state == nil {
				writeResponse(req.ID, []textEdit{})
				continue
			}
			edits := formatEdits(state.Text)
			writeResponse(req.ID, edits)
		case "textDocument/codeAction":
			var params codeActionParams
			_ = json.Unmarshal(req.Params, &params)
			state := docs[params.TextDocument.URI]
			if state == nil {
				writeResponse(req.ID, []codeAction{})
				continue
			}
			actions := codeActionsFor(params.TextDocument.URI, state.Text, params.Context.Diagnostics)
			writeResponse(req.ID, actions)
		default:
			if req.ID != nil {
				writeResponse(req.ID, nil)
			}
		}
	}
}

func readMessage(r *bufio.Reader) ([]byte, error) {
	var length int
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		line = strings.TrimSpace(line)
		if line == "" {
			break
		}
		if strings.HasPrefix(line, "Content-Length:") {
			val := strings.TrimSpace(strings.TrimPrefix(line, "Content-Length:"))
			n, err := strconv.Atoi(val)
			if err != nil {
				return nil, err
			}
			length = n
		}
	}
	if length == 0 {
		return nil, fmt.Errorf("missing Content-Length")
	}
	buf := make([]byte, length)
	_, err := io.ReadFull(r, buf)
	return buf, err
}

func writeResponse(id *json.RawMessage, result any) {
	if id == nil {
		return
	}
	resp := response{
		Jsonrpc: "2.0",
		ID:      *id,
		Result:  result,
	}
	writeMessage(resp)
}

func writeMessage(v any) {
	data, _ := json.Marshal(v)
	fmt.Fprintf(os.Stdout, "Content-Length: %d\r\n\r\n", len(data))
	_, _ = os.Stdout.Write(data)
}

func publishDiagnostics(uri, text string) {
	diags := []diagnostic{}
	if err := checkText(uri, text); err != nil {
		rng := diagnosticRange(err)
		diags = append(diags, diagnostic{
			Range:    rng,
			Severity: 1,
			Message:  err.Error(),
			Source:   "bazic",
		})
	}
	params := publishDiagnosticsParams{
		URI:         uri,
		Diagnostics: diags,
	}
	notify("textDocument/publishDiagnostics", params)
}

func notify(method string, params any) {
	msg := map[string]any{
		"jsonrpc": "2.0",
		"method":  method,
		"params":  params,
	}
	writeMessage(msg)
}

func checkText(uri, text string) error {
	tokens, err := lexer.New(text).Tokenize()
	if err != nil {
		return err
	}
	prog, err := parser.New(tokens).ParseProgram()
	if err != nil {
		return err
	}
	if err := sema.New().Check(prog); err != nil {
		return err
	}
	_ = uri
	return nil
}

func diagnosticRange(err error) lspRange {
	derr, ok := diag.Extract(err)
	if !ok || derr.Span.IsZero() {
		return lspRange{}
	}
	start := position{
		Line:      max(0, derr.Span.Start.Line-1),
		Character: max(0, derr.Span.Start.Col-1),
	}
	end := position{
		Line:      max(0, derr.Span.End.Line-1),
		Character: max(0, derr.Span.End.Col-1),
	}
	if end.Line < start.Line || (end.Line == start.Line && end.Character < start.Character) {
		end = start
	}
	return lspRange{Start: start, End: end}
}

func wordAt(text string, pos position) string {
	return langsurface.WordAt(text, langsurface.LineCol{Line: pos.Line, Character: pos.Character})
}

func indexSymbols(text string) map[string]position {
	out := map[string]position{}
	add := func(name string, idx int) {
		if _, ok := out[name]; ok {
			return
		}
		line, col := indexToLineCol(text, idx)
		out[name] = position{Line: line, Character: col}
	}
	for _, sym := range langsurface.FindDeclSymbols(text) {
		add(sym.Name, sym.Start)
	}
	return out
}

func indexDocSymbols(text string) []docSymbol {
	decls := langsurface.FindDeclSymbols(text)
	out := make([]docSymbol, 0, len(decls))
	for _, sym := range decls {
		startLine, startCol := indexToLineCol(text, sym.Start)
		endLine, endCol := indexToLineCol(text, sym.End)
		rng := lspRange{
			Start: position{Line: startLine, Character: startCol},
			End:   position{Line: endLine, Character: endCol},
		}
		out = append(out, docSymbol{
			Name:           sym.Name,
			Kind:           sym.Kind.LSPCompletionOrSymbolKind(),
			Range:          rng,
			SelectionRange: rng,
		})
	}
	return out
}

func hoverFor(word string) string {
	if spec, ok := langsurface.LookupSurfaceSymbol(word); ok {
		return spec.Hover
	}
	return ""
}

func completionItemsForSurface() []completionItem {
	items := make([]completionItem, 0, len(langsurface.SurfaceSymbols()))
	for _, spec := range langsurface.SurfaceSymbols() {
		items = append(items, completionItem{Label: spec.Name, Kind: spec.CompletionKind})
	}
	return items
}

func indexToLineCol(text string, idx int) (int, int) {
	line, col := 0, 0
	for i, r := range text {
		if i >= idx {
			break
		}
		if r == '\n' {
			line++
			col = 0
		} else {
			col++
		}
	}
	return line, col
}

func codeActionsFor(uri string, text string, diags []diagnostic) []codeAction {
	actions := []codeAction{}
	for _, d := range diags {
		actions = append(actions, quickFixesFor(uri, text, d)...)
	}
	if formatted := formatEdits(text); len(formatted) > 0 {
		actions = append(actions, codeAction{
			Title: "Bazic: Format document",
			Kind:  "source.format",
			Edit:  &workspaceEdit{Changes: map[string][]textEdit{uri: formatted}},
		})
	}
	return actions
}

func quickFixesFor(uri string, text string, d diagnostic) []codeAction {
	line := d.Range.Start.Line
	actions := []codeAction{}
	for _, rule := range langsurface.MatchingQuickFixRules(d.Message) {
		edit, ok := applyQuickFixRule(rule, text, line)
		if !ok {
			continue
		}
		actions = append(actions, codeAction{
			Title:       rule.Title,
			Kind:        "quickfix",
			Diagnostics: []diagnostic{d},
			Edit:        &workspaceEdit{Changes: map[string][]textEdit{uri: {edit}}},
			IsPreferred: rule.Preferred,
		})
	}
	return actions
}

func applyQuickFixRule(rule langsurface.QuickFixRule, text string, line int) (textEdit, bool) {
	switch rule.Op {
	case langsurface.QuickFixInsertLineEnd:
		return insertAtLineEnd(text, line, rule.Arg)
	case langsurface.QuickFixDoubleOperator:
		return doubleOperatorOnLine(text, line, rule.Arg)
	case langsurface.QuickFixEscapeBackslashes:
		return escapeBackslashesOnLine(text, line)
	default:
		return textEdit{}, false
	}
}

func insertAtLineEnd(text string, line int, insert string) (textEdit, bool) {
	lines := strings.Split(text, "\n")
	if line < 0 || line >= len(lines) {
		return textEdit{}, false
	}
	raw := lines[line]
	trimmed := strings.TrimSpace(raw)
	if strings.HasSuffix(trimmed, insert) {
		return textEdit{}, false
	}
	pos := position{Line: line, Character: len(raw)}
	return textEdit{
		Range:   lspRange{Start: pos, End: pos},
		NewText: insert,
	}, true
}

func escapeBackslashesOnLine(text string, line int) (textEdit, bool) {
	lines := strings.Split(text, "\n")
	if line < 0 || line >= len(lines) {
		return textEdit{}, false
	}
	raw := lines[line]
	first := strings.Index(raw, "\"")
	last := strings.LastIndex(raw, "\"")
	if first == -1 || last <= first {
		return textEdit{}, false
	}
	before := raw[:first+1]
	body := raw[first+1 : last]
	after := raw[last:]
	if !strings.Contains(body, "\\") {
		return textEdit{}, false
	}
	body = strings.ReplaceAll(body, "\\", "\\\\")
	updated := before + body + after
	return textEdit{
		Range: lspRange{
			Start: position{Line: line, Character: 0},
			End:   position{Line: line, Character: len(raw)},
		},
		NewText: updated,
	}, true
}

func doubleOperatorOnLine(text string, line int, op string) (textEdit, bool) {
	lines := strings.Split(text, "\n")
	if line < 0 || line >= len(lines) {
		return textEdit{}, false
	}
	raw := lines[line]
	idx := strings.Index(raw, op)
	for idx != -1 {
		if idx+1 < len(raw) && raw[idx+1:idx+2] == op {
			idx = strings.Index(raw[idx+2:], op)
			if idx != -1 {
				idx += 2
			}
			continue
		}
		updated := raw[:idx+1] + op + raw[idx+1:]
		return textEdit{
			Range: lspRange{
				Start: position{Line: line, Character: 0},
				End:   position{Line: line, Character: len(raw)},
			},
			NewText: updated,
		}, true
	}
	return textEdit{}, false
}

func formatEdits(text string) []textEdit {
	formatted, err := formatText(text)
	if err != nil || formatted == text {
		return []textEdit{}
	}
	end := documentEnd(text)
	return []textEdit{{
		Range: lspRange{
			Start: position{Line: 0, Character: 0},
			End:   end,
		},
		NewText: formatted,
	}}
}

func documentEnd(text string) position {
	lines := strings.Split(text, "\n")
	if len(lines) == 0 {
		return position{Line: 0, Character: 0}
	}
	last := len(lines) - 1
	return position{Line: last, Character: len(lines[last])}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func formatText(text string) (string, error) {
	return bazfmt.Format(text)
}

func findWordEdits(text, word, newName string) []textEdit {
	if word == "" {
		return nil
	}
	matches := langsurface.FindWordRanges(text, word)
	edits := make([]textEdit, 0, len(matches))
	for _, m := range matches {
		startLine, startCol := indexToLineCol(text, m[0])
		endLine, endCol := indexToLineCol(text, m[1])
		edits = append(edits, textEdit{
			Range: lspRange{
				Start: position{Line: startLine, Character: startCol},
				End:   position{Line: endLine, Character: endCol},
			},
			NewText: newName,
		})
	}
	return edits
}

// Workspace-aware completion, hover, and cross-file definition helpers.
func completionItemsWithWorkspace(docs map[string]*docState) []completionItem {
	items := completionItemsForSurface()
	seen := make(map[string]bool, len(items))
	for _, it := range items {
		seen[it.Label] = true
	}
	for uri, st := range docs {
		if st == nil {
			continue
		}
		extracted, err := docgen.ExtractSource(uri, st.Text, true)
		if err != nil {
			continue
		}
		for _, d := range extracted {
			if seen[d.Name] {
				continue
			}
			seen[d.Name] = true
			kind := 3 // Function
			switch d.Kind {
			case "struct":
				kind = 22
			case "enum":
				kind = 13
			case "interface":
				kind = 8
			case "const", "let":
				kind = 6
			}
			items = append(items, completionItem{Label: d.Name, Kind: kind})
		}
	}
	return items
}

func findDefinitions(currentURI, word string, docs map[string]*docState) []location {
	if st := docs[currentURI]; st != nil {
		if pos, ok := st.Symbols[word]; ok {
			return []location{{URI: currentURI, Range: lspRange{Start: pos, End: pos}}}
		}
	}
	var out []location
	for uri, st := range docs {
		if uri == currentURI || st == nil {
			continue
		}
		if pos, ok := st.Symbols[word]; ok {
			out = append(out, location{URI: uri, Range: lspRange{Start: pos, End: pos}})
		}
	}
	return out
}

func hoverForWorkspace(currentURI, word string, docs map[string]*docState) string {
	// Check current document first, then other open workspace docs for AST-backed signatures + /// docs.
	checkDoc := func(uri string, st *docState) string {
		if st == nil {
			return ""
		}
		items, err := docgen.ExtractSource(uri, st.Text, true)
		if err != nil {
			return ""
		}
		for _, it := range items {
			if it.Name == word {
				var b strings.Builder
				b.WriteString("```bazic\n")
				b.WriteString(it.Signature)
				if len(it.Fields) > 0 {
					b.WriteString(" { ")
					b.WriteString(strings.Join(it.Fields, ", "))
					b.WriteString(" }")
				}
				b.WriteString("\n```")
				if it.Doc != "" {
					b.WriteString("\n\n")
					b.WriteString(it.Doc)
				}
				return b.String()
			}
		}
		return ""
	}
	if msg := checkDoc(currentURI, docs[currentURI]); msg != "" {
		return msg
	}
	for uri, st := range docs {
		if uri == currentURI {
			continue
		}
		if msg := checkDoc(uri, st); msg != "" {
			return msg
		}
	}
	return hoverFor(word)
}
