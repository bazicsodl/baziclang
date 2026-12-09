package docgen

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"baziclang/internal/ast"
	"baziclang/internal/bazfmt"
	"baziclang/internal/lexer"
	"baziclang/internal/parser"
)

type DocItem struct {
	Kind      string // "fn", "struct", "enum", "interface", "const", "let"
	Name      string
	Signature string
	Doc       string
	Public    bool
	File      string
	Line      int
	Fields    []string
}

type ModuleDoc struct {
	Name  string
	Files []string
	Items []DocItem
}

type Options struct {
	IncludePrivate bool
	Format         string // "md" or "html"
}

func ExtractFile(path string, includePrivate bool) ([]DocItem, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ExtractSource(path, string(data), includePrivate)
}

func ExtractSource(filename, src string, includePrivate bool) ([]DocItem, error) {
	norm := strings.ReplaceAll(src, "\r\n", "\n")
	tokens, err := lexer.New(norm).Tokenize()
	if err != nil {
		return nil, err
	}
	prog, err := parser.New(tokens).ParseProgram()
	if err != nil {
		return nil, err
	}
	lines := strings.Split(norm, "\n")
	docAbove := func(line int) string {
		if line <= 1 || line-1 > len(lines) {
			return ""
		}
		var commentLines []string
		for l := line - 2; l >= 0; l-- {
			t := strings.TrimSpace(lines[l])
			if strings.HasPrefix(t, "///") {
				commentLines = append(commentLines, strings.TrimSpace(strings.TrimPrefix(t, "///")))
				continue
			}
			break
		}
		for i, j := 0, len(commentLines)-1; i < j; i, j = i+1, j-1 {
			commentLines[i], commentLines[j] = commentLines[j], commentLines[i]
		}
		return strings.Join(commentLines, "\n")
	}

	var items []DocItem
	for _, decl := range prog.Decls {
		sp := decl.Span()
		line := sp.Start.Line
		doc := docAbove(line)
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if !includePrivate && !d.Public && doc == "" {
				continue
			}
			params := make([]string, 0, len(d.Params))
			for _, p := range d.Params {
				params = append(params, fmt.Sprintf("%s: %s", p.Name, p.Type))
			}
			tp := ""
			if len(d.TypeParams) > 0 {
				tp = "[" + strings.Join(d.TypeParams, ", ") + "]"
			}
			pub := ""
			if d.Public {
				pub = "pub "
			}
			sig := fmt.Sprintf("%sfn %s%s(%s): %s", pub, d.Name, tp, strings.Join(params, ", "), d.ReturnType)
			items = append(items, DocItem{
				Kind:      "fn",
				Name:      d.Name,
				Signature: sig,
				Doc:       doc,
				Public:    d.Public,
				File:      filepath.Base(filename),
				Line:      line,
			})
		case *ast.StructDecl:
			if !includePrivate && !d.Public && doc == "" {
				continue
			}
			tp := ""
			if len(d.TypeParams) > 0 {
				tp = "[" + strings.Join(d.TypeParams, ", ") + "]"
			}
			pub := ""
			if d.Public {
				pub = "pub "
			}
			fields := make([]string, 0, len(d.Fields))
			for _, f := range d.Fields {
				fields = append(fields, fmt.Sprintf("%s: %s", f.Name, f.Type))
			}
			items = append(items, DocItem{
				Kind:      "struct",
				Name:      d.Name,
				Signature: fmt.Sprintf("%sstruct %s%s", pub, d.Name, tp),
				Doc:       doc,
				Public:    d.Public,
				File:      filepath.Base(filename),
				Line:      line,
				Fields:    fields,
			})
		case *ast.EnumDecl:
			if !includePrivate && !d.Public && doc == "" {
				continue
			}
			pub := ""
			if d.Public {
				pub = "pub "
			}
			variants := make([]string, 0, len(d.Variants))
			for _, v := range d.Variants {
				if pts := d.VariantPayloads[v]; len(pts) > 0 {
					ts := make([]string, 0, len(pts))
					for _, pt := range pts {
						ts = append(ts, string(pt))
					}
					variants = append(variants, fmt.Sprintf("%s(%s)", v, strings.Join(ts, ", ")))
				} else {
					variants = append(variants, v)
				}
			}
			items = append(items, DocItem{
				Kind:      "enum",
				Name:      d.Name,
				Signature: fmt.Sprintf("%senum %s", pub, d.Name),
				Doc:       doc,
				Public:    d.Public,
				File:      filepath.Base(filename),
				Line:      line,
				Fields:    variants,
			})
		case *ast.InterfaceDecl:
			if !includePrivate && !d.Public && doc == "" {
				continue
			}
			pub := ""
			if d.Public {
				pub = "pub "
			}
			methods := make([]string, 0, len(d.Methods))
			for _, m := range d.Methods {
				ps := make([]string, 0, len(m.Params))
				for _, p := range m.Params {
					ps = append(ps, fmt.Sprintf("%s: %s", p.Name, p.Type))
				}
				methods = append(methods, fmt.Sprintf("fn %s(%s): %s", m.Name, strings.Join(ps, ", "), m.Return))
			}
			items = append(items, DocItem{
				Kind:      "interface",
				Name:      d.Name,
				Signature: fmt.Sprintf("%sinterface %s", pub, d.Name),
				Doc:       doc,
				Public:    d.Public,
				File:      filepath.Base(filename),
				Line:      line,
				Fields:    methods,
			})
		case *ast.GlobalLetDecl:
			if !includePrivate && !d.Public && doc == "" {
				continue
			}
			kw := "let"
			if d.IsConst {
				kw = "const"
			}
			pub := ""
			if d.Public {
				pub = "pub "
			}
			sig := fmt.Sprintf("%s%s %s", pub, kw, d.Name)
			if d.Type != "" && d.Type != ast.TypeInvalid {
				sig += ": " + string(d.Type)
			}
			items = append(items, DocItem{
				Kind:      kw,
				Name:      d.Name,
				Signature: sig,
				Doc:       doc,
				Public:    d.Public,
				File:      filepath.Base(filename),
				Line:      line,
			})
		}
	}
	return items, nil
}

func Generate(target string, opts Options) (string, error) {
	files, err := bazfmt.CollectBZFiles(target)
	if err != nil {
		return "", err
	}
	if len(files) == 0 {
		return "", fmt.Errorf("no .bz files found in %s", target)
	}
	mod := ModuleDoc{
		Name: filepath.Base(target),
	}
	for _, f := range files {
		mod.Files = append(mod.Files, filepath.Base(f))
		items, err := ExtractFile(f, opts.IncludePrivate)
		if err != nil {
			return "", fmt.Errorf("%s: %w", f, err)
		}
		mod.Items = append(mod.Items, items...)
	}
	sort.SliceStable(mod.Items, func(i, j int) bool {
		if mod.Items[i].Kind != mod.Items[j].Kind {
			return kindOrder(mod.Items[i].Kind) < kindOrder(mod.Items[j].Kind)
		}
		return mod.Items[i].Name < mod.Items[j].Name
	})
	if strings.EqualFold(opts.Format, "html") {
		return RenderHTML(mod), nil
	}
	return RenderMarkdown(mod), nil
}

func kindOrder(k string) int {
	switch k {
	case "struct":
		return 0
	case "enum":
		return 1
	case "interface":
		return 2
	case "const", "let":
		return 3
	default:
		return 4
	}
}

func RenderMarkdown(mod ModuleDoc) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("# Bazic-Lang API Documentation — `%s`\n\n", mod.Name))
	if len(mod.Items) == 0 {
		b.WriteString("_No documented public items found. Add `///` doc comments or pass `--all`._\n")
		return b.String()
	}
	for _, item := range mod.Items {
		b.WriteString(fmt.Sprintf("## `%s` (%s)\n\n", item.Name, item.Kind))
		b.WriteString("```bazic\n")
		b.WriteString(item.Signature)
		if len(item.Fields) > 0 {
			b.WriteString(" {\n")
			for _, f := range item.Fields {
				b.WriteString("    " + f + "\n")
			}
			b.WriteString("}")
		}
		b.WriteString("\n```\n\n")
		if item.Doc != "" {
			b.WriteString(item.Doc + "\n\n")
		}
		b.WriteString(fmt.Sprintf("_Defined in `%s:%d`_\n\n", item.File, item.Line))
	}
	return b.String()
}

func RenderHTML(mod ModuleDoc) string {
	var b strings.Builder
	b.WriteString("<!doctype html>\n<html lang=\"en\">\n<head>\n<meta charset=\"utf-8\">\n")
	b.WriteString(fmt.Sprintf("<title>%s — Bazic-Lang Docs</title>\n", html.EscapeString(mod.Name)))
	b.WriteString("<style>body{font-family:system-ui,sans-serif;max-width:900px;margin:2rem auto;padding:0 1rem;color:#111}pre{background:#f4f4f5;padding:.75rem;border-radius:6px;overflow:auto}.meta{color:#666;font-size:.85rem}</style>\n")
	b.WriteString("</head>\n<body>\n")
	b.WriteString(fmt.Sprintf("<h1>%s</h1>\n", html.EscapeString(mod.Name)))
	for _, item := range mod.Items {
		b.WriteString("<section>\n")
		b.WriteString(fmt.Sprintf("<h2>%s <small>(%s)</small></h2>\n", html.EscapeString(item.Name), html.EscapeString(item.Kind)))
		sig := item.Signature
		if len(item.Fields) > 0 {
			sig += " {\n    " + strings.Join(item.Fields, "\n    ") + "\n}"
		}
		b.WriteString(fmt.Sprintf("<pre><code>%s</code></pre>\n", html.EscapeString(sig)))
		if item.Doc != "" {
			b.WriteString(fmt.Sprintf("<p>%s</p>\n", html.EscapeString(item.Doc)))
		}
		b.WriteString(fmt.Sprintf("<p class=\"meta\">%s:%d</p>\n", html.EscapeString(item.File), item.Line))
		b.WriteString("</section>\n")
	}
	b.WriteString("</body>\n</html>\n")
	return b.String()
}
