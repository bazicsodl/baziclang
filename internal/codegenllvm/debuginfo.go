package codegenllvm

import (
	"fmt"
	"path/filepath"
	"strings"

	"baziclang/internal/ast"
	"baziclang/internal/hir"
	"baziclang/internal/mir"
)

type Options struct {
	Debug      bool
	SourceFile string
}

func GenerateLLVMIRWithOptions(p *ast.Program, opts Options) (string, error) {
	p = monomorphizeProgram(p)
	hp, err := hir.Lower(p)
	if err != nil {
		return "", err
	}
	mp, err := mir.Lower(hp)
	if err != nil {
		return "", err
	}
	return GenerateLLVMIRFromMIRWithOptions(mp, opts)
}

func GenerateLLVMIRFromMIRWithOptions(mp *mir.Program, opts Options) (string, error) {
	ir, err := GenerateLLVMIRFromMIR(mp)
	if err != nil {
		return "", err
	}
	if !opts.Debug {
		return ir, nil
	}
	return attachLLVMDebugInfo(ir, mp, opts.SourceFile), nil
}

type debugFuncLoc struct {
	file string
	line int
}

func escapeLLVMMetaString(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\"", "\\\"")
	return s
}

func splitDebugPath(p string) (string, string) {
	if strings.TrimSpace(p) == "" {
		return "main.bz", "."
	}
	clean := filepath.ToSlash(p)
	dir := filepath.ToSlash(filepath.Dir(clean))
	base := filepath.Base(clean)
	if dir == "" {
		dir = "."
	}
	return base, dir
}

func attachLLVMDebugInfo(ir string, mp *mir.Program, defaultSourceFile string) string {
	funcLocs := map[string]debugFuncLoc{}
	if mp != nil {
		for _, decl := range mp.Decls {
			fn, ok := decl.(*mir.FuncDecl)
			if !ok || fn == nil {
				continue
			}
			sp := fn.Span()
			file := sp.Start.File
			if file == "" {
				file = defaultSourceFile
			}
			line := sp.Start.Line
			if line <= 0 {
				line = 1
			}
			funcLocs[fn.Name] = debugFuncLoc{file: file, line: line}
		}
	}

	nextID := 0
	allocID := func() int {
		id := nextID
		nextID++
		return id
	}

	cuID := allocID()
	dwarfVerID := allocID()
	debugVerID := allocID()
	mainFileID := allocID()
	subTypeID := allocID()
	emptyTupleID := allocID()

	mainBase, mainDir := splitDebugPath(defaultSourceFile)
	fileIDs := map[string]int{
		mainDir + "/" + mainBase: mainFileID,
	}
	var extraNodes []string

	getFileID := func(path string) int {
		base, dir := splitDebugPath(path)
		key := dir + "/" + base
		if id, ok := fileIDs[key]; ok {
			return id
		}
		id := allocID()
		fileIDs[key] = id
		extraNodes = append(extraNodes, fmt.Sprintf("!%d = !DIFile(filename: \"%s\", directory: \"%s\")", id, escapeLLVMMetaString(base), escapeLLVMMetaString(dir)))
		return id
	}

	lines := strings.Split(ir, "\n")
	var out strings.Builder
	out.Grow(len(ir) + 4096)

	inDebugFunc := false
	curLocID := -1

	for idx, line := range lines {
		if idx > 0 {
			out.WriteByte('\n')
		}
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(line, "define ") && strings.HasSuffix(trimmed, "{") {
			fnName := extractDefinedFuncName(line)
			if loc, ok := funcLocs[fnName]; ok {
				fID := getFileID(loc.file)
				spID := allocID()
				locID := allocID()
				extraNodes = append(extraNodes, fmt.Sprintf(
					"!%d = distinct !DISubprogram(name: \"%s\", scope: !%d, file: !%d, line: %d, type: !%d, scopeLine: %d, spFlags: DISPFlagDefinition, unit: !%d)",
					spID, escapeLLVMMetaString(fnName), fID, fID, loc.line, subTypeID, loc.line, cuID,
				))
				extraNodes = append(extraNodes, fmt.Sprintf(
					"!%d = !DILocation(line: %d, column: 1, scope: !%d)",
					locID, loc.line, spID,
				))
				openIdx := strings.LastIndex(line, "{")
				out.WriteString(strings.TrimRight(line[:openIdx], " "))
				out.WriteString(fmt.Sprintf(" !dbg !%d {", spID))
				inDebugFunc = true
				curLocID = locID
				continue
			}
			inDebugFunc = false
			curLocID = -1
			out.WriteString(line)
			continue
		}
		if line == "}" {
			inDebugFunc = false
			curLocID = -1
			out.WriteString(line)
			continue
		}
		if inDebugFunc && curLocID >= 0 && !strings.Contains(trimmed, "!dbg !") {
			if strings.HasPrefix(trimmed, "call ") || strings.Contains(trimmed, " = call ") || strings.HasPrefix(trimmed, "ret ") {
				out.WriteString(line)
				out.WriteString(fmt.Sprintf(", !dbg !%d", curLocID))
				continue
			}
		}
		out.WriteString(line)
	}

	out.WriteString("\n\n; Bazic DWARF debug metadata\n")
	out.WriteString(fmt.Sprintf("!llvm.dbg.cu = !{!%d}\n", cuID))
	out.WriteString(fmt.Sprintf("!llvm.module.flags = !{!%d, !%d}\n", dwarfVerID, debugVerID))
	out.WriteString(fmt.Sprintf("!%d = distinct !DICompileUnit(language: DW_LANG_C99, file: !%d, producer: \"Bazic-Lang compiler\", isOptimized: false, runtimeVersion: 0, emissionKind: FullDebug)\n", cuID, mainFileID))
	out.WriteString(fmt.Sprintf("!%d = !{i32 7, !\"Dwarf Version\", i32 4}\n", dwarfVerID))
	out.WriteString(fmt.Sprintf("!%d = !{i32 2, !\"Debug Info Version\", i32 3}\n", debugVerID))
	out.WriteString(fmt.Sprintf("!%d = !DIFile(filename: \"%s\", directory: \"%s\")\n", mainFileID, escapeLLVMMetaString(mainBase), escapeLLVMMetaString(mainDir)))
	out.WriteString(fmt.Sprintf("!%d = !DISubroutineType(types: !%d)\n", subTypeID, emptyTupleID))
	out.WriteString(fmt.Sprintf("!%d = !{}\n", emptyTupleID))
	for _, node := range extraNodes {
		out.WriteString(node)
		out.WriteByte('\n')
	}

	return out.String()
}

func extractDefinedFuncName(defineLine string) string {
	at := strings.IndexByte(defineLine, '@')
	if at < 0 {
		return ""
	}
	rest := defineLine[at+1:]
	paren := strings.IndexByte(rest, '(')
	if paren < 0 {
		return ""
	}
	return strings.TrimSpace(rest[:paren])
}
