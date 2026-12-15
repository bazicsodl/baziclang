package codegenllvm

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"baziclang/internal/ast"
	"baziclang/internal/hir"
	"baziclang/internal/mir"
	baztypes "baziclang/internal/types"
)

type Options struct {
	Debug            bool
	SourceFile       string
	CheckOverflow    bool
	KeepAllFunctions bool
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
	if !opts.KeepAllFunctions {
		mp = mir.TreeShake(mp)
	}
	ir, err := generateLLVMIRFromMIR(mp, opts.CheckOverflow)
	if err != nil {
		return "", err
	}
	if !opts.Debug {
		return ir, nil
	}
	return attachLLVMDebugInfo(ir, mp, opts.SourceFile), nil
}

type debugVarInfo struct {
	name     string
	typ      ast.Type
	argIndex int // 1-based for params, 0 for locals
	line     int
}

type debugFuncLoc struct {
	file       string
	line       int
	stmtLines  []int
	blockLines map[string]int
	vars       []debugVarInfo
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
			if !ok || fn == nil || fn.IsExtern {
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
			loc := debugFuncLoc{
				file:       file,
				line:       line,
				blockLines: map[string]int{},
			}
			seenLine := map[int]bool{line: true}
			for i, p := range fn.Params {
				pl := p.Range.Start.Line
				if pl <= 0 {
					pl = line
				}
				loc.vars = append(loc.vars, debugVarInfo{
					name:     p.Name,
					typ:      baztypes.ToAST(p.Type),
					argIndex: i + 1,
					line:     pl,
				})
			}
			seenLocal := map[string]bool{}
			if fn.CFG != nil {
				for _, blk := range fn.CFG.Blocks {
					if blk == nil {
						continue
					}
					for _, instr := range blk.Instrs {
						sl := instr.Span().Start.Line
						if sl > 0 {
							if _, has := loc.blockLines[cfgLabelLLVM(blk.Name)]; !has {
								loc.blockLines[cfgLabelLLVM(blk.Name)] = sl
							}
							if !seenLine[sl] {
								seenLine[sl] = true
								loc.stmtLines = append(loc.stmtLines, sl)
							}
						}
						if info, ok := mir.ValueStmtInfo(instr); ok && info.Name != "" && info.Name != "_" && !strings.Contains(info.Name, "__mir") && !seenLocal[info.Name] {
							seenLocal[info.Name] = true
							vl := sl
							if vl <= 0 {
								vl = line
							}
							loc.vars = append(loc.vars, debugVarInfo{
								name: info.Name,
								typ:  baztypes.ToAST(info.Type),
								line: vl,
							})
						}
					}
				}
			}
			sort.Ints(loc.stmtLines)
			funcLocs[fn.Name] = loc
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
	intTypeID := allocID()
	floatTypeID := allocID()
	boolTypeID := allocID()
	ptrTypeID := allocID()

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

	debugTypeFor := func(t ast.Type) int {
		switch normalizeLLVMType(t) {
		case ast.TypeInt:
			return intTypeID
		case ast.TypeFloat:
			return floatTypeID
		case ast.TypeBool:
			return boolTypeID
		default:
			return ptrTypeID
		}
	}

	lines := strings.Split(ir, "\n")
	var out strings.Builder
	out.Grow(len(ir) + 8192)

	inDebugFunc := false
	curLocID := -1
	var curFuncLoc debugFuncLoc
	curLineLocIDs := map[int]int{}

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
				entryLocID := allocID()
				extraNodes = append(extraNodes, fmt.Sprintf(
					"!%d = distinct !DISubprogram(name: \"%s\", scope: !%d, file: !%d, line: %d, type: !%d, scopeLine: %d, spFlags: DISPFlagDefinition, unit: !%d)",
					spID, escapeLLVMMetaString(fnName), fID, fID, loc.line, subTypeID, loc.line, cuID,
				))
				extraNodes = append(extraNodes, fmt.Sprintf(
					"!%d = !DILocation(line: %d, column: 1, scope: !%d)",
					entryLocID, loc.line, spID,
				))
				curLineLocIDs = map[int]int{loc.line: entryLocID}
				for _, sl := range loc.stmtLines {
					if _, exists := curLineLocIDs[sl]; !exists {
						lid := allocID()
						curLineLocIDs[sl] = lid
						extraNodes = append(extraNodes, fmt.Sprintf(
							"!%d = !DILocation(line: %d, column: 1, scope: !%d)",
							lid, sl, spID,
						))
					}
				}
				for _, v := range loc.vars {
					vid := allocID()
					tid := debugTypeFor(v.typ)
					if v.argIndex > 0 {
						extraNodes = append(extraNodes, fmt.Sprintf(
							"!%d = !DILocalVariable(name: \"%s\", arg: %d, scope: !%d, file: !%d, line: %d, type: !%d)",
							vid, escapeLLVMMetaString(v.name), v.argIndex, spID, fID, v.line, tid,
						))
					} else {
						extraNodes = append(extraNodes, fmt.Sprintf(
							"!%d = !DILocalVariable(name: \"%s\", scope: !%d, file: !%d, line: %d, type: !%d)",
							vid, escapeLLVMMetaString(v.name), spID, fID, v.line, tid,
						))
					}
				}
				openIdx := strings.LastIndex(line, "{")
				out.WriteString(strings.TrimRight(line[:openIdx], " "))
				out.WriteString(fmt.Sprintf(" !dbg !%d {", spID))
				inDebugFunc = true
				curLocID = entryLocID
				curFuncLoc = loc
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
		if inDebugFunc && strings.HasSuffix(trimmed, ":") && !strings.HasPrefix(trimmed, ";") {
			lbl := strings.TrimSuffix(trimmed, ":")
			if bl, ok := curFuncLoc.blockLines[lbl]; ok {
				if lid, ok2 := curLineLocIDs[bl]; ok2 {
					curLocID = lid
				}
			}
			out.WriteString(line)
			continue
		}
		if inDebugFunc && curLocID >= 0 && !strings.Contains(trimmed, "!dbg !") {
			if strings.HasPrefix(trimmed, "call ") || strings.Contains(trimmed, " = call ") ||
				strings.HasPrefix(trimmed, "ret ") || strings.HasPrefix(trimmed, "store ") ||
				strings.HasPrefix(trimmed, "br ") {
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
	out.WriteString(fmt.Sprintf("!%d = !DIBasicType(name: \"int\", size: 64, encoding: DW_ATE_signed)\n", intTypeID))
	out.WriteString(fmt.Sprintf("!%d = !DIBasicType(name: \"float\", size: 64, encoding: DW_ATE_float)\n", floatTypeID))
	out.WriteString(fmt.Sprintf("!%d = !DIBasicType(name: \"bool\", size: 8, encoding: DW_ATE_boolean)\n", boolTypeID))
	out.WriteString(fmt.Sprintf("!%d = !DIDerivedType(tag: DW_TAG_pointer_type, baseType: null, size: 64)\n", ptrTypeID))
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
