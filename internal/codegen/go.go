package codegen

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"baziclang/internal/ast"
	"baziclang/internal/backendmeta"
	"baziclang/internal/hir"
	"baziclang/internal/intrinsics"
	"baziclang/internal/mir"
	baztypes "baziclang/internal/types"
)

func GenerateGo(p *ast.Program) (string, error) {
	hp, err := hir.Lower(p)
	if err != nil {
		return "", err
	}
	mp, err := mir.Lower(hp)
	if err != nil {
		return "", err
	}
	return GenerateGoFromMIR(mp)
}

func GenerateGoFromMIR(mp *mir.Program) (string, error) {
	renderer := goProgramRenderer{
		plan:       backendmeta.CollectGoProgramPlan(mp, os.Getenv("BAZIC_TARGET")),
		needMapHas: mir.ProgramUsesCall(mp, func(name string) bool { return name == "has" }),
		needMapKey: mir.ProgramUsesCall(mp, func(name string) bool { return name == "keys" }),
	}
	return renderer.render()
}

type goProgramRenderer struct {
	plan       backendmeta.GoProgramPlan
	needMapHas bool
	needMapKey bool
}

type goTypeDeclRenderPlan struct {
	structs    []*mir.StructDecl
	interfaces []*mir.InterfaceDecl
	enums      []*mir.EnumDecl
}

type goGlobalRenderPlan struct {
	globals []*mir.GlobalLetDecl
}

type goFunctionLoopPlan struct {
	funcs []*mir.FuncDecl
}

type goTypeDeclItemPlan struct {
	structDecl    *mir.StructDecl
	interfaceDecl *mir.InterfaceDecl
	enumDecl      *mir.EnumDecl
}

type goGlobalItemPlan struct {
	global *mir.GlobalLetDecl
}

func buildGoTypeDeclRenderPlan(shape backendmeta.ProgramShapeMeta) goTypeDeclRenderPlan {
	return goTypeDeclRenderPlan{
		structs:    shape.StructNodes,
		interfaces: shape.InterfaceNodes,
		enums:      shape.EnumNodes,
	}
}

func buildGoGlobalRenderPlan(shape backendmeta.ProgramShapeMeta) goGlobalRenderPlan {
	return goGlobalRenderPlan{globals: shape.GlobalNodes}
}

func buildGoFunctionLoopPlan(shape backendmeta.ProgramShapeMeta) goFunctionLoopPlan {
	return goFunctionLoopPlan{funcs: shape.OrderedFuncs}
}

func (r goProgramRenderer) renderPrelude() string {
	return r.plan.Prelude
}

func (r goProgramRenderer) renderTypeDecls() (string, error) {
	return buildGoTypeDeclRenderPlan(r.plan.Shape).render()
}

func (p goTypeDeclRenderPlan) render() (string, error) {
	var b strings.Builder
	for _, decl := range p.structs {
		s, err := goTypeDeclItemPlan{structDecl: decl}.render()
		if err != nil {
			return "", err
		}
		b.WriteString(s + "\n")
	}
	for _, decl := range p.interfaces {
		s, err := goTypeDeclItemPlan{interfaceDecl: decl}.render()
		if err != nil {
			return "", err
		}
		b.WriteString(s + "\n")
	}
	for _, decl := range p.enums {
		s, err := goTypeDeclItemPlan{enumDecl: decl}.render()
		if err != nil {
			return "", err
		}
		b.WriteString(s + "\n")
	}
	return b.String(), nil
}

func (r goProgramRenderer) renderGlobals() (string, error) {
	return buildGoGlobalRenderPlan(r.plan.Shape).render()
}

func (p goGlobalRenderPlan) render() (string, error) {
	var b strings.Builder
	for _, g := range p.globals {
		line, err := goGlobalItemPlan{global: g}.render()
		if err != nil {
			return "", err
		}
		b.WriteString(line + "\n")
	}
	return b.String(), nil
}

func (p goTypeDeclItemPlan) render() (string, error) {
	switch {
	case p.structDecl != nil:
		return genStructMIR(p.structDecl)
	case p.interfaceDecl != nil:
		return genInterfaceMIR(p.interfaceDecl)
	case p.enumDecl != nil:
		return genEnumMIR(p.enumDecl)
	default:
		return "", nil
	}
}

func (p goGlobalItemPlan) render() (string, error) {
	if p.global == nil {
		return "", nil
	}
	return genGlobalMIR(p.global)
}

func (r goProgramRenderer) renderFunctions() (string, error) {
	return buildGoFunctionLoopPlan(r.plan.Shape).render()
}

func (p goFunctionLoopPlan) render() (string, error) {
	var b strings.Builder
	for _, fn := range p.funcs {
		s, err := genFuncMIR(fn)
		if err != nil {
			return "", err
		}
		b.WriteString(s)
		b.WriteString("\n")
	}
	return b.String(), nil
}

func (r goProgramRenderer) render() (string, error) {
	typeDecls, err := r.renderTypeDecls()
	if err != nil {
		return "", err
	}
	globals, err := r.renderGlobals()
	if err != nil {
		return "", err
	}
	functions, err := r.renderFunctions()
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString(r.renderPrelude())
	if r.needMapHas {
		b.WriteString("func __bazic_map_has[K comparable, V any](m map[K]V, k K) bool {\n\t_, ok := m[k]\n\treturn ok\n}\n\n")
	}
	if r.needMapKey {
		b.WriteString("func __bazic_map_keys[K comparable, V any](m map[K]V) []K {\n\tout := make([]K, 0, len(m))\n\tfor k := range m {\n\t\tout = append(out, k)\n\t}\n\treturn out\n}\n\n")
	b.WriteString("func __bazic_array_fill[T any](n int64, v T) []T {\n\tif n <= 0 {\n\t\treturn nil\n\t}\n\tout := make([]T, n)\n\tfor i := range out {\n\t\tout[i] = v\n\t}\n\treturn out\n}\n\n")
	}
	b.WriteString(typeDecls)
	b.WriteString(globals)
	shape := r.plan.Shape
	if len(shape.StructNodes)+len(shape.InterfaceNodes)+len(shape.EnumNodes)+len(shape.GlobalNodes) > 0 {
		b.WriteString("\n")
	}
	b.WriteString(functions)
	return b.String(), nil
}

func genStructMIR(s *mir.StructDecl) (string, error) {
	var b strings.Builder
	b.WriteString("type ")
	b.WriteString(s.Name)
	if len(s.TypeParams) > 0 {
		b.WriteString("[")
		for i, tp := range s.TypeParams {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(tp)
			b.WriteString(" any")
		}
		b.WriteString("]")
	}
	b.WriteString(" struct {\n")
	for _, f := range s.Fields {
		b.WriteString("\t")
		b.WriteString(exportName(f.Name))
		b.WriteString(" ")
		b.WriteString(mapHIRType(f.Type))
		b.WriteString("\n")
	}
	b.WriteString("}\n")
	return b.String(), nil
}

func genInterfaceMIR(i *mir.InterfaceDecl) (string, error) {
	var b strings.Builder
	b.WriteString("type ")
	b.WriteString(i.Name)
	b.WriteString(" interface {\n")
	for _, m := range i.Methods {
		b.WriteString("\t")
		b.WriteString(exportName(m.Name))
		b.WriteString("(")
		for idx, p := range m.Params {
			if idx > 0 {
				b.WriteString(", ")
			}
			b.WriteString(p.Name)
			b.WriteString(" ")
			b.WriteString(mapHIRType(p.Type))
		}
		b.WriteString(")")
		if baztypes.ToAST(m.Return) != ast.TypeVoid {
			b.WriteString(" ")
			b.WriteString(mapHIRType(m.Return))
		}
		b.WriteString("\n")
	}
	b.WriteString("}\n")
	return b.String(), nil
}

func genEnumMIR(e *mir.EnumDecl) (string, error) {
	var b strings.Builder
	enumName := e.Name
	b.WriteString("type ")
	b.WriteString(enumName)
	b.WriteString(" int\n\n")
	b.WriteString("const (\n")
	for i, v := range e.Variants {
		b.WriteString("\t")
		b.WriteString(v)
		b.WriteString(" ")
		b.WriteString(enumName)
		b.WriteString(" = ")
		if i == 0 {
			b.WriteString("iota")
		} else {
			b.WriteString("iota")
		}
		b.WriteString("\n")
	}
	b.WriteString(")\n")
	return b.String(), nil
}

func genGlobalMIR(g *mir.GlobalLetDecl) (string, error) {
	rhs, err := genExprMIR(g.Init)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("var %s %s = %s", g.Name, mapHIRType(g.Type), rhs), nil
}

type goFuncRenderer struct {
	plan goFuncRenderPlan
}

type goFuncRenderPlan struct {
	fn          *mir.FuncDecl
	topology    *mir.CFGTopology
	blockIDs    map[string]int
	deadByBlock map[string]map[int]bool
	deadNames   map[string]struct{}
}

type goCFGBlockRenderPlan struct {
	block       *mir.BasicBlock
	blockID     int
	blockIDs    map[string]int
	blocks      map[string]*mir.BasicBlock
	deadCFG     map[int]bool
	deadByBlock map[string]map[int]bool
}

type goValueStmtRenderPlan struct {
	stmt    mir.Stmt
	name    string
	typ     baztypes.Type
	expr    mir.Expr
	effects bool
}

type goLinearStmtRenderPlan struct {
	stmt mir.Stmt
	info struct {
		Kind   string
		Target mir.Expr
		Value  mir.Expr
	}
}

type goTerminatorRenderPlan struct {
	term          mir.Terminator
	blockIDs      map[string]int
	blocks        map[string]*mir.BasicBlock
	deadByBlock   map[string]map[int]bool
	kind          string
	value         mir.Expr
	cond          mir.Expr
	subject       mir.Expr
	target        string
	thenTarget    string
	elseTarget    string
	defaultTarget string
	matchArms     []mir.MatchTerminatorArm
}

type goExprRenderPlan struct {
	expr mir.Expr
}

type goGuardedMatchExprPlan struct {
	arms []mir.MatchExprArm
}

type goGuardedMatchTerminatorPlan struct {
	arms          []mir.MatchTerminatorArm
	defaultTarget string
	blockIDs      map[string]int
}

type goCallExprPlan struct {
	funcName string
	args     []mir.Expr
}

type goFieldAccessExprPlan struct {
	object mir.Expr
	field  string
}

type goStructLitExprPlan struct {
	typeName string
	fields   []mir.StructLitField
}

type goMatchExprPlan struct {
	subject mir.Expr
	arms    []mir.MatchExprArm
	typ     baztypes.Type
}

type goAtomicExprPlan struct {
	expr mir.Expr
}

type goAssignTargetPlan struct {
	expr mir.Expr
}

func buildGoFuncRenderPlan(fn *mir.FuncDecl) (goFuncRenderPlan, error) {
	if err := requireMIRCFG(fn); err != nil {
		return goFuncRenderPlan{}, err
	}
	liveness := mir.AnalyzeCFGLiveness(fn)
	topology := (*mir.CFGTopology)(nil)
	deadByBlock := map[string]map[int]bool{}
	if liveness != nil {
		topology = liveness.Topology
		deadByBlock = liveness.DeadByBlock
	}
	if topology == nil {
		topology, _ = mir.AnalyzeCFG(fn.CFG)
	}
	blockIDs := map[string]int{}
	if topology != nil {
		for id, name := range topology.ReversePostOrderNames() {
			blockIDs[name] = id
		}
	}
	return goFuncRenderPlan{
		fn:          fn,
		topology:    topology,
		blockIDs:    blockIDs,
		deadByBlock: deadByBlock,
		deadNames:   mir.DeadCFGValueNamesFromAnalysis(fn, liveness),
	}, nil
}

func genFuncMIR(fn *mir.FuncDecl) (string, error) {
	if fn != nil && fn.IsExtern {
		return "", fmt.Errorf("go backend does not support extern \"C\" FFI function '%s'; compile with --backend llvm", fn.Name)
	}
	plan, err := buildGoFuncRenderPlan(fn)
	if err != nil {
		return "", err
	}
	return goFuncRenderer{plan: plan}.render()
}

func (r goFuncRenderer) renderSignature() string {
	var b strings.Builder
	b.WriteString("func ")
	b.WriteString(r.plan.fn.Name)
	if len(r.plan.fn.TypeParams) > 0 {
		b.WriteString("[")
		for i, tp := range r.plan.fn.TypeParams {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(tp)
			b.WriteString(" any")
		}
		b.WriteString("]")
	}
	b.WriteString("(")
	allParams := make([]mir.Param, 0, len(r.plan.fn.ClosureCaptures)+len(r.plan.fn.Params))
	allParams = append(allParams, r.plan.fn.ClosureCaptures...)
	allParams = append(allParams, r.plan.fn.Params...)
	for i, p := range allParams {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(p.Name)
		b.WriteString(" ")
		b.WriteString(mapHIRType(p.Type))
	}
	b.WriteString(")")
	if !isHIRVoid(r.plan.fn.ReturnType) {
		b.WriteString(" ")
		b.WriteString(mapHIRType(r.plan.fn.ReturnType))
	}
	b.WriteString(" {\n")
	return b.String()
}

func (r goFuncRenderer) renderSingleBlockBody() (string, bool, error) {
	if r.plan.topology == nil || len(r.plan.topology.ReversePostOrderNames()) != 1 {
		return "", false, nil
	}
	blockName := r.plan.topology.ReversePostOrderNames()[0]
	body, err := genSingleBlockFuncMIR(r.plan.topology.Blocks[blockName], r.plan.deadByBlock[blockName])
	if err != nil {
		return "", true, err
	}
	return body, true, nil
}

func (r goFuncRenderer) renderLocalDecls() string {
	lets := collectCFGLetTypes(r.plan.fn)
	var b strings.Builder
	if len(lets) > 0 {
		names := make([]string, 0, len(lets))
		for name := range lets {
			if _, dead := r.plan.deadNames[name]; dead {
				continue
			}
			names = append(names, name)
		}
		sort.Strings(names)
		readNames := collectCFGReadNames(r.plan.fn)
		for _, name := range names {
			b.WriteString("\tvar ")
			b.WriteString(name)
			b.WriteString(" ")
			b.WriteString(mapHIRType(lets[name]))
			b.WriteString("\n")
			if _, read := readNames[name]; !read {
				b.WriteString("\t_ = ")
				b.WriteString(name)
				b.WriteString("\n")
			}
		}
	}
	return b.String()
}

func (r goFuncRenderer) renderCFGLoop() (string, error) {
	var b strings.Builder
	skipped := map[string]struct{}{}
	for _, name := range r.plan.topology.ReversePostOrderNames() {
		targets, ok := inlineMatchArmTargets(r.plan.topology.Blocks[name].Term, r.plan.topology.Blocks)
		if !ok {
			continue
		}
		for target := range targets {
			skipped[target] = struct{}{}
		}
	}
	b.WriteString("\tgoto ")
	b.WriteString(goCFGLabel(r.plan.blockIDs[r.plan.fn.CFG.Entry]))
	b.WriteString("\n")
	for _, name := range r.plan.topology.ReversePostOrderNames() {
		if _, ok := skipped[name]; ok {
			continue
		}
		blockCode, err := renderGoCFGBlock(goCFGBlockRenderPlan{
			block:       r.plan.topology.Blocks[name],
			blockID:     r.plan.blockIDs[name],
			blockIDs:    r.plan.blockIDs,
			blocks:      r.plan.topology.Blocks,
			deadCFG:     r.plan.deadByBlock[name],
			deadByBlock: r.plan.deadByBlock,
		})
		if err != nil {
			return "", err
		}
		b.WriteString(blockCode)
	}
	return b.String(), nil
}

func inlineMatchArmTargets(term mir.Terminator, blocks map[string]*mir.BasicBlock) (map[string]struct{}, bool) {
	info, ok := mir.TerminatorInfo(term)
	if !ok || info.Kind != "match" || len(info.Arms) == 0 || len(blocks) == 0 {
		return nil, false
	}
	targets := map[string]struct{}{}
	joinTarget := ""
	for _, gv := range mir.GroupMatchTerminatorArms(info.Arms) {
		if len(gv.Arms) != 1 || gv.Arms[0].Guard != nil {
			return nil, false
		}
		target := gv.Arms[0].Target
		block := blocks[target]
		if block == nil {
			return nil, false
		}
		targetInfo, ok := mir.TerminatorInfo(block.Term)
		if !ok || targetInfo.Kind != "jump" || targetInfo.Target == "" {
			return nil, false
		}
		if joinTarget == "" {
			joinTarget = targetInfo.Target
		} else if joinTarget != targetInfo.Target {
			return nil, false
		}
		targets[target] = struct{}{}
	}
	if len(targets) == 0 || joinTarget == "" {
		return nil, false
	}
	return targets, true
}

func (r goFuncRenderer) renderMultiBlockBody() (string, error) {
	loop, err := r.renderCFGLoop()
	if err != nil {
		return "", err
	}
	return r.renderLocalDecls() + loop, nil
}

func (r goFuncRenderer) render() (string, error) {
	var b strings.Builder
	b.WriteString(r.renderSignature())
	if body, ok, err := r.renderSingleBlockBody(); err != nil {
		return "", err
	} else if ok {
		b.WriteString(indent(body))
		b.WriteString("}\n")
		return b.String(), nil
	}
	body, err := r.renderMultiBlockBody()
	if err != nil {
		return "", err
	}
	b.WriteString(body)
	b.WriteString("}\n")
	return b.String(), nil
}

func renderGoCFGBlock(plan goCFGBlockRenderPlan) (string, error) {
	var b strings.Builder
	b.WriteString("\t")
	b.WriteString(goCFGLabel(plan.blockID))
	b.WriteString(":\n")
	for i, instr := range plan.block.Instrs {
		if plan.deadCFG[i] {
			continue
		}
		line, err := genCFGInstrMIR(instr)
		if err != nil {
			return "", err
		}
		b.WriteString(indent(indent(line)))
	}
	term, err := genTerminatorMIR(plan.block.Term, plan.blockIDs, plan.blocks, plan.deadByBlock)
	if err != nil {
		return "", err
	}
	b.WriteString(indent(indent(term)))
	return b.String(), nil
}

func genSingleBlockFuncMIR(block *mir.BasicBlock, deadSynthetic map[int]bool) (string, error) {
	var b strings.Builder
	readNames := map[string]struct{}{}
	collectBasicBlockReadNames(readNames, block, deadSynthetic)
	for i, instr := range block.Instrs {
		line, err := genLinearStmtMIR(instr, deadSynthetic[i])
		if err != nil {
			return "", err
		}
		b.WriteString(line)
		if !deadSynthetic[i] {
			if name, _, ok := mir.NamedValueStmtBinding(instr); ok && name != "_" {
				if _, read := readNames[name]; !read {
					b.WriteString("_ = " + name + "\n")
				}
			}
		}
	}
	term, err := genLinearTerminatorMIR(block.Term, nil)
	if err != nil {
		return "", err
	}
	b.WriteString(term)
	return b.String(), nil
}

func collectCFGReadNames(fn *mir.FuncDecl) map[string]struct{} {
	out := map[string]struct{}{}
	if fn == nil || fn.CFG == nil {
		return out
	}
	for _, blk := range fn.CFG.Blocks {
		collectBasicBlockReadNames(out, blk, nil)
	}
	return out
}

func collectBasicBlockReadNames(out map[string]struct{}, blk *mir.BasicBlock, dead map[int]bool) {
	if blk == nil {
		return
	}
	visitExpr := func(e mir.Expr) {
		mir.WalkExpr(e, func(expr mir.Expr) {
			if id, ok := expr.(*mir.IdentExpr); ok {
				out[id.Name] = struct{}{}
			}
		})
	}
	for i, instr := range blk.Instrs {
		if dead != nil && dead[i] {
			continue
		}
		if info, ok := mir.LinearStmtInfo(instr); ok && info.Target != nil {
			visitExpr(info.Value)
			switch tgt := info.Target.(type) {
			case *mir.FieldAccessExpr:
				visitExpr(tgt.Object)
			case *mir.IndexExpr:
				visitExpr(tgt.Target)
				visitExpr(tgt.Index)
			}
			continue
		}
		mir.WalkStmtExprs(instr, visitExpr)
	}
	mir.WalkTerminatorExprs(blk.Term, visitExpr)
}

func requireMIRCFG(fn *mir.FuncDecl) error {
	if fn == nil {
		return fmt.Errorf("codegen: nil mir function")
	}
	if fn.CFG == nil {
		return fmt.Errorf("codegen: function '%s' missing mir cfg", fn.Name)
	}
	if !mir.HasUniqueCFGBindings(fn) {
		return fmt.Errorf("codegen: function '%s' has non-unique mir cfg bindings", fn.Name)
	}
	return nil
}

func collectCFGLetTypes(fn *mir.FuncDecl) map[string]baztypes.Type {
	return mir.CollectCFGLetTypes(fn)
}

func genCallExprMIRParts(funcName string, args []mir.Expr) (string, error) {
	return goCallExprPlan{funcName: funcName, args: args}.render()
}

func genFieldAccessExprMIRParts(object mir.Expr, field string) (string, error) {
	return goFieldAccessExprPlan{object: object, field: field}.render()
}

func genStructLitExprMIRParts(typeName string, fields []mir.StructLitField) (string, error) {
	return goStructLitExprPlan{typeName: typeName, fields: fields}.render()
}

func genMatchExprMIRParts(subject mir.Expr, arms []mir.MatchExprArm, typ baztypes.Type) (string, error) {
	return goMatchExprPlan{subject: subject, arms: arms, typ: typ}.render()
}

func (p goCallExprPlan) render() (string, error) {
	parts := make([]string, 0, len(p.args))
	for _, a := range p.args {
		s, err := genExprMIR(a)
		if err != nil {
			return "", err
		}
		parts = append(parts, s)
	}
	if (p.funcName == "__arr_len" || p.funcName == "__map_len") && len(parts) == 1 {
		return fmt.Sprintf("int64(len(%s))", parts[0]), nil
	}
	if p.funcName == "push" && len(parts) == 2 {
		return fmt.Sprintf("append(%s, %s)", parts[0], parts[1]), nil
	}
	if p.funcName == "array_fill" && len(parts) == 2 {
		return fmt.Sprintf("__bazic_array_fill(%s, %s)", parts[0], parts[1]), nil
	}
	if p.funcName == "has" && len(parts) == 2 {
		return fmt.Sprintf("__bazic_map_has(%s, %s)", parts[0], parts[1]), nil
	}
	if p.funcName == "delete" && len(parts) == 2 {
		return fmt.Sprintf("delete(%s, %s)", parts[0], parts[1]), nil
	}
	if p.funcName == "keys" && len(parts) == 1 {
		return fmt.Sprintf("__bazic_map_keys(%s)", parts[0]), nil
	}
	target := p.funcName
	if spec, ok := intrinsics.LookupLoweredBuiltin(p.funcName); ok && spec.GoTarget != "" {
		target = spec.GoTarget
	}
	return fmt.Sprintf("%s(%s)", target, strings.Join(parts, ", ")), nil
}

func (p goFieldAccessExprPlan) render() (string, error) {
	base, err := genExprMIR(p.object)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s.%s", base, exportName(p.field)), nil
}

func (p goStructLitExprPlan) render() (string, error) {
	parts := make([]string, 0, len(p.fields))
	ordered := append([]mir.StructLitField{}, p.fields...)
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].Name < ordered[j].Name })
	for _, f := range ordered {
		v, err := genExprMIR(f.Value)
		if err != nil {
			return "", err
		}
		parts = append(parts, fmt.Sprintf("%s: %s", exportName(f.Name), v))
	}
	return fmt.Sprintf("%s{%s}", mapType(ast.Type(p.typeName)), strings.Join(parts, ", ")), nil
}

func (p goMatchExprPlan) render() (string, error) {
	subj, err := genExprMIR(p.subject)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("func() ")
	b.WriteString(mapHIRType(p.typ))
	b.WriteString(" {\n")
	b.WriteString("switch ")
	b.WriteString(subj)
	b.WriteString(" {\n")
	grouped := mir.GroupMatchExprArms(p.arms)
	for _, gv := range grouped {
		b.WriteString("case ")
		b.WriteString(gv.Variant)
		b.WriteString(":\n")
		chain, err := genGuardChainExprMIR(gv.Arms)
		if err != nil {
			return "", err
		}
		b.WriteString(indent(chain))
	}
	b.WriteString("}\n")
	b.WriteString("panic(\"unreachable match\")\n")
	b.WriteString("}()")
	return b.String(), nil
}

func genValueStmtRHSMIR(s mir.Stmt) (string, error) {
	plan, err := buildGoValueStmtRenderPlan(s)
	if err != nil {
		return "", err
	}
	return plan.renderRHS()
}

func genValueStmtAssignMIR(s mir.Stmt) (string, error) {
	plan, err := buildGoValueStmtRenderPlan(s)
	if err != nil {
		return "", err
	}
	return plan.renderAssign()
}

func genValueStmtDeclMIR(s mir.Stmt, dropBinding bool) (string, error) {
	plan, err := buildGoValueStmtRenderPlan(s)
	if err != nil {
		return "", err
	}
	return plan.renderDecl(dropBinding)
}

func genCFGInstrMIR(s mir.Stmt) (string, error) {
	if mir.IsValueStmt(s) {
		return genValueStmtAssignMIR(s)
	}
	plan, err := buildGoLinearStmtRenderPlan(s)
	if err != nil {
		return "", err
	}
	return plan.renderCFG()
}

func genLinearStmtMIR(s mir.Stmt, dropBinding bool) (string, error) {
	if mir.IsValueStmt(s) {
		return genValueStmtDeclMIR(s, dropBinding)
	}
	plan, err := buildGoLinearStmtRenderPlan(s)
	if err != nil {
		return "", err
	}
	return plan.renderLinear(dropBinding)
}

func buildGoValueStmtRenderPlan(s mir.Stmt) (goValueStmtRenderPlan, error) {
	info, ok := mir.ValueStmtInfo(s)
	if !ok {
		return goValueStmtRenderPlan{}, fmt.Errorf("codegen: unsupported mir value statement %T", s)
	}
	return goValueStmtRenderPlan{
		stmt:    s,
		name:    info.Name,
		typ:     info.Type,
		expr:    info.Expr,
		effects: mir.ValueStmtMayHaveSideEffects(s),
	}, nil
}

func (p goValueStmtRenderPlan) renderRHS() (string, error) {
	return genExprMIR(p.expr)
}

func (p goValueStmtRenderPlan) renderAssign() (string, error) {
	rhs, err := p.renderRHS()
	if err != nil {
		return "", err
	}
	if p.name == "_" {
		if !p.effects {
			return "_ = " + rhs + "\n", nil
		}
		return rhs + "\n", nil
	}
	return fmt.Sprintf("%s = %s\n", p.name, rhs), nil
}

func (p goValueStmtRenderPlan) renderDecl(dropBinding bool) (string, error) {
	rhs, err := p.renderRHS()
	if err != nil {
		return "", err
	}
	if p.name == "_" {
		if !p.effects {
			return "_ = " + rhs + "\n", nil
		}
		return rhs + "\n", nil
	}
	if dropBinding {
		if !p.effects {
			return "", nil
		}
		return rhs + "\n", nil
	}
	return fmt.Sprintf("var %s %s = %s\n", p.name, mapHIRType(p.typ), rhs), nil
}

func buildGoLinearStmtRenderPlan(s mir.Stmt) (goLinearStmtRenderPlan, error) {
	info, ok := mir.LinearStmtInfo(s)
	if !ok {
		return goLinearStmtRenderPlan{}, fmt.Errorf("codegen: unsupported linear mir statement %T", s)
	}
	return goLinearStmtRenderPlan{
		stmt: s,
		info: struct {
			Kind   string
			Target mir.Expr
			Value  mir.Expr
		}{Kind: info.Kind, Target: info.Target, Value: info.Value},
	}, nil
}

func (p goLinearStmtRenderPlan) renderAssignExpr() (string, error) {
	rhs, err := genExprMIR(p.info.Value)
	if err != nil {
		return "", err
	}
	target, err := genAssignTargetMIR(p.info.Target)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s = %s\n", target, rhs), nil
}

func (p goLinearStmtRenderPlan) renderExpr() (string, error) {
	e, err := genExprMIR(p.info.Value)
	if err != nil {
		return "", err
	}
	return e + "\n", nil
}

func (p goLinearStmtRenderPlan) renderCFG() (string, error) {
	if p.info.Target != nil {
		return p.renderAssignExpr()
	}
	return p.renderExpr()
}

func (p goLinearStmtRenderPlan) renderLinear(dropBinding bool) (string, error) {
	if p.info.Target != nil {
		return p.renderAssignExpr()
	}
	if dropBinding {
		return "", nil
	}
	return p.renderExpr()
}

func genTerminatorMIR(t mir.Terminator, blockIDs map[string]int, blocks map[string]*mir.BasicBlock, deadByBlock map[string]map[int]bool) (string, error) {
	plan, err := buildGoTerminatorRenderPlan(t, blockIDs, blocks, deadByBlock)
	if err != nil {
		return "", err
	}
	return plan.renderCFG()
}

func genLinearTerminatorMIR(t mir.Terminator, blockIDs map[string]int) (string, error) {
	plan, err := buildGoTerminatorRenderPlan(t, blockIDs, nil, nil)
	if err != nil {
		return "", err
	}
	return plan.renderLinear()
}

func buildGoTerminatorRenderPlan(t mir.Terminator, blockIDs map[string]int, blocks map[string]*mir.BasicBlock, deadByBlock map[string]map[int]bool) (goTerminatorRenderPlan, error) {
	info, ok := mir.TerminatorInfo(t)
	if !ok {
		return goTerminatorRenderPlan{}, fmt.Errorf("codegen: unsupported mir terminator %T", t)
	}
	return goTerminatorRenderPlan{
		term:          t,
		blockIDs:      blockIDs,
		blocks:        blocks,
		deadByBlock:   deadByBlock,
		kind:          info.Kind,
		value:         info.Value,
		cond:          info.Cond,
		subject:       info.Subject,
		target:        info.Target,
		thenTarget:    info.Then,
		elseTarget:    info.Else,
		defaultTarget: info.Default,
		matchArms:     info.Arms,
	}, nil
}

func (p goTerminatorRenderPlan) blockID(name string) (int, error) {
	if name == "" {
		return 0, nil
	}
	id, ok := p.blockIDs[name]
	if !ok {
		return 0, fmt.Errorf("codegen: unknown mir cfg block %q", name)
	}
	return id, nil
}

func (p goTerminatorRenderPlan) renderReturn() (string, error) {
	if p.value == nil {
		return "return\n", nil
	}
	e, err := genExprMIR(p.value)
	if err != nil {
		return "", err
	}
	return "return " + e + "\n", nil
}

func (p goTerminatorRenderPlan) renderJump() (string, error) {
	targetID, err := p.blockID(p.target)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("goto %s\n", goCFGLabel(targetID)), nil
}

func (p goTerminatorRenderPlan) renderCond() (string, error) {
	cond, err := genExprMIR(p.cond)
	if err != nil {
		return "", err
	}
	thenID, err := p.blockID(p.thenTarget)
	if err != nil {
		return "", err
	}
	elseID, err := p.blockID(p.elseTarget)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("if %s {\n\tgoto %s\n}\ngoto %s\n", cond, goCFGLabel(thenID), goCFGLabel(elseID)), nil
}

func (p goTerminatorRenderPlan) renderInlineMatch() (string, bool, error) {
	if len(p.matchArms) == 0 || len(p.blocks) == 0 {
		return "", false, nil
	}
	grouped := mir.GroupMatchTerminatorArms(p.matchArms)
	joinTarget := ""
	for _, gv := range grouped {
		if len(gv.Arms) != 1 || gv.Arms[0].Guard != nil {
			return "", false, nil
		}
		block := p.blocks[gv.Arms[0].Target]
		if block == nil {
			return "", false, nil
		}
		info, ok := mir.TerminatorInfo(block.Term)
		if !ok || info.Kind != "jump" || info.Target == "" {
			return "", false, nil
		}
		if joinTarget == "" {
			joinTarget = info.Target
			continue
		}
		if joinTarget != info.Target {
			return "", false, nil
		}
	}
	if joinTarget == "" {
		return "", false, nil
	}
	subject, err := genExprMIR(p.subject)
	if err != nil {
		return "", false, err
	}
	joinID, err := p.blockID(joinTarget)
	if err != nil {
		return "", false, err
	}
	var b strings.Builder
	b.WriteString("switch ")
	b.WriteString(subject)
	b.WriteString(" {\n")
	for _, gv := range grouped {
		arm := gv.Arms[0]
		block := p.blocks[arm.Target]
		b.WriteString("case ")
		b.WriteString(gv.Variant)
		b.WriteString(":\n")
		for i, instr := range block.Instrs {
			if p.deadByBlock[arm.Target][i] {
				continue
			}
			line, err := genCFGInstrMIR(instr)
			if err != nil {
				return "", false, err
			}
			b.WriteString(indent(line))
		}
		b.WriteString(indent(fmt.Sprintf("goto %s\n", goCFGLabel(joinID))))
	}
	if p.defaultTarget != "" {
		defaultID, err := p.blockID(p.defaultTarget)
		if err != nil {
			return "", false, err
		}
		b.WriteString("default:\n")
		b.WriteString(indent(fmt.Sprintf("goto %s\n", goCFGLabel(defaultID))))
	} else {
		b.WriteString("default:\n")
		b.WriteString(indent("panic(\"unreachable match terminator\")\n"))
	}
	b.WriteString("}\n")
	return b.String(), true, nil
}

func (p goTerminatorRenderPlan) renderMatch() (string, error) {
	if out, ok, err := p.renderInlineMatch(); ok || err != nil {
		return out, err
	}
	subject, err := genExprMIR(p.subject)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("switch ")
	b.WriteString(subject)
	b.WriteString(" {\n")
	grouped := mir.GroupMatchTerminatorArms(p.matchArms)
	for _, gv := range grouped {
		b.WriteString("case ")
		b.WriteString(gv.Variant)
		b.WriteString(":\n")
		chain, err := genGuardChainTerminatorMIR(gv.Arms, p.defaultTarget, p.blockIDs)
		if err != nil {
			return "", err
		}
		b.WriteString(indent(chain))
	}
	if p.defaultTarget != "" {
		defaultID, err := p.blockID(p.defaultTarget)
		if err != nil {
			return "", err
		}
		b.WriteString("default:\n")
		b.WriteString(indent(fmt.Sprintf("goto %s\n", goCFGLabel(defaultID))))
	}
	b.WriteString("}\n")
	b.WriteString("panic(\"unreachable match terminator\")\n")
	return b.String(), nil
}

func (p goTerminatorRenderPlan) renderCFG() (string, error) {
	switch p.kind {
	case "return":
		return p.renderReturn()
	case "jump":
		return p.renderJump()
	case "cond":
		return p.renderCond()
	case "match":
		return p.renderMatch()
	default:
		return "", fmt.Errorf("codegen: unsupported mir terminator %T", p.term)
	}
}

func (p goTerminatorRenderPlan) renderLinear() (string, error) {
	if p.kind != "return" {
		return "", fmt.Errorf("codegen: unsupported single-block mir terminator %T", p.term)
	}
	return p.renderReturn()
}

func genExprMIR(e mir.Expr) (string, error) {
	return goExprRenderPlan{expr: e}.render()
}

func genAtomicExprMIR(e mir.Expr) (string, bool, error) {
	return goAtomicExprPlan{expr: e}.render()
}

func (p goAtomicExprPlan) render() (string, bool, error) {
	switch ex := p.expr.(type) {
	case *mir.IdentExpr:
		return ex.Name, true, nil
	case *mir.IntExpr:
		return fmt.Sprintf("int64(%s)", strconv.FormatInt(ex.Value, 10)), true, nil
	case *mir.FloatExpr:
		return strconv.FormatFloat(ex.Value, 'f', -1, 64), true, nil
	case *mir.BoolExpr:
		if ex.Value {
			return "true", true, nil
		}
		return "false", true, nil
	case *mir.StringExpr:
		return strconv.Quote(ex.Value), true, nil
	case *mir.NilExpr:
		return "", true, fmt.Errorf("codegen: nil literal is unsupported; semantic validation should reject it")
	case *mir.ZeroExpr:
		return fmt.Sprintf("*new(%s)", mapHIRType(ex.Type)), true, nil
	default:
		return "", false, nil
	}
}

func (p goExprRenderPlan) render() (string, error) {
	if out, ok, err := genAtomicExprMIR(p.expr); ok || err != nil {
		return out, err
	}
	switch ex := p.expr.(type) {
	case *mir.UnaryExpr:
		return p.renderUnary(ex)
	case *mir.BinaryExpr:
		return p.renderBinary(ex)
	case *mir.CallExpr:
		return genCallExprMIRParts(ex.Func, ex.Args)
	case *mir.FieldAccessExpr:
		return genFieldAccessExprMIRParts(ex.Object, ex.Field)
	case *mir.StructLitExpr:
		return genStructLitExprMIRParts(ex.TypeName, ex.Fields)
	case *mir.ArrayLitExpr:
		elems := make([]string, 0, len(ex.Elements))
		for _, el := range ex.Elements {
			s, err := genExprMIR(el)
			if err != nil {
				return "", err
			}
			elems = append(elems, s)
		}
		return fmt.Sprintf("[]%s{%s}", mapHIRType(ex.ElemType), strings.Join(elems, ", ")), nil
	case *mir.MapLitExpr:
		entries := make([]string, 0, len(ex.Entries))
		for _, entry := range ex.Entries {
			k, err := genExprMIR(entry.Key)
			if err != nil {
				return "", err
			}
			v, err := genExprMIR(entry.Value)
			if err != nil {
				return "", err
			}
			entries = append(entries, fmt.Sprintf("%s: %s", k, v))
		}
		return fmt.Sprintf("map[%s]%s{%s}", mapHIRType(ex.KeyType), mapHIRType(ex.ValueType), strings.Join(entries, ", ")), nil
	case *mir.IndexExpr:
		target, err := genExprMIR(ex.Target)
		if err != nil {
			return "", err
		}
		idx, err := genExprMIR(ex.Index)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%s[%s]", target, idx), nil
	case *mir.SliceExpr:
		target, err := genExprMIR(ex.Target)
		if err != nil {
			return "", err
		}
		startStr := ""
		if ex.Start != nil {
			startStr, err = genExprMIR(ex.Start)
			if err != nil {
				return "", err
			}
		}
		endStr := ""
		if ex.End != nil {
			endStr, err = genExprMIR(ex.End)
			if err != nil {
				return "", err
			}
		}
		return fmt.Sprintf("%s[%s:%s]", target, startStr, endStr), nil
	case *mir.MatchExpr:
		return genMatchExprMIRParts(ex.Subject, ex.Arms, ex.Type)
	case *mir.FuncRefExpr:
		return ex.Name, nil
	case *mir.IndirectCallExpr:
		callee, err := genExprMIR(ex.Callee)
		if err != nil {
			return "", err
		}
		args := make([]string, 0, len(ex.Args))
		for _, a := range ex.Args {
			s, err := genExprMIR(a)
			if err != nil {
				return "", err
			}
			args = append(args, s)
		}
		return fmt.Sprintf("(%s)(%s)", callee, strings.Join(args, ", ")), nil
	case *mir.ClosureExpr:
		return genClosureExprMIR(ex)
	default:
		return "", fmt.Errorf("codegen: unsupported mir expression")
	}
}

func (p goExprRenderPlan) renderUnary(ex *mir.UnaryExpr) (string, error) {
	r, err := genExprMIR(ex.Right)
	if err != nil {
		return "", err
	}
	op := ex.Op
	if op == "~" {
		op = "^"
	}
	return fmt.Sprintf("(%s%s)", op, r), nil
}

func (p goExprRenderPlan) renderBinary(ex *mir.BinaryExpr) (string, error) {
	l, err := genExprMIR(ex.Left)
	if err != nil {
		return "", err
	}
	r, err := genExprMIR(ex.Right)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("(%s %s %s)", l, ex.Op, r), nil
}

func genAssignTargetMIR(e mir.Expr) (string, error) {
	return goAssignTargetPlan{expr: e}.render()
}

func (p goAssignTargetPlan) render() (string, error) {
	switch ex := p.expr.(type) {
	case *mir.IdentExpr:
		return ex.Name, nil
	case *mir.FieldAccessExpr, *mir.IndexExpr:
		return genExprMIR(ex)
	default:
		return "", fmt.Errorf("codegen: invalid mir assignment target")
	}
}

func genClosureExprMIR(ex *mir.ClosureExpr) (string, error) {
	fnRef := ex.FuncName
	if len(ex.TypeArgs) > 0 {
		targs := make([]string, 0, len(ex.TypeArgs))
		for _, ta := range ex.TypeArgs {
			targs = append(targs, mapHIRType(ta))
		}
		fnRef = fmt.Sprintf("%s[%s]", fnRef, strings.Join(targs, ", "))
	}
	if len(ex.Captures) == 0 {
		return fnRef, nil
	}
	paramTypes, retType, ok := baztypes.FuncParts(baztypes.ToAST(ex.Type))
	if !ok {
		return "", fmt.Errorf("codegen: invalid closure function type %s", ex.Type)
	}
	capParams := make([]string, 0, len(ex.Captures))
	capArgs := make([]string, 0, len(ex.Captures))
	callArgs := make([]string, 0, len(ex.Captures)+len(paramTypes))
	for i, capExpr := range ex.Captures {
		s, err := genExprMIR(capExpr)
		if err != nil {
			return "", err
		}
		capName := fmt.Sprintf("__cap_%d", i)
		capType := "any"
		if i < len(ex.CaptureTypes) {
			capType = mapHIRType(ex.CaptureTypes[i])
		}
		capParams = append(capParams, fmt.Sprintf("%s %s", capName, capType))
		capArgs = append(capArgs, s)
		callArgs = append(callArgs, capName)
	}
	userParams := make([]string, 0, len(paramTypes))
	for i, pt := range paramTypes {
		argName := fmt.Sprintf("__arg_%d", i)
		userParams = append(userParams, fmt.Sprintf("%s %s", argName, mapType(pt)))
		callArgs = append(callArgs, argName)
	}
	retSig := ""
	callStmt := fmt.Sprintf("%s(%s)", fnRef, strings.Join(callArgs, ", "))
	if retType != ast.TypeVoid {
		retSig = " " + mapType(retType)
		callStmt = "return " + callStmt
	}
	fnGoType := mapHIRType(ex.Type)
	return fmt.Sprintf("func(%s) %s { return func(%s)%s { %s } }(%s)",
		strings.Join(capParams, ", "),
		fnGoType,
		strings.Join(userParams, ", "),
		retSig,
		callStmt,
		strings.Join(capArgs, ", "),
	), nil
}

func mapType(t ast.Type) string {
	switch t {
	case ast.TypeInt:
		return "int64"
	case ast.TypeFloat:
		return "float64"
	case ast.TypeBool:
		return "bool"
	case ast.TypeString:
		return "string"
	case ast.TypeVoid:
		return ""
	case ast.TypeAny:
		return "any"
	default:
		if params, ret, ok := baztypes.FuncParts(t); ok {
			mappedParams := make([]string, 0, len(params))
			for _, p := range params {
				mappedParams = append(mappedParams, mapType(p))
			}
			if ret == ast.TypeVoid {
				return fmt.Sprintf("func(%s)", strings.Join(mappedParams, ", "))
			}
			return fmt.Sprintf("func(%s) %s", strings.Join(mappedParams, ", "), mapType(ret))
		}
		if base, args, ok := baztypes.SplitGenericTypeStrings(string(t)); ok {
			if base == "Array" && len(args) == 1 {
				return "[]" + mapType(ast.Type(args[0]))
			}
			if base == "Map" && len(args) == 2 {
				return fmt.Sprintf("map[%s]%s", mapType(ast.Type(args[0])), mapType(ast.Type(args[1])))
			}
			mapped := make([]string, 0, len(args))
			for _, a := range args {
				mapped = append(mapped, mapType(ast.Type(a)))
			}
			return fmt.Sprintf("%s[%s]", base, strings.Join(mapped, ", "))
		}
		return string(t)
	}
}

func mapHIRType(t baztypes.Type) string {
	return mapType(baztypes.ToAST(t))
}

func isHIRVoid(t baztypes.Type) bool {
	return baztypes.ToAST(t) == ast.TypeVoid
}

func exportName(name string) string {
	if name == "" {
		return name
	}
	r := []rune(name)
	if r[0] >= 'a' && r[0] <= 'z' {
		r[0] = r[0] - 32
	}
	return string(r)
}

func indent(s string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		lines[i] = "\t" + line
	}
	return strings.Join(lines, "\n")
}

func genGuardChainExprMIR(arms []mir.MatchExprArm) (string, error) {
	return goGuardedMatchExprPlan{arms: arms}.render()
}

func (p goGuardedMatchExprPlan) render() (string, error) {
	var b strings.Builder
	unguarded := -1
	for i, arm := range p.arms {
		if arm.Guard == nil {
			unguarded = i
			break
		}
	}
	for i, arm := range p.arms {
		if arm.Guard == nil {
			continue
		}
		cond, err := genExprMIR(arm.Guard)
		if err != nil {
			return "", err
		}
		val, err := genExprMIR(arm.Value)
		if err != nil {
			return "", err
		}
		if i == 0 {
			b.WriteString("if ")
		} else {
			b.WriteString("else if ")
		}
		b.WriteString(cond)
		b.WriteString(" {\n")
		b.WriteString("\treturn ")
		b.WriteString(val)
		b.WriteString("\n")
		b.WriteString("} ")
	}
	if unguarded >= 0 {
		if len(p.arms) > 0 && p.arms[0].Guard != nil {
			b.WriteString("else {\n")
			b.WriteString("\treturn ")
		} else {
			b.WriteString("return ")
		}
		val, err := genExprMIR(p.arms[unguarded].Value)
		if err != nil {
			return "", err
		}
		b.WriteString(val)
		if len(p.arms) > 0 && p.arms[0].Guard != nil {
			b.WriteString("\n}\n")
		} else {
			b.WriteString("\n")
		}
	}
	return b.String(), nil
}

func genGuardChainTerminatorMIR(arms []mir.MatchTerminatorArm, defaultTarget string, blockIDs map[string]int) (string, error) {
	return goGuardedMatchTerminatorPlan{arms: arms, defaultTarget: defaultTarget, blockIDs: blockIDs}.render()
}

func (p goGuardedMatchTerminatorPlan) render() (string, error) {
	var b strings.Builder
	unguarded := -1
	for i, arm := range p.arms {
		if arm.Guard == nil {
			unguarded = i
			break
		}
	}
	for i, arm := range p.arms {
		if arm.Guard == nil {
			continue
		}
		cond, err := genExprMIR(arm.Guard)
		if err != nil {
			return "", err
		}
		if i == 0 {
			b.WriteString("if ")
		} else {
			b.WriteString("else if ")
		}
		targetID, ok := p.blockIDs[arm.Target]
		if !ok {
			return "", fmt.Errorf("codegen: unknown mir cfg block %q", arm.Target)
		}
		b.WriteString(cond)
		b.WriteString(" {\n")
		b.WriteString("\tgoto ")
		b.WriteString(goCFGLabel(targetID))
		b.WriteString("\n")
		b.WriteString("} ")
	}
	if unguarded >= 0 {
		targetID, ok := p.blockIDs[p.arms[unguarded].Target]
		if !ok {
			return "", fmt.Errorf("codegen: unknown mir cfg block %q", p.arms[unguarded].Target)
		}
		if len(p.arms) > 0 && p.arms[0].Guard != nil {
			b.WriteString("else {\n")
		}
		b.WriteString("\tgoto ")
		b.WriteString(goCFGLabel(targetID))
		b.WriteString("\n")
		if len(p.arms) > 0 && p.arms[0].Guard != nil {
			b.WriteString("}\n")
		}
		return b.String(), nil
	}
	if p.defaultTarget != "" {
		defaultID, ok := p.blockIDs[p.defaultTarget]
		if !ok {
			return "", fmt.Errorf("codegen: unknown mir cfg block %q", p.defaultTarget)
		}
		if len(p.arms) > 0 {
			b.WriteString("else {\n")
			b.WriteString("\tgoto ")
			b.WriteString(goCFGLabel(defaultID))
			b.WriteString("\n")
			b.WriteString("}\n")
		} else {
			b.WriteString("goto ")
			b.WriteString(goCFGLabel(defaultID))
			b.WriteString("\n")
		}
	}
	return b.String(), nil
}

func goCFGLabel(id int) string {
	return fmt.Sprintf("__bazic_block_%d", id)
}
