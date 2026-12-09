package bazlint

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"baziclang/internal/ast"
	"baziclang/internal/lexer"
	"baziclang/internal/parser"
)

type Issue struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Column  int    `json:"column"`
	Rule    string `json:"rule"`
	Message string `json:"message"`
}

type Options struct {
	Filter string
}

func Lint(target string) ([]Issue, error) {
	files, err := collectBZFiles(target)
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no .bz files found in %s", target)
	}
	out := []Issue{}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		src := string(data)
		out = append(out, lintFile(file, src)...)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].File != out[j].File {
			return out[i].File < out[j].File
		}
		if out[i].Line != out[j].Line {
			return out[i].Line < out[j].Line
		}
		return out[i].Column < out[j].Column
	})
	return out, nil
}

func lintFile(path, src string) []Issue {
	issues := []Issue{}
	lints := []struct {
		Rule    string
		Pattern *regexp.Regexp
		Message string
		Skip    func(string, int) bool
	}{
		{
			Rule:    "BL001",
			Pattern: regexp.MustCompile(`\bprint\s*\(`),
			Message: "avoid print; use println or structured output",
		},
		{
			Rule:    "BL002",
			Pattern: regexp.MustCompile(`\b__std_[A-Za-z0-9_]+\b`),
			Message: "do not call internal __std_* functions directly; use std wrappers",
			Skip: func(p string, _ int) bool {
				return isStdPath(p)
			},
		},
		{
			Rule:    "BL003",
			Pattern: regexp.MustCompile(`\bfn\s+([A-Za-z_][A-Za-z0-9_]*)`),
			Message: "function names should be snake_case (prefer lowercase with underscores)",
			Skip: func(_ string, idx int) bool {
				_ = idx
				return false
			},
		},
		{
			Rule:    "BL004",
			Pattern: regexp.MustCompile(`\bif\s+(true|false)\b\s*\{`),
			Message: "constant if condition; consider removing dead branch",
			Skip: func(p string, _ int) bool {
				return isConformancePath(p)
			},
		},
		{
			Rule:    "BL005",
			Pattern: regexp.MustCompile(`\bwhile\s+false\b`),
			Message: "while false never executes",
			Skip: func(p string, _ int) bool {
				return isConformancePath(p)
			},
		},
		{
			Rule:    "BL006",
			Pattern: regexp.MustCompile(`:\s*any\b`),
			Message: "avoid 'any' in user code; prefer concrete types or generics",
			Skip: func(p string, _ int) bool {
				return isStdPath(p) || isConformancePath(p)
			},
		},
	}
	cleaned := maskLineComments(src)
	for _, lint := range lints {
		matches := lint.Pattern.FindAllStringSubmatchIndex(cleaned, -1)
		for _, m := range matches {
			if len(m) < 2 {
				continue
			}
			idx := m[0]
			if lint.Rule == "BL003" && len(m) >= 4 {
				name := cleaned[m[2]:m[3]]
				if name != strings.ToLower(name) && !strings.Contains(name, "_") {
					line, col := lineColAt(src, m[2])
					issues = append(issues, Issue{
						File:    path,
						Line:    line,
						Column:  col,
						Rule:    lint.Rule,
						Message: lint.Message,
					})
				}
				continue
			}
			if lint.Skip != nil && lint.Skip(path, idx) {
				continue
			}
			line, col := lineColAt(src, idx)
			issues = append(issues, Issue{
				File:    path,
				Line:    line,
				Column:  col,
				Rule:    lint.Rule,
				Message: lint.Message,
			})
		}
	}
	issues = append(issues, lintAST(path, src)...)
	return issues
}

func maskLineComments(src string) string {
	var b strings.Builder
	b.Grow(len(src))
	inStr := false
	escaped := false
	inComment := false
	for i := 0; i < len(src); i++ {
		c := src[i]
		if inComment {
			if c == '\n' {
				inComment = false
				b.WriteByte('\n')
			} else {
				b.WriteByte(' ')
			}
			continue
		}
		if inStr {
			b.WriteByte(c)
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inStr = false
			}
			continue
		}
		if c == '"' {
			inStr = true
			b.WriteByte(c)
			continue
		}
		if c == '/' && i+1 < len(src) && src[i+1] == '/' {
			inComment = true
			b.WriteString("  ")
			i++
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}

func lintAST(path, src string) []Issue {
	tokens, err := lexer.New(src).Tokenize()
	if err != nil {
		return nil
	}
	prog, err := parser.New(tokens).ParseProgram()
	if err != nil {
		return nil
	}
	var issues []Issue
	for _, decl := range prog.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		params := map[string]bool{}
		for _, p := range fn.Params {
			params[p.Name] = true
		}
		lintBlock(path, fn.Body, params, &issues)
	}
	return issues
}

func lintBlock(path string, blk *ast.BlockStmt, params map[string]bool, issues *[]Issue) {
	if blk == nil {
		return
	}
	terminated := false
	for _, st := range blk.Stmts {
		if terminated {
			sp := st.Span()
			*issues = append(*issues, Issue{
				File:    path,
				Line:    max1(sp.Start.Line),
				Column:  max1(sp.Start.Col),
				Rule:    "BL007",
				Message: "unreachable code after return, break, or continue",
			})
			break
		}
		switch s := st.(type) {
		case *ast.ReturnStmt, *ast.BreakStmt, *ast.ContinueStmt:
			if r, ok := s.(*ast.ReturnStmt); ok && r.Value != nil {
				lintExpr(path, r.Value, issues)
			}
			terminated = true
		case *ast.LetStmt:
			if s.Name != "_" && params[s.Name] {
				sp := s.Span()
				*issues = append(*issues, Issue{
					File:    path,
					Line:    max1(sp.Start.Line),
					Column:  max1(sp.Start.Col),
					Rule:    "BL010",
					Message: fmt.Sprintf("local variable '%s' shadows function parameter", s.Name),
				})
			}
			lintExpr(path, s.Init, issues)
		case *ast.AssignStmt:
			lintExpr(path, s.Value, issues)
		case *ast.ExprStmt:
			lintExpr(path, s.Expr, issues)
		case *ast.IfStmt:
			lintExpr(path, s.Cond, issues)
			if s.Then != nil && len(s.Then.Stmts) == 0 && !isConformancePath(path) {
				sp := s.Span()
				*issues = append(*issues, Issue{
					File:    path,
					Line:    max1(sp.Start.Line),
					Column:  max1(sp.Start.Col),
					Rule:    "BL008",
					Message: "empty if block body",
				})
			}
			lintBlock(path, s.Then, params, issues)
			if s.Else != nil {
				if len(s.Else.Stmts) == 0 && !isConformancePath(path) {
					sp := s.Else.Span()
					*issues = append(*issues, Issue{
						File:    path,
						Line:    max1(sp.Start.Line),
						Column:  max1(sp.Start.Col),
						Rule:    "BL008",
						Message: "empty else block body",
					})
				}
				lintBlock(path, s.Else, params, issues)
			}
		case *ast.WhileStmt:
			lintExpr(path, s.Cond, issues)
			if s.Body != nil && len(s.Body.Stmts) == 0 && !isConformancePath(path) {
				sp := s.Span()
				*issues = append(*issues, Issue{
					File:    path,
					Line:    max1(sp.Start.Line),
					Column:  max1(sp.Start.Col),
					Rule:    "BL008",
					Message: "empty while block body",
				})
			}
			lintBlock(path, s.Body, params, issues)
		case *ast.ForInStmt:
			lintExpr(path, s.Iterable, issues)
			lintBlock(path, s.Body, params, issues)
		case *ast.MatchStmt:
			lintExpr(path, s.Subject, issues)
			for _, arm := range s.Arms {
				lintExpr(path, arm.Guard, issues)
				lintBlock(path, arm.Body, params, issues)
			}
		}
	}
}

func lintExpr(path string, e ast.Expr, issues *[]Issue) {
	if e == nil {
		return
	}
	switch ex := e.(type) {
	case *ast.BinaryExpr:
		if ex.Op == "==" || ex.Op == "!=" {
			if li, ok1 := ex.Left.(*ast.IdentExpr); ok1 {
				if ri, ok2 := ex.Right.(*ast.IdentExpr); ok2 && li.Name == ri.Name {
					sp := ex.Span()
					*issues = append(*issues, Issue{
						File:    path,
						Line:    max1(sp.Start.Line),
						Column:  max1(sp.Start.Col),
						Rule:    "BL009",
						Message: fmt.Sprintf("self-comparison '%s %s %s' is always constant", li.Name, ex.Op, ri.Name),
					})
				}
			}
			if _, ok := ex.Right.(*ast.BoolExpr); ok && !isConformancePath(path) {
				sp := ex.Span()
				*issues = append(*issues, Issue{
					File:    path,
					Line:    max1(sp.Start.Line),
					Column:  max1(sp.Start.Col),
					Rule:    "BL009",
					Message: "redundant comparison to boolean literal",
				})
			}
		}
		lintExpr(path, ex.Left, issues)
		lintExpr(path, ex.Right, issues)
	case *ast.UnaryExpr:
		lintExpr(path, ex.Right, issues)
	case *ast.CallExpr:
		for _, a := range ex.Args {
			lintExpr(path, a, issues)
		}
	case *ast.TryExpr:
		lintExpr(path, ex.Expr, issues)
	case *ast.FuncLitExpr:
		pMap := map[string]bool{}
		for _, p := range ex.Params {
			pMap[p.Name] = true
		}
		lintBlock(path, ex.Body, pMap, issues)
	}
}

func max1(v int) int {
	if v < 1 {
		return 1
	}
	return v
}

func lineColAt(src string, idx int) (int, int) {
	line, col := 1, 1
	for i, r := range src {
		if i >= idx {
			break
		}
		if r == '\n' {
			line++
			col = 1
		} else {
			col++
		}
	}
	return line, col
}

func isStdPath(path string) bool {
	clean := filepath.Clean(path)
	sep := string(filepath.Separator)
	if strings.Contains(clean, sep+"std"+sep) {
		return true
	}
	if strings.Contains(clean, sep+"stdlib_local"+sep) {
		return true
	}
	if strings.Contains(clean, sep+".bazic"+sep+"pkg"+sep+"std"+sep) {
		return true
	}
	return false
}

func isConformancePath(path string) bool {
	clean := filepath.Clean(path)
	sep := string(filepath.Separator)
	return strings.Contains(clean, sep+"conformance"+sep)
}

func collectBZFiles(target string) ([]string, error) {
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
			return nil, fmt.Errorf("lint target must be a .bz file or directory")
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
			if name == ".git" || name == ".bazic" || name == "node_modules" {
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
