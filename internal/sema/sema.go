package sema

import (
	"fmt"
	"sort"
	"strings"

	"baziclang/internal/ast"
	"baziclang/internal/diag"
	"baziclang/internal/intrinsics"
	"baziclang/internal/source"
	baztypes "baziclang/internal/types"
)

type FuncSig struct {
	TypeParams      []string
	TypeParamBounds map[string]baztypes.Type
	Params          []baztypes.Type
	ParamNames      []string
	ParamDefaults   []ast.Expr
	Ret             baztypes.Type
	PackageID       string
	Public          bool
	InternalName    string
}

type StructSig struct {
	TypeParams      []string
	TypeParamBounds map[string]baztypes.Type
	Fields          map[string]baztypes.Type
	PackageID       string
	Public          bool
	InternalName    string
}

type InterfaceMethodSig struct {
	Params []baztypes.Type
	Ret    baztypes.Type
}

type InterfaceSig struct {
	Methods map[string]InterfaceMethodSig
	PackageID string
	Public    bool
	InternalName string
}

type EnumSig struct {
	Variants     map[string]bool
	Payloads     map[string][]ast.Type
	HasPayloads  bool
	PackageID    string
	Public       bool
	InternalName string
}

type closureFrame struct {
	baseScopeDepth int
	captures       []ast.CaptureVar
	captureSet     map[string]ast.Type
}

type Checker struct {
	functions  map[string]FuncSig
	packageFunctions map[string]map[string]FuncSig
	structs    map[string]StructSig
	packageStructs map[string]map[string]StructSig
	internalStructs map[string]StructSig
	interfaces map[string]InterfaceSig
	packageInterfaces map[string]map[string]InterfaceSig
	internalInterfaces map[string]InterfaceSig
	enums      map[string]EnumSig
	packageEnums map[string]map[string]EnumSig
	internalEnums map[string]EnumSig
	globals    map[string]GlobalSymbol
	packageGlobals map[string]map[string]GlobalSymbol
	imports    map[string]map[string]importBinding
	bareImports map[string]map[string]bool
	impls      []ast.ImplDecl
	scopes     *scopeStack
	currentFn      ast.Type
	currentFnDecl  *ast.FuncDecl
	currentPackage string
	loopDepth      int
	closureStack   []*closureFrame
	mainDecl       *ast.FuncDecl
	allowNoMain    bool
	fnTypes        map[string]bool
}

type GlobalSymbol struct {
	Type      ast.Type
	Const     bool
	PackageID string
	Public    bool
	InternalName string
}

type importBinding struct {
	TargetPackageID string
	ExplicitAlias   bool
}

type varInfo struct {
	typ      ast.Type
	used     bool
	declSpan source.Span
	isConst bool
}

func funcSig(params []ast.Type, ret ast.Type) FuncSig {
	return FuncSig{Params: astTypesToStructured(params), Ret: baztypes.MustParse(ret), Public: true}
}

func genericFuncSig(typeParams []string, bounds map[string]ast.Type, params []ast.Type, ret ast.Type) FuncSig {
	return FuncSig{
		TypeParams:      append([]string{}, typeParams...),
		TypeParamBounds: astTypeMapToStructured(bounds),
		Params:          astTypesToStructured(params),
		Ret:             baztypes.MustParse(ret),
		Public:          true,
	}
}

func structSig(typeParams []string, bounds map[string]ast.Type, fields map[string]ast.Type) StructSig {
	return StructSig{
		TypeParams:      append([]string{}, typeParams...),
		TypeParamBounds: astTypeMapToStructured(bounds),
		Fields:          astTypeMapToStructured(fields),
		Public:          true,
	}
}

func interfaceMethodSig(params []ast.Type, ret ast.Type) InterfaceMethodSig {
	return InterfaceMethodSig{Params: astTypesToStructured(params), Ret: baztypes.MustParse(ret)}
}

func astTypesToStructured(in []ast.Type) []baztypes.Type {
	if in == nil {
		return nil
	}
	out := make([]baztypes.Type, 0, len(in))
	for _, t := range in {
		out = append(out, baztypes.MustParse(t))
	}
	return out
}

func astTypeMapToStructured(in map[string]ast.Type) map[string]baztypes.Type {
	if in == nil {
		return nil
	}
	out := make(map[string]baztypes.Type, len(in))
	for k, v := range in {
		if v == "" {
			out[k] = baztypes.Type{}
			continue
		}
		out[k] = baztypes.MustParse(v)
	}
	return out
}

func structuredTypeToAST(t baztypes.Type) ast.Type {
	if t.Kind == baztypes.KindInvalid && t.Name == "" && len(t.Args) == 0 {
		return ""
	}
	return baztypes.ToAST(t)
}

func structuredTypeMapToAST(in map[string]baztypes.Type) map[string]ast.Type {
	if in == nil {
		return nil
	}
	out := make(map[string]ast.Type, len(in))
	for k, v := range in {
		out[k] = structuredTypeToAST(v)
	}
	return out
}

func NewLibrary() *Checker {
	c := New()
	c.allowNoMain = true
	return c
}

func New() *Checker {
	c := &Checker{
		functions:  map[string]FuncSig{},
		packageFunctions: map[string]map[string]FuncSig{},
		structs:    map[string]StructSig{},
		packageStructs: map[string]map[string]StructSig{},
		internalStructs: map[string]StructSig{},
		interfaces: map[string]InterfaceSig{},
		packageInterfaces: map[string]map[string]InterfaceSig{},
		internalInterfaces: map[string]InterfaceSig{},
		enums:      map[string]EnumSig{},
		packageEnums: map[string]map[string]EnumSig{},
		internalEnums: map[string]EnumSig{},
		globals:    map[string]GlobalSymbol{},
		packageGlobals: map[string]map[string]GlobalSymbol{},
		imports:    map[string]map[string]importBinding{},
		bareImports: map[string]map[string]bool{},
		scopes:     newScopeStack(),
		fnTypes:    map[string]bool{},
	}
	for _, fn := range intrinsics.FunctionSpecs(nil) {
		c.functions[fn.Name] = funcSig(fn.Params, fn.Ret)
	}
	c.functions["push"] = genericFuncSig(
		[]string{"T"},
		nil,
		[]ast.Type{ast.Type("Array[T]"), ast.Type("T")},
		ast.Type("Array[T]"),
	)
	c.functions["array_fill"] = genericFuncSig(
		[]string{"T"},
		nil,
		[]ast.Type{ast.TypeInt, ast.Type("T")},
		ast.Type("Array[T]"),
	)
	return c
}

func (c *Checker) diagAt(span source.Span, format string, args ...any) error {
	return diag.New("type error", fmt.Sprintf(format, args...), span)
}

func (c *Checker) nodeError(node ast.Node, format string, args ...any) error {
	if node == nil {
		return diag.New("type error", fmt.Sprintf(format, args...), source.Span{})
	}
	return c.diagAt(node.Span(), format, args...)
}

func (c *Checker) fieldError(span source.Span, format string, args ...any) error {
	return c.diagAt(span, format, args...)
}

type checkPass struct {
	name string
	run  func(*Checker, *ast.Program) error
}

type typeLookupStatus int

const (
	typeLookupMissing typeLookupStatus = iota
	typeLookupFound
	typeLookupAmbiguous
)

func (c *Checker) Check(p *ast.Program) error {
	c.collectImportRefs(p)
	passes := []checkPass{
		{name: "collect declarations", run: (*Checker).collectDecls},
		{name: "collect globals", run: (*Checker).collectGlobals},
		{name: "validate entry points", run: (*Checker).validateProgramShape},
		{name: "check functions", run: (*Checker).checkFunctions},
		{name: "check impls", run: (*Checker).checkProgramImpls},
	}
	for _, pass := range passes {
		if err := pass.run(c, p); err != nil {
			return err
		}
	}
	return nil
}

func (c *Checker) collectImportRefs(p *ast.Program) {
	c.imports = map[string]map[string]importBinding{}
	c.bareImports = map[string]map[string]bool{}
	if p == nil {
		return
	}
	for _, ref := range p.Imports {
		if ref.OwnerPackageID == "" || ref.Alias == "" || ref.TargetPackageID == "" {
			continue
		}
		byOwner := c.imports[ref.OwnerPackageID]
		if byOwner == nil {
			byOwner = map[string]importBinding{}
			c.imports[ref.OwnerPackageID] = byOwner
		}
		byOwner[ref.Alias] = importBinding{TargetPackageID: ref.TargetPackageID, ExplicitAlias: ref.ExplicitAlias}
		if ref.BareAllowed {
			bare := c.bareImports[ref.OwnerPackageID]
			if bare == nil {
				bare = map[string]bool{}
				c.bareImports[ref.OwnerPackageID] = bare
			}
			bare[ref.TargetPackageID] = true
		}
	}
}

func (c *Checker) collectDecls(p *ast.Program) error {
	return newDeclCollector(c).run(p)
}

func (c *Checker) collectGlobals(p *ast.Program) error {
	return newGlobalCollector(c).run(p)
}

func (c *Checker) validateProgramShape(_ *ast.Program) error {
	return newProgramShapeValidator(c).run(nil)
}

func (c *Checker) checkFunctions(p *ast.Program) error {
	return newFunctionPass(c).run(p)
}

func (c *Checker) checkProgramImpls(_ *ast.Program) error {
	return newImplPass(c).run(nil)
}

func (c *Checker) validateTypeParamBounds() error {
	for name, sig := range c.structs {
		if err := c.validateStructBounds(name, sig); err != nil {
			return err
		}
	}
	for _, byPkg := range c.packageStructs {
		for name, sig := range byPkg {
			if err := c.validateStructBounds(name, sig); err != nil {
				return err
			}
		}
	}
	for name, sig := range c.functions {
		if err := c.validateFuncBounds(name, sig); err != nil {
			return err
		}
	}
	for _, byPkg := range c.packageFunctions {
		for name, sig := range byPkg {
			if err := c.validateFuncBounds(name, sig); err != nil {
				return err
			}
		}
	}
	return nil
}

func (c *Checker) validateStructBounds(name string, sig StructSig) error {
	prevPackage := c.currentPackage
	c.currentPackage = sig.PackageID
	defer func() { c.currentPackage = prevPackage }()
	for tp, bound := range sig.TypeParamBounds {
		rawBound := structuredTypeToAST(bound)
		if rawBound == "" {
			continue
		}
		if _, ok := c.resolveInterface(string(rawBound)); ok != typeLookupFound {
			return fmt.Errorf("type error: unknown interface '%s' bound for struct '%s' type param '%s'", rawBound, name, tp)
		}
	}
	return nil
}

func (c *Checker) validateFuncBounds(name string, sig FuncSig) error {
	prevPackage := c.currentPackage
	c.currentPackage = sig.PackageID
	defer func() { c.currentPackage = prevPackage }()
	for tp, bound := range sig.TypeParamBounds {
		rawBound := structuredTypeToAST(bound)
		if rawBound == "" {
			continue
		}
		if _, ok := c.resolveInterface(string(rawBound)); ok != typeLookupFound {
			return fmt.Errorf("type error: unknown interface '%s' bound for function '%s' type param '%s'", rawBound, name, tp)
		}
	}
	return nil
}

func (c *Checker) validateMainSignature() error {
	var sig FuncSig
	var ok bool
	if c.mainDecl != nil && c.mainDecl.PackageID != "" {
		if byPkg := c.packageFunctions[c.mainDecl.PackageID]; byPkg != nil {
			sig, ok = byPkg["main"]
		}
	} else {
		sig, ok = c.functions["main"]
	}
	if !ok {
		if byPkg := c.packageFunctions["main"]; byPkg != nil {
			sig, ok = byPkg["main"]
		}
	}
	if !ok {
		return c.nodeError(c.mainDecl, "missing main signature")
	}
	if len(sig.TypeParams) != 0 {
		return c.nodeError(c.mainDecl, "'main' cannot be generic")
	}
	if len(sig.Params) != 0 {
		return c.nodeError(c.mainDecl, "'main' must not take parameters")
	}
	if structuredTypeToAST(sig.Ret) != ast.TypeVoid {
		return c.nodeError(c.mainDecl, "'main' must return void")
	}
	return nil
}

func (c *Checker) checkFunc(fn *ast.FuncDecl) error {
	return newFuncChecker(c, fn).run()
}

func (c *Checker) checkStmt(s ast.Stmt) error {
	switch st := s.(type) {
	case *ast.LetStmt:
		var expected ast.Type = ast.TypeInvalid
		if st.Type != ast.TypeInvalid {
			canon, err := c.canonicalizeTypeRef(st.Type, c.fnTypes, false)
			if err != nil {
				return err
			}
			st.Type = canon
			expected = canon
		}
		t, err := c.exprTypeWithExpected(st.Init, expected)
		if err != nil {
			return err
		}
		if st.Type == ast.TypeInvalid {
			st.Type = t
			canon, err := c.canonicalizeTypeRef(st.Type, c.fnTypes, false)
			if err != nil {
				return err
			}
			st.Type = canon
		}
		if st.Type != t && st.Type != ast.TypeAny {
			return c.nodeError(st, "variable '%s' expected %s but got %s", st.Name, st.Type, t)
		}
		return c.declare(st.Name, st.Type, st.IsConst, st.Span())
	case *ast.AssignStmt:
		targetType, err := c.typeOfAssignTarget(st.Target)
		if err != nil {
			return err
		}
		if root, ok := rootIdent(st.Target); ok {
			if _, isConst, ok := c.resolveVar(root, false); ok && isConst {
				return c.nodeError(st, "cannot assign to const '%s'", root)
			}
			if c.isCapturedOuterLocal(root) {
				return c.nodeError(st, "cannot assign to captured variable '%s' inside closure", root)
			}
		}
		rhs, err := c.exprTypeWithExpected(st.Value, targetType)
		if err != nil {
			return err
		}
		if st.Op != "" {
			if targetType != rhs {
				return c.nodeError(st, "operator '%s=' requires matching operands (%s and %s)", st.Op, targetType, rhs)
			}
			switch st.Op {
			case "+":
				if targetType != ast.TypeInt && targetType != ast.TypeFloat && targetType != ast.TypeString {
					return c.nodeError(st, "invalid operands for '+=' (%s)", targetType)
				}
			case "-", "*", "/":
				if targetType != ast.TypeInt && targetType != ast.TypeFloat {
					return c.nodeError(st, "invalid operands for '%s=' (%s)", st.Op, targetType)
				}
			case "%":
				if targetType != ast.TypeInt {
					return c.nodeError(st, "'%%=' only supports int, got %s", targetType)
				}
			default:
				return c.nodeError(st, "unsupported compound assignment operator '%s='", st.Op)
			}
			return nil
		}
		if targetType != rhs && targetType != ast.TypeAny {
			return c.nodeError(st, "cannot assign %s to '%s' (%s)", rhs, formatAssignTargetName(st.Target), targetType)
		}
		return nil
	case *ast.IfStmt:
		cond, err := c.exprType(st.Cond)
		if err != nil {
			return err
		}
		if cond != ast.TypeBool {
			return c.nodeError(st.Cond, "if condition must be bool, got %s", cond)
		}
		if err := c.checkBlock(st.Then); err != nil {
			return err
		}
		if st.Else != nil {
			if err := c.checkBlock(st.Else); err != nil {
				return err
			}
		}
		return nil
	case *ast.WhileStmt:
		cond, err := c.exprType(st.Cond)
		if err != nil {
			return err
		}
		if cond != ast.TypeBool {
			return c.nodeError(st.Cond, "while condition must be bool, got %s", cond)
		}
		c.loopDepth++
		err = c.checkBlock(st.Body)
		c.loopDepth--
		return err
	case *ast.ForInStmt:
		var itemType ast.Type
		if st.RangeStart != nil {
			startType, err := c.exprType(st.RangeStart)
			if err != nil {
				return err
			}
			if startType != ast.TypeInt {
				return c.nodeError(st.RangeStart, "for range start must be int, got %s", startType)
			}
			endType, err := c.exprType(st.RangeEnd)
			if err != nil {
				return err
			}
			if endType != ast.TypeInt {
				return c.nodeError(st.RangeEnd, "for range end must be int, got %s", endType)
			}
			itemType = ast.TypeInt
		} else {
			iterType, err := c.exprType(st.Iterable)
			if err != nil {
				return err
			}
			elemType, ok := baztypes.ArrayElem(iterType)
			if !ok {
				return c.nodeError(st.Iterable, "for-in requires an array or integer range, got %s", iterType)
			}
			itemType = elemType
		}
		st.ItemType = itemType
		c.pushScope()
		if err := c.declare(st.ItemName, itemType, true, st.Span()); err != nil {
			_ = c.popScope()
			return err
		}
		c.loopDepth++
		for _, bodyStmt := range st.Body.Stmts {
			if err := c.checkStmt(bodyStmt); err != nil {
				c.loopDepth--
				_ = c.popScope()
				return err
			}
		}
		c.loopDepth--
		return c.popScope()
	case *ast.BreakStmt:
		if c.loopDepth == 0 {
			return c.nodeError(st, "'break' is only allowed inside a loop")
		}
		return nil
	case *ast.ContinueStmt:
		if c.loopDepth == 0 {
			return c.nodeError(st, "'continue' is only allowed inside a loop")
		}
		return nil
	case *ast.MatchStmt:
		return c.checkMatchStmt(st)
	case *ast.ReturnStmt:
		if st.Value == nil {
			if c.currentFn != ast.TypeVoid {
				return c.nodeError(st, "return value required for function returning %s", c.currentFn)
			}
			return nil
		}
		t, err := c.exprTypeWithExpected(st.Value, c.currentFn)
		if err != nil {
			return err
		}
		if t != c.currentFn && c.currentFn != ast.TypeAny {
			return c.nodeError(st, "return type mismatch, expected %s got %s", c.currentFn, t)
		}
		return nil
	case *ast.ExprStmt:
		_, err := c.exprType(st.Expr)
		return err
	default:
		return c.nodeError(s, "unsupported statement")
	}
}

func (c *Checker) typeOfAssignTarget(target ast.Expr) (ast.Type, error) {
	switch t := target.(type) {
	case *ast.IdentExpr:
		typ, _, ok := c.resolveVar(t.Name, false)
		if !ok {
			return ast.TypeInvalid, c.nodeError(t, "unknown variable '%s'%s", t.Name, c.suggestVisibleName(t.Name))
		}
		return typ, nil
	case *ast.FieldAccessExpr:
		if idx, isIdx := t.Object.(*ast.IndexExpr); isIdx {
			if targetType, err := c.exprType(idx.Target); err == nil && baztypes.IsMap(targetType) {
				return ast.TypeInvalid, c.nodeError(t, "cannot assign directly to struct field of map entry; copy, modify, and reassign the map entry")
			}
		}
		return c.exprType(t)
	case *ast.IndexExpr:
		return c.exprType(t)
	default:
		return ast.TypeInvalid, c.nodeError(target, "invalid assignment target")
	}
}

func rootIdent(target ast.Expr) (string, bool) {
	switch t := target.(type) {
	case *ast.IdentExpr:
		return t.Name, true
	case *ast.FieldAccessExpr:
		return rootIdent(t.Object)
	case *ast.IndexExpr:
		return rootIdent(t.Target)
	default:
		return "", false
	}
}

func formatAssignTargetName(target ast.Expr) string {
	switch t := target.(type) {
	case *ast.IdentExpr:
		return t.Name
	case *ast.FieldAccessExpr:
		return formatAssignTargetName(t.Object) + "." + t.Field
	case *ast.IndexExpr:
		return formatAssignTargetName(t.Target) + "[...]"
	default:
		return "target"
	}
}

func (c *Checker) checkMatchStmt(st *ast.MatchStmt) error {
	enumName, enumSig, err := c.resolveMatchSubjectEnum(st.Subject)
	if err != nil {
		return err
	}
	st.SubjectEnum = firstNonEmpty(enumSig.InternalName, enumName)
	unguarded := map[string]bool{}
	wildcardIdx := -1
	for i := range st.Arms {
		arm := &st.Arms[i]
		if wildcardIdx >= 0 {
			return c.diagAt(arm.Range, "unreachable match arm after wildcard '_'")
		}
		if arm.Variant == "_" {
			if len(arm.Bindings) > 0 {
				return c.diagAt(arm.Range, "wildcard match arm '_' cannot have bindings")
			}
			if arm.Guard != nil {
				return c.nodeError(arm.Guard, "wildcard match arm '_' cannot have a guard")
			}
			wildcardIdx = i
			if err := c.checkBlock(arm.Body); err != nil {
				return err
			}
			continue
		}
		variant, err := c.validateMatchVariant(enumName, enumSig, unguarded, arm.Variant, arm.Guard, arm.Range)
		if err != nil {
			return err
		}
		arm.Variant = variant
		payloadTypes := enumSig.Payloads[variant]
		if len(arm.Bindings) != len(payloadTypes) {
			if len(payloadTypes) == 0 {
				return c.diagAt(arm.Range, "enum variant '%s' has no payload fields to bind", variant)
			}
			return c.diagAt(arm.Range, "enum variant '%s' expects %d payload bindings, got %d", variant, len(payloadTypes), len(arm.Bindings))
		}
		c.pushScope()
		seenBind := map[string]bool{}
		for j, bName := range arm.Bindings {
			if bName == "_" {
				continue
			}
			if seenBind[bName] {
				_ = c.popScope()
				return c.diagAt(arm.Range, "duplicate pattern binding '%s' in match arm", bName)
			}
			seenBind[bName] = true
			if err := c.declare(bName, payloadTypes[j], true, arm.Range); err != nil {
				_ = c.popScope()
				return err
			}
		}
		if arm.Guard != nil {
			t, err := c.exprType(arm.Guard)
			if err != nil {
				_ = c.popScope()
				return err
			}
			if t != ast.TypeBool {
				_ = c.popScope()
				return c.nodeError(arm.Guard, "match guard must be bool, got %s", t)
			}
		}
		if err := c.checkBlock(arm.Body); err != nil {
			_ = c.popScope()
			return err
		}
		if err := c.popScope(); err != nil {
			return err
		}
	}
	if wildcardIdx >= 0 {
		missing := collectMissingEnumVariants(enumSig.Variants, unguarded)
		st.Arms[wildcardIdx].WildcardVariants = missing
		for _, v := range missing {
			unguarded[v] = true
		}
	}
	if err := ensureMatchExhaustive(enumName, enumSig.Variants, unguarded); err != nil {
		return err
	}
	return nil
}

func (c *Checker) checkBlock(b *ast.BlockStmt) error {
	c.pushScope()
	for _, s := range b.Stmts {
		if err := c.checkStmt(s); err != nil {
			_ = c.popScope()
			return err
		}
	}
	return c.popScope()
}

func (c *Checker) exprTypeWithExpected(e ast.Expr, expected ast.Type) (ast.Type, error) {
	if lit, ok := e.(*ast.ArrayLitExpr); ok && len(lit.Elements) == 0 && expected != ast.TypeInvalid {
		if elemType, ok := baztypes.ArrayElem(expected); ok {
			lit.ElemType = elemType
			return baztypes.Array(elemType), nil
		}
	}
	return c.exprType(e)
}

func (c *Checker) exprType(e ast.Expr) (ast.Type, error) {
	switch ex := e.(type) {
	case *ast.IntExpr:
		return ast.TypeInt, nil
	case *ast.FloatExpr:
		return ast.TypeFloat, nil
	case *ast.BoolExpr:
		return ast.TypeBool, nil
	case *ast.StringExpr:
		return ast.TypeString, nil
	case *ast.NilExpr:
		return ast.TypeInvalid, c.nodeError(ex, "'nil' is not a value in Bazic; use Option[T], Result[T,E], or Error with explicit state")
	case *ast.IdentExpr:
		if t, ok := c.resolve(ex.Name, true); ok {
			if g, status := c.resolveGlobalSymbol(ex.Name); status == typeLookupFound && c.isEnumVariantLiteral(ex.Name, g) {
				if enumSig, es := c.resolveEnum(string(t)); es == typeLookupFound && enumSig.HasPayloads {
					if pts := enumSig.Payloads[ex.Name]; len(pts) > 0 {
						return ast.TypeInvalid, c.nodeError(ex, "enum variant '%s' requires %d payload arguments", ex.Name, len(pts))
					}
					ex.EnumType = firstNonEmpty(enumSig.InternalName, string(t))
				}
				return t, nil
			}
			if g, status := c.resolveGlobalSymbol(ex.Name); status == typeLookupFound && g.InternalName != "" && !c.isEnumVariantLiteral(ex.Name, g) {
				ex.Resolved = g.InternalName
			}
			return t, nil
		}
		if sig, status := c.resolveFunction(ex.Name); status == typeLookupFound {
			if len(sig.TypeParams) > 0 {
				return ast.TypeInvalid, c.nodeError(ex, "generic function '%s' cannot be used as a first-class value", ex.Name)
			}
			if isBuiltinFuncName(ex.Name) {
				return ast.TypeInvalid, c.nodeError(ex, "builtin function '%s' cannot be used directly as a value; wrap it in a closure", ex.Name)
			}
			params := make([]ast.Type, 0, len(sig.Params))
			for _, pt := range sig.Params {
				params = append(params, structuredTypeToAST(pt))
			}
			fnType := baztypes.Func(params, structuredTypeToAST(sig.Ret))
			ex.IsFuncRef = true
			ex.Resolved = firstNonEmpty(sig.InternalName, ex.Name)
			ex.FuncType = fnType
			return fnType, nil
		}
		return ast.TypeInvalid, c.nodeError(ex, "unknown identifier '%s'%s", ex.Name, c.suggestVisibleName(ex.Name))
	case *ast.StructLitExpr:
		canonType, err := c.canonicalizeTypeRef(ast.Type(ex.TypeName), c.fnTypes, false)
		if err != nil {
			return ast.TypeInvalid, c.nodeError(ex, "%s", err.Error())
		}
		ex.TypeName = string(canonType)
		base, args, _ := splitGenericType(string(ex.TypeName))
		if base == "" {
			base = ex.TypeName
		}
		sig, status := c.resolveStruct(base)
		if status == typeLookupAmbiguous {
			return ast.TypeInvalid, c.nodeError(ex, "ambiguous struct '%s'; qualify or disambiguate the package source", ex.TypeName)
		}
		if status != typeLookupFound {
			return ast.TypeInvalid, c.nodeError(ex, "unknown struct '%s'", ex.TypeName)
		}
		mapping, err := bindTypeParams(sig.TypeParams, args)
		if err != nil {
			return ast.TypeInvalid, c.nodeError(ex, "%s", err.Error())
		}
		for tp, bound := range sig.TypeParamBounds {
			rawBound := structuredTypeToAST(bound)
			if rawBound == "" {
				continue
			}
			if actual, ok := mapping[tp]; ok {
				if err := c.requireImplements(actual, rawBound); err != nil {
					return ast.TypeInvalid, c.nodeError(ex, "type argument '%s' does not satisfy bound %s: %v", actual, rawBound, err)
				}
			}
		}
		seen := map[string]bool{}
		for _, field := range ex.Fields {
			rawExpected, ok := sig.Fields[field.Name]
			if !ok {
				return ast.TypeInvalid, c.fieldError(field.Range, "unknown field '%s' on struct '%s'%s", field.Name, ex.TypeName, suggestNameSuffix(field.Name, mapKeys(sig.Fields)))
			}
			expected := substType(structuredTypeToAST(rawExpected), mapping)
			vt, err := c.exprTypeWithExpected(field.Value, expected)
			if err != nil {
				return ast.TypeInvalid, err
			}
			if vt != expected && expected != ast.TypeAny {
				return ast.TypeInvalid, c.fieldError(field.Range, "field '%s' on '%s' expected %s got %s", field.Name, ex.TypeName, expected, vt)
			}
			seen[field.Name] = true
		}
		for name := range sig.Fields {
			if !seen[name] {
				return ast.TypeInvalid, c.nodeError(ex, "missing field '%s' in struct literal '%s'", name, ex.TypeName)
			}
		}
		return canonType, nil
	case *ast.FieldAccessExpr:
		if pkg, ok := ex.Object.(*ast.IdentExpr); ok {
			if _, imported := c.resolveImportedPackage(pkg.Name); imported {
				if t, _, ok := c.resolveQualifiedGlobal(pkg.Name, ex.Field); ok {
					if byPkg, ok := c.packageGlobals[c.imports[c.currentPackage][pkg.Name].TargetPackageID]; ok {
						if g, ok := byPkg[ex.Field]; ok {
							ex.ResolvedGlobal = g.InternalName
						}
					}
					return t, nil
				}
				return ast.TypeInvalid, c.nodeError(ex, "package '%s' has no public value '%s'", pkg.Name, ex.Field)
			}
			if t, _, ok := c.resolveQualifiedGlobal(pkg.Name, ex.Field); ok {
				return t, nil
			}
		}
		objType, err := c.exprType(ex.Object)
		if err != nil {
			return ast.TypeInvalid, err
		}
		base, args, _ := splitGenericType(string(objType))
		if base == "" {
			base = string(objType)
		}
		sig, status := c.resolveStruct(base)
		if status == typeLookupAmbiguous {
			return ast.TypeInvalid, c.nodeError(ex, "ambiguous struct type '%s'; qualify or disambiguate the package source", objType)
		}
		if status != typeLookupFound {
			return ast.TypeInvalid, c.nodeError(ex, "field access requires struct type, got %s", objType)
		}
		mapping, err := bindTypeParams(sig.TypeParams, args)
		if err != nil {
			return ast.TypeInvalid, err
		}
		rawField, ok := sig.Fields[ex.Field]
		if !ok {
			return ast.TypeInvalid, c.nodeError(ex, "struct '%s' has no field '%s'%s", objType, ex.Field, suggestNameSuffix(ex.Field, mapKeys(sig.Fields)))
		}
		return substType(structuredTypeToAST(rawField), mapping), nil
	case *ast.UnaryExpr:
		r, err := c.exprType(ex.Right)
		if err != nil {
			return ast.TypeInvalid, err
		}
		switch ex.Op {
		case "-":
			if r == ast.TypeInt || r == ast.TypeFloat {
				return r, nil
			}
			return ast.TypeInvalid, c.nodeError(ex, "unary '-' requires numeric type")
		case "!":
			if r == ast.TypeBool {
				return ast.TypeBool, nil
			}
			return ast.TypeInvalid, c.nodeError(ex, "unary '!' requires bool")
		case "~":
			if r == ast.TypeInt {
				return ast.TypeInt, nil
			}
			return ast.TypeInvalid, c.nodeError(ex, "bitwise '~' requires int, got %s", r)
		}
		return ast.TypeInvalid, c.nodeError(ex, "unsupported unary operator '%s'", ex.Op)
	case *ast.BinaryExpr:
		l, err := c.exprType(ex.Left)
		if err != nil {
			return ast.TypeInvalid, err
		}
		r, err := c.exprType(ex.Right)
		if err != nil {
			return ast.TypeInvalid, err
		}
		switch ex.Op {
		case "+", "-", "*", "/", "%":
			if l != r {
				return ast.TypeInvalid, c.nodeError(ex, "operator '%s' requires matching operands", ex.Op)
			}
			if ex.Op == "+" && l == ast.TypeString {
				return ast.TypeString, nil
			}
			if l == ast.TypeInt || l == ast.TypeFloat {
				if ex.Op == "%" && l != ast.TypeInt {
					return ast.TypeInvalid, fmt.Errorf("type error: '%%' only supports int")
				}
				return l, nil
			}
			return ast.TypeInvalid, c.nodeError(ex, "invalid operands for '%s'", ex.Op)
		case "==", "!=":
			if l != r {
				return ast.TypeInvalid, c.nodeError(ex, "comparison requires same types")
			}
			if baztypes.IsArray(l) {
				return ast.TypeInvalid, c.nodeError(ex, "arrays cannot be compared directly with '%s'", ex.Op)
			}
			if baztypes.IsMap(l) {
				return ast.TypeInvalid, c.nodeError(ex, "maps cannot be compared directly with '%s'", ex.Op)
			}
			if baztypes.IsFunc(l) {
				return ast.TypeInvalid, c.nodeError(ex, "functions cannot be compared directly with '%s'", ex.Op)
			}
			if enumSig, status := c.resolveEnum(string(l)); status == typeLookupFound && enumSig.HasPayloads {
				return ast.TypeInvalid, c.nodeError(ex, "tagged payload enum '%s' cannot be compared directly with '%s'; use match", l, ex.Op)
			}
			return ast.TypeBool, nil
		case "<", "<=", ">", ">=":
			if l != r || (l != ast.TypeInt && l != ast.TypeFloat && l != ast.TypeString) {
				return ast.TypeInvalid, c.nodeError(ex, "invalid operands for comparison")
			}
			return ast.TypeBool, nil
		case "&&", "||":
			if l == ast.TypeBool && r == ast.TypeBool {
				return ast.TypeBool, nil
			}
			return ast.TypeInvalid, c.nodeError(ex, "logical operators require bool")
		case "&", "|", "^", "<<", ">>":
			if l == ast.TypeInt && r == ast.TypeInt {
				return ast.TypeInt, nil
			}
			return ast.TypeInvalid, c.nodeError(ex, "bitwise operator '%s' requires int operands, got %s and %s", ex.Op, l, r)
		}
		return ast.TypeInvalid, c.nodeError(ex, "unsupported operator '%s'", ex.Op)
	case *ast.CallExpr:
		if ex.CalleeExpr != nil {
			calleeType, err := c.exprType(ex.CalleeExpr)
			if err != nil {
				return ast.TypeInvalid, err
			}
			return c.checkIndirectCallWithType(ex, calleeType)
		}
		if ex.Receiver != nil {
			if pkg, ok := ex.Receiver.(*ast.IdentExpr); ok {
				if _, imported := c.resolveImportedPackage(pkg.Name); imported {
					if sig, ok := c.resolveQualifiedFunction(pkg.Name, ex.Method); ok {
						visibleName := ex.Method
						ex.Callee = firstNonEmpty(sig.InternalName, ex.Method)
						ex.Receiver = nil
						ex.Method = ""
						if err := c.normalizeCallArgs(ex, visibleName, sig, 0); err != nil {
							return ast.TypeInvalid, err
						}
						return c.checkCallExpr(visibleName, ex.Args, sig)
					}
					return ast.TypeInvalid, c.nodeError(ex, "package '%s' has no public function '%s'", pkg.Name, ex.Method)
				}
				if sig, ok := c.resolveQualifiedFunction(pkg.Name, ex.Method); ok {
					visibleName := ex.Method
					ex.Callee = firstNonEmpty(sig.InternalName, ex.Method)
					ex.Receiver = nil
					ex.Method = ""
					if err := c.normalizeCallArgs(ex, visibleName, sig, 0); err != nil {
						return ast.TypeInvalid, err
					}
					return c.checkCallExpr(visibleName, ex.Args, sig)
				}
			}
			receiverType, err := c.exprType(ex.Receiver)
			if err != nil {
				return ast.TypeInvalid, err
			}
			if fieldType, ok := c.lookupStructFieldType(receiverType, ex.Method); ok && baztypes.IsFunc(fieldType) {
				ex.CalleeExpr = &ast.FieldAccessExpr{
					NodeInfo: ex.NodeInfo,
					Object:   ex.Receiver,
					Field:    ex.Method,
				}
				ex.Receiver = nil
				ex.Method = ""
				return c.checkIndirectCallWithType(ex, fieldType)
			}
			if builtinRet, handled, err := c.rewriteBuiltinMethod(ex, receiverType); handled {
				return builtinRet, err
			}
			base, _, ok := splitGenericType(string(receiverType))
			if !ok {
				base = string(receiverType)
			}
			resolvedName := fmt.Sprintf("%s_%s", base, ex.Method)
			sig, status := c.resolveFunction(resolvedName)
			if status == typeLookupAmbiguous {
				return ast.TypeInvalid, c.nodeError(ex, "method '%s' on '%s' is ambiguous across packages", ex.Method, receiverType)
			}
			if status != typeLookupFound {
				if _, hidden := c.resolveHiddenFunction(resolvedName); hidden {
					return ast.TypeInvalid, c.nodeError(ex, "method '%s' on '%s' is not public in this package", ex.Method, receiverType)
				}
				return ast.TypeInvalid, c.nodeError(ex, "unknown method '%s' on '%s'%s (expected function '%s')", ex.Method, receiverType, c.suggestMethodName(base, ex.Method), resolvedName)
			}
			ex.Callee = firstNonEmpty(sig.InternalName, resolvedName)
			ex.Args = append([]ast.Expr{ex.Receiver}, ex.Args...)
			ex.Receiver = nil
			ex.Method = ""
			if err := c.normalizeCallArgs(ex, resolvedName, sig, 1); err != nil {
				return ast.TypeInvalid, err
			}
			return c.checkCallExpr(resolvedName, ex.Args, sig)
		}
		if ex.Callee == "len" && len(ex.Args) == 1 {
			argType, err := c.exprType(ex.Args[0])
			if err != nil {
				return ast.TypeInvalid, err
			}
			if baztypes.IsArray(argType) || baztypes.IsMap(argType) || argType == ast.TypeString {
				return ast.TypeInt, nil
			}
			return ast.TypeInvalid, c.nodeError(ex.Args[0], "len expects string, array, or map, got %s", argType)
		}
		if ex.Callee == "has" && len(ex.Args) == 2 {
			mapType, err := c.exprType(ex.Args[0])
			if err != nil {
				return ast.TypeInvalid, err
			}
			kType, _, ok := baztypes.MapParts(mapType)
			if !ok {
				return ast.TypeInvalid, c.nodeError(ex.Args[0], "has expects map as first argument, got %s", mapType)
			}
			keyArgType, err := c.exprTypeWithExpected(ex.Args[1], kType)
			if err != nil {
				return ast.TypeInvalid, err
			}
			if keyArgType != kType {
				return ast.TypeInvalid, c.nodeError(ex.Args[1], "has key expected %s, got %s", kType, keyArgType)
			}
			return ast.TypeBool, nil
		}
		if ex.Callee == "delete" && len(ex.Args) == 2 {
			mapType, err := c.exprType(ex.Args[0])
			if err != nil {
				return ast.TypeInvalid, err
			}
			kType, _, ok := baztypes.MapParts(mapType)
			if !ok {
				return ast.TypeInvalid, c.nodeError(ex.Args[0], "delete expects map as first argument, got %s", mapType)
			}
			keyArgType, err := c.exprTypeWithExpected(ex.Args[1], kType)
			if err != nil {
				return ast.TypeInvalid, err
			}
			if keyArgType != kType {
				return ast.TypeInvalid, c.nodeError(ex.Args[1], "delete key expected %s, got %s", kType, keyArgType)
			}
			return ast.TypeVoid, nil
		}
		if ex.Callee == "keys" && len(ex.Args) == 1 {
			mapType, err := c.exprType(ex.Args[0])
			if err != nil {
				return ast.TypeInvalid, err
			}
			kType, _, ok := baztypes.MapParts(mapType)
			if !ok {
				return ast.TypeInvalid, c.nodeError(ex.Args[0], "keys expects map, got %s", mapType)
			}
			return baztypes.Array(kType), nil
		}
		if g, status := c.resolveGlobalSymbol(ex.Callee); status == typeLookupFound && c.isEnumVariantLiteral(ex.Callee, g) {
			if enumSig, es := c.resolveEnum(string(g.Type)); es == typeLookupFound {
				pts := enumSig.Payloads[ex.Callee]
				if len(pts) == 0 {
					return ast.TypeInvalid, c.nodeError(ex, "enum variant '%s' takes no payload arguments", ex.Callee)
				}
				if len(ex.Args) != len(pts) {
					return ast.TypeInvalid, c.nodeError(ex, "enum variant '%s' expects %d payload arguments, got %d", ex.Callee, len(pts), len(ex.Args))
				}
				for i, arg := range ex.Args {
					at, err := c.exprTypeWithExpected(arg, pts[i])
					if err != nil {
						return ast.TypeInvalid, err
					}
					if at != pts[i] && pts[i] != ast.TypeAny {
						return ast.TypeInvalid, c.nodeError(arg, "enum variant '%s' payload %d expected %s, got %s", ex.Callee, i+1, pts[i], at)
					}
				}
				enumTypeName := firstNonEmpty(enumSig.InternalName, string(g.Type))
				ex.EnumType = enumTypeName
				ex.EnumVariant = ex.Callee
				return ast.Type(enumTypeName), nil
			}
		}
		if varType, ok := c.resolve(ex.Callee, true); ok {
			if !baztypes.IsFunc(varType) {
				return ast.TypeInvalid, c.nodeError(ex, "cannot call non-function variable '%s' of type %s", ex.Callee, varType)
			}
			ident := &ast.IdentExpr{NodeInfo: ex.NodeInfo, Name: ex.Callee}
			if g, status := c.resolveGlobalSymbol(ex.Callee); status == typeLookupFound && g.InternalName != "" {
				ident.Resolved = g.InternalName
			}
			ex.CalleeExpr = ident
			ex.Callee = ""
			return c.checkIndirectCallWithType(ex, varType)
		}
		sig, status := c.resolveFunction(ex.Callee)
		if status == typeLookupAmbiguous {
			return ast.TypeInvalid, c.nodeError(ex, "function '%s' is ambiguous across packages", ex.Callee)
		}
		if status != typeLookupFound {
			if _, hidden := c.resolveHiddenFunction(ex.Callee); hidden {
				return ast.TypeInvalid, c.nodeError(ex, "function '%s' is not public in this package", ex.Callee)
			}
			return ast.TypeInvalid, c.nodeError(ex, "unknown function '%s'%s", ex.Callee, c.suggestVisibleFunctionName(ex.Callee))
		}
		visibleName := ex.Callee
		ex.Callee = firstNonEmpty(sig.InternalName, ex.Callee)
		if err := c.normalizeCallArgs(ex, visibleName, sig, 0); err != nil {
			return ast.TypeInvalid, err
		}
		return c.checkCallExpr(visibleName, ex.Args, sig)
	case *ast.ArrayLitExpr:
		if len(ex.Elements) == 0 {
			if ex.ElemType != "" && ex.ElemType != ast.TypeInvalid {
				canon, err := c.canonicalizeTypeRef(ex.ElemType, c.fnTypes, false)
				if err != nil {
					return ast.TypeInvalid, err
				}
				ex.ElemType = canon
				return baztypes.Array(canon), nil
			}
			return ast.TypeInvalid, c.nodeError(ex, "empty array literal requires an explicit element type")
		}
		elemType, err := c.exprType(ex.Elements[0])
		if err != nil {
			return ast.TypeInvalid, err
		}
		for i := 1; i < len(ex.Elements); i++ {
			t, err := c.exprTypeWithExpected(ex.Elements[i], elemType)
			if err != nil {
				return ast.TypeInvalid, err
			}
			if t != elemType {
				return ast.TypeInvalid, c.nodeError(ex.Elements[i], "array element %d expected %s, got %s", i, elemType, t)
			}
		}
		ex.ElemType = elemType
		return baztypes.Array(elemType), nil
	case *ast.MapLitExpr:
		kType, err := c.canonicalizeTypeRef(ex.KeyType, c.fnTypes, false)
		if err != nil {
			return ast.TypeInvalid, err
		}
		if !c.isValidMapKeyType(kType, c.fnTypes) {
			return ast.TypeInvalid, c.nodeError(ex, "map key type '%s' must be int, float, bool, string, or enum", kType)
		}
		vType, err := c.canonicalizeTypeRef(ex.ValueType, c.fnTypes, false)
		if err != nil {
			return ast.TypeInvalid, err
		}
		ex.KeyType = kType
		ex.ValueType = vType
		for i := range ex.Entries {
			kt, err := c.exprTypeWithExpected(ex.Entries[i].Key, kType)
			if err != nil {
				return ast.TypeInvalid, err
			}
			if kt != kType {
				return ast.TypeInvalid, c.nodeError(ex.Entries[i].Key, "map key expected %s, got %s", kType, kt)
			}
			vt, err := c.exprTypeWithExpected(ex.Entries[i].Value, vType)
			if err != nil {
				return ast.TypeInvalid, err
			}
			if vt != vType {
				return ast.TypeInvalid, c.nodeError(ex.Entries[i].Value, "map value expected %s, got %s", vType, vt)
			}
		}
		return baztypes.Map(kType, vType), nil
	case *ast.SliceExpr:
		targetType, err := c.exprType(ex.Target)
		if err != nil {
			return ast.TypeInvalid, err
		}
		if targetType != ast.TypeString && !baztypes.IsArray(targetType) {
			return ast.TypeInvalid, c.nodeError(ex.Target, "cannot slice non-array/non-string type %s", targetType)
		}
		if ex.Start != nil {
			st, err := c.exprType(ex.Start)
			if err != nil {
				return ast.TypeInvalid, err
			}
			if st != ast.TypeInt {
				return ast.TypeInvalid, c.nodeError(ex.Start, "slice start index must be int, got %s", st)
			}
		}
		if ex.End != nil {
			et, err := c.exprType(ex.End)
			if err != nil {
				return ast.TypeInvalid, err
			}
			if et != ast.TypeInt {
				return ast.TypeInvalid, c.nodeError(ex.End, "slice end index must be int, got %s", et)
			}
		}
		return targetType, nil
	case *ast.IndexExpr:
		targetType, err := c.exprType(ex.Target)
		if err != nil {
			return ast.TypeInvalid, err
		}
		if elemType, ok := baztypes.ArrayElem(targetType); ok {
			idxType, err := c.exprType(ex.Index)
			if err != nil {
				return ast.TypeInvalid, err
			}
			if idxType != ast.TypeInt {
				return ast.TypeInvalid, c.nodeError(ex.Index, "array index must be int, got %s", idxType)
			}
			return elemType, nil
		}
		if kType, vType, ok := baztypes.MapParts(targetType); ok {
			keyType, err := c.exprTypeWithExpected(ex.Index, kType)
			if err != nil {
				return ast.TypeInvalid, err
			}
			if keyType != kType {
				return ast.TypeInvalid, c.nodeError(ex.Index, "map key expected %s, got %s", kType, keyType)
			}
			return vType, nil
		}
		return ast.TypeInvalid, c.nodeError(ex.Target, "cannot index into non-array type %s", targetType)
	case *ast.FuncLitExpr:
		return c.checkFuncLitExpr(ex)
	case *ast.AwaitExpr:
		taskType, err := c.exprType(ex.Expr)
		if err != nil {
			return ast.TypeInvalid, err
		}
		base, args, ok := splitGenericType(string(taskType))
		if !ok || base != "Task" || len(args) != 1 {
			return ast.TypeInvalid, c.nodeError(ex, "'await' requires a Task[T] expression, got %s", taskType)
		}
		ex.ResultType = ast.Type(args[0])
		return ex.ResultType, nil
	case *ast.TryExpr:
		resType, err := c.exprType(ex.Expr)
		if err != nil {
			return ast.TypeInvalid, err
		}
		base, args, ok := splitGenericType(string(resType))
		if !ok || base != "Result" || len(args) != 2 {
			return ast.TypeInvalid, c.nodeError(ex, "'?' requires a Result[T, E] expression, got %s", resType)
		}
		retBase, retArgs, retOk := splitGenericType(string(c.currentFn))
		if !retOk || retBase != "Result" || len(retArgs) != 2 {
			return ast.TypeInvalid, c.nodeError(ex, "'?' can only be used in a function returning Result[_, %s], got %s", args[1], c.currentFn)
		}
		if args[1] != retArgs[1] {
			return ast.TypeInvalid, c.nodeError(ex, "'?' error type mismatch: expression has error %s, enclosing function returns error %s", args[1], retArgs[1])
		}
		ex.ResultType = resType
		ex.OkType = ast.Type(args[0])
		ex.ErrType = ast.Type(args[1])
		ex.ReturnType = c.currentFn
		ex.ReturnOkType = ast.Type(retArgs[0])
		return ex.OkType, nil
	case *ast.MatchExpr:
		enumName, enumSig, err := c.resolveMatchSubjectEnum(ex.Subject)
		if err != nil {
			return ast.TypeInvalid, err
		}
		ex.SubjectEnum = firstNonEmpty(enumSig.InternalName, enumName)
		unguarded := map[string]bool{}
		armType := ast.TypeInvalid
		wildcardIdx := -1
		for i := range ex.Arms {
			arm := &ex.Arms[i]
			if wildcardIdx >= 0 {
				return ast.TypeInvalid, c.diagAt(arm.Range, "unreachable match arm after wildcard '_'")
			}
			var payloadTypes []ast.Type
			if arm.Variant == "_" {
				if len(arm.Bindings) > 0 {
					return ast.TypeInvalid, c.diagAt(arm.Range, "wildcard match arm '_' cannot have bindings")
				}
				if arm.Guard != nil {
					return ast.TypeInvalid, c.nodeError(arm.Guard, "wildcard match arm '_' cannot have a guard")
				}
				wildcardIdx = i
			} else {
				variant, err := c.validateMatchVariant(enumName, enumSig, unguarded, arm.Variant, arm.Guard, arm.Range)
				if err != nil {
					return ast.TypeInvalid, err
				}
				arm.Variant = variant
				payloadTypes = enumSig.Payloads[variant]
				if len(arm.Bindings) != len(payloadTypes) {
					if len(payloadTypes) == 0 {
						return ast.TypeInvalid, c.diagAt(arm.Range, "enum variant '%s' has no payload fields to bind", variant)
					}
					return ast.TypeInvalid, c.diagAt(arm.Range, "enum variant '%s' expects %d payload bindings, got %d", variant, len(payloadTypes), len(arm.Bindings))
				}
			}
			c.pushScope()
			seenBind := map[string]bool{}
			for j, bName := range arm.Bindings {
				if bName == "_" {
					continue
				}
				if seenBind[bName] {
					_ = c.popScope()
					return ast.TypeInvalid, c.diagAt(arm.Range, "duplicate pattern binding '%s' in match arm", bName)
				}
				seenBind[bName] = true
				if err := c.declare(bName, payloadTypes[j], true, arm.Range); err != nil {
					_ = c.popScope()
					return ast.TypeInvalid, err
				}
			}
			if arm.Guard != nil {
				t, err := c.exprType(arm.Guard)
				if err != nil {
					_ = c.popScope()
					return ast.TypeInvalid, err
				}
				if t != ast.TypeBool {
					_ = c.popScope()
					return ast.TypeInvalid, c.nodeError(arm.Guard, "match guard must be bool, got %s", t)
				}
			}
			t, err := c.exprType(arm.Value)
			if err != nil {
				_ = c.popScope()
				return ast.TypeInvalid, err
			}
			if err := c.popScope(); err != nil {
				return ast.TypeInvalid, err
			}
			if armType == ast.TypeInvalid {
				armType = t
				continue
			}
			if armType != t {
				return ast.TypeInvalid, c.fieldError(arm.Range, "match expression arm type mismatch, expected %s got %s", armType, t)
			}
		}
		if wildcardIdx >= 0 {
			missing := collectMissingEnumVariants(enumSig.Variants, unguarded)
			ex.Arms[wildcardIdx].WildcardVariants = missing
			for _, v := range missing {
				unguarded[v] = true
			}
		}
		if err := ensureMatchExhaustive(enumName, enumSig.Variants, unguarded); err != nil {
			return ast.TypeInvalid, err
		}
		if armType == ast.TypeInvalid {
			return ast.TypeInvalid, c.nodeError(ex, "match expression must have at least one arm")
		}
		ex.ResolvedType = armType
		return armType, nil
	default:
		return ast.TypeInvalid, c.nodeError(e, "unsupported expression")
	}
}

func (c *Checker) resolveMatchSubjectEnum(subject ast.Expr) (string, EnumSig, error) {
	subjectType, err := c.exprType(subject)
	if err != nil {
		return "", EnumSig{}, err
	}
	enumName := string(subjectType)
	enumSig, status := c.resolveEnum(enumName)
	if status == typeLookupAmbiguous {
		return "", EnumSig{}, c.nodeError(subject, "match subject enum '%s' is ambiguous across packages", subjectType)
	}
	if status != typeLookupFound {
		return "", EnumSig{}, c.nodeError(subject, "match subject must be enum, got %s", subjectType)
	}
	return enumName, enumSig, nil
}

func (c *Checker) validateMatchVariant(enumName string, enumSig EnumSig, unguarded map[string]bool, variant string, guard ast.Expr, span source.Span) (string, error) {
	variant, err := c.normalizeMatchVariant(enumName, enumSig, variant, span)
	if err != nil {
		return "", err
	}
	variants := enumSig.Variants
	if !variants[variant] {
		return "", c.diagAt(span, "unknown variant '%s' for enum '%s'", variant, enumName)
	}
	if guard == nil {
		if unguarded[variant] {
			return "", c.diagAt(span, "duplicate match arm for variant '%s'", variant)
		}
		unguarded[variant] = true
		return variant, nil
	}
	if unguarded[variant] {
		return "", c.nodeError(guard, "guarded match arm must appear before unguarded arm for variant '%s'", variant)
	}
	return variant, nil
}

func (c *Checker) normalizeMatchVariant(enumName string, enumSig EnumSig, variant string, span source.Span) (string, error) {
	if !strings.Contains(variant, ".") {
		return variant, nil
	}
	parts := strings.Split(variant, ".")
	if len(parts) < 2 {
		return variant, nil
	}
	alias := strings.Join(parts[:len(parts)-1], ".")
	base := parts[len(parts)-1]
	targetPkg, ok := c.resolveImportedPackage(alias)
	if !ok || targetPkg != enumSig.PackageID {
		return "", c.diagAt(span, "match arm variant '%s' does not belong to enum '%s'", variant, enumName)
	}
	return base, nil
}

func ensureMatchExhaustive(enumName string, variants map[string]bool, seen map[string]bool) error {
	missing := make([]string, 0, len(variants))
	for v := range variants {
		if !seen[v] {
			missing = append(missing, v)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return fmt.Errorf("type error: non-exhaustive match for enum '%s'; missing unguarded variants: %s", enumName, strings.Join(missing, ", "))
	}
	return nil
}

func (c *Checker) checkCallExpr(name string, args []ast.Expr, sig FuncSig) (ast.Type, error) {
	if len(args) != len(sig.Params) {
		return ast.TypeInvalid, c.nodeError(firstArgNode(args), "function '%s' expects %d args, got %d", name, len(sig.Params), len(args))
	}
	mapping := map[string]ast.Type{}
	typeParams := typeParamSet(sig.TypeParams)
	for i, arg := range args {
		expected := sig.Params[i]
		rawExpected := structuredTypeToAST(expected)
		if canonExpected, err := c.canonicalizeTypeRef(rawExpected, typeParams, false); err == nil {
			rawExpected = canonExpected
		}
		var at ast.Type
		var err error
		if len(sig.TypeParams) == 0 {
			at, err = c.exprTypeWithExpected(arg, rawExpected)
		} else {
			at, err = c.exprType(arg)
		}
		if err != nil {
			return ast.TypeInvalid, err
		}
		if rawExpected == ast.TypeAny {
			continue
		}
		if !unifyTypeParams(rawExpected, at, mapping, sig.TypeParams) {
			return ast.TypeInvalid, c.nodeError(arg, "arg %d to '%s' expected %s got %s", i+1, name, rawExpected, at)
		}
	}
	ret := structuredTypeToAST(sig.Ret)
	if len(mapping) > 0 {
		ret = substType(ret, mapping)
	}
	if canonRet, err := c.canonicalizeTypeRef(ret, typeParams, ret == ast.TypeVoid); err == nil {
		ret = canonRet
	}
	if err := c.validateTypeParamBoundsForMapping(structuredTypeMapToAST(sig.TypeParamBounds), mapping, name); err != nil {
		return ast.TypeInvalid, err
	}
	for _, tp := range sig.TypeParams {
		if _, bound := mapping[tp]; !bound && typeContainsParam(ret, tp) {
			return ast.TypeInvalid, diag.New("type error", fmt.Sprintf("could not infer return type for generic function '%s'", name), source.Span{})
		}
	}
	return ret, nil
}

func unifyTypeParams(expected ast.Type, actual ast.Type, mapping map[string]ast.Type, params []string) bool {
	return baztypes.Unify(expected, actual, mapping, params)
}

func (c *Checker) validateTypeParamBoundsForMapping(bounds map[string]ast.Type, mapping map[string]ast.Type, owner string) error {
	if bounds == nil {
		return nil
	}
	for tp, bound := range bounds {
		if bound == "" {
			continue
		}
		actual, ok := mapping[tp]
		if !ok {
			return fmt.Errorf("type error: could not infer type argument '%s' for '%s'", tp, owner)
		}
		if err := c.requireImplements(actual, bound); err != nil {
			return fmt.Errorf("type error: type argument '%s' for '%s' does not satisfy bound %s: %w", tp, owner, bound, err)
		}
	}
	return nil
}

func (c *Checker) requireImplements(t ast.Type, iface ast.Type) error {
	base, ok := baztypes.Base(t)
	if ok {
		t = ast.Type(base)
	}
	_, structStatus := c.resolveStruct(string(t))
	if structStatus == typeLookupAmbiguous {
		return fmt.Errorf("'%s' is an ambiguous struct type", t)
	}
	if structStatus != typeLookupFound {
		return fmt.Errorf("'%s' is not a struct type", t)
	}
	if !c.hasImpl(t, string(iface)) {
		return fmt.Errorf("'%s' does not implement '%s'", t, iface)
	}
	return nil
}

func (c *Checker) hasImpl(structType ast.Type, iface string) bool {
	base, ok := baztypes.Base(structType)
	if ok {
		structType = ast.Type(base)
	}
	for _, impl := range c.impls {
		implBase, ok := baztypes.Base(impl.StructType)
		if ok {
			if implBase == string(structType) && impl.InterfaceName == iface {
				return true
			}
			continue
		}
		if impl.StructType == structType && impl.InterfaceName == iface {
			return true
		}
	}
	return false
}

func (c *Checker) checkImpls() error {
	for _, impl := range c.impls {
		prevPackage := c.currentPackage
		c.currentPackage = impl.PackageID
		base, ok := baztypes.Base(impl.StructType)
		if !ok {
			base = string(impl.StructType)
		}
		_, structStatus := c.resolveStruct(base)
		if structStatus == typeLookupAmbiguous {
			c.currentPackage = prevPackage
			return fmt.Errorf("type error: impl target struct '%s' is ambiguous across packages", impl.StructType)
		}
		if structStatus != typeLookupFound {
			c.currentPackage = prevPackage
			return fmt.Errorf("type error: impl target struct '%s' not found", impl.StructType)
		}
		iface, interfaceStatus := c.resolveInterface(impl.InterfaceName)
		if interfaceStatus == typeLookupAmbiguous {
			c.currentPackage = prevPackage
			return fmt.Errorf("type error: interface '%s' is ambiguous across packages", impl.InterfaceName)
		}
		if interfaceStatus != typeLookupFound {
			c.currentPackage = prevPackage
			return fmt.Errorf("type error: interface '%s' not found for impl", impl.InterfaceName)
		}
		for mname, msig := range iface.Methods {
			fnName := fmt.Sprintf("%s_%s", base, mname)
			fn, fnStatus := c.resolveFunction(fnName)
			if fnStatus == typeLookupAmbiguous {
				c.currentPackage = prevPackage
				return fmt.Errorf("type error: impl %s:%s method function '%s' is ambiguous across packages", impl.StructType, impl.InterfaceName, fnName)
			}
			if fnStatus != typeLookupFound {
				c.currentPackage = prevPackage
				return fmt.Errorf("type error: impl %s:%s missing function '%s'", impl.StructType, impl.InterfaceName, fnName)
			}
			if len(msig.Params) > 0 && structuredTypeToAST(msig.Params[0]) == impl.StructType {
				if len(fn.Params) != len(msig.Params) {
					c.currentPackage = prevPackage
					return fmt.Errorf("type error: '%s' must have %d params", fnName, len(msig.Params))
				}
				for i := range msig.Params {
					if structuredTypeToAST(fn.Params[i]) != structuredTypeToAST(msig.Params[i]) {
						c.currentPackage = prevPackage
						return fmt.Errorf("type error: '%s' param %d mismatch", fnName, i+1)
					}
				}
			} else {
				if len(fn.Params) != len(msig.Params)+1 {
					c.currentPackage = prevPackage
					return fmt.Errorf("type error: '%s' must have receiver + %d params", fnName, len(msig.Params))
				}
				if structuredTypeToAST(fn.Params[0]) != impl.StructType {
					c.currentPackage = prevPackage
					return fmt.Errorf("type error: '%s' first param must be %s", fnName, impl.StructType)
				}
				for i := range msig.Params {
					if structuredTypeToAST(fn.Params[i+1]) != structuredTypeToAST(msig.Params[i]) {
						c.currentPackage = prevPackage
						return fmt.Errorf("type error: '%s' param %d mismatch", fnName, i+2)
					}
				}
			}
			if structuredTypeToAST(fn.Ret) != structuredTypeToAST(msig.Ret) {
				c.currentPackage = prevPackage
				return fmt.Errorf("type error: '%s' return type mismatch", fnName)
			}
		}
		c.currentPackage = prevPackage
	}
	return nil
}

func bindTypeParams(typeParams []string, args []string) (map[string]ast.Type, error) {
	actual := make([]ast.Type, 0, len(args))
	for _, arg := range args {
		actual = append(actual, ast.Type(arg))
	}
	return baztypes.BindTypeParams(typeParams, actual)
}

func substType(t ast.Type, mapping map[string]ast.Type) ast.Type {
	return baztypes.Substitute(t, mapping)
}

func (c *Checker) validateTypeRef(t ast.Type, typeParams map[string]bool, allowVoid bool) error {
	_, err := c.canonicalizeTypeRef(t, typeParams, allowVoid)
	return err
}

func (c *Checker) canonicalizeTypeRef(t ast.Type, typeParams map[string]bool, allowVoid bool) (ast.Type, error) {
	if t == ast.TypeInvalid {
		return "", fmt.Errorf("type error: invalid type")
	}
	if t == ast.TypeVoid && !allowVoid {
		return "", fmt.Errorf("type error: void cannot be used here")
	}
	name := string(t)
	if typeParams != nil && typeParams[name] {
		return t, nil
	}
	if isBuiltin(t) {
		return t, nil
	}
	if base, args, ok := splitGenericType(name); ok {
		if base == "Array" {
			if len(args) != 1 {
				return "", fmt.Errorf("type error: Array expects 1 type argument, got %d", len(args))
			}
			canonElem, err := c.canonicalizeTypeRef(ast.Type(args[0]), typeParams, false)
			if err != nil {
				return "", err
			}
			return baztypes.Array(canonElem), nil
		}
		if base == "Map" {
			if len(args) != 2 {
				return "", fmt.Errorf("type error: Map expects 2 type arguments, got %d", len(args))
			}
			canonKey, err := c.canonicalizeTypeRef(ast.Type(args[0]), typeParams, false)
			if err != nil {
				return "", err
			}
			if !c.isValidMapKeyType(canonKey, typeParams) {
				return "", fmt.Errorf("type error: map key type '%s' must be int, float, bool, string, or enum", canonKey)
			}
			canonVal, err := c.canonicalizeTypeRef(ast.Type(args[1]), typeParams, false)
			if err != nil {
				return "", err
			}
			return baztypes.Map(canonKey, canonVal), nil
		}
		if base == "Fn" {
			if len(args) < 1 {
				return "", fmt.Errorf("type error: invalid function type")
			}
			canonRet, err := c.canonicalizeTypeRef(ast.Type(args[0]), typeParams, true)
			if err != nil {
				return "", err
			}
			canonParams := make([]ast.Type, 0, len(args)-1)
			for _, a := range args[1:] {
				cp, err := c.canonicalizeTypeRef(ast.Type(a), typeParams, false)
				if err != nil {
					return "", err
				}
				canonParams = append(canonParams, cp)
			}
			return baztypes.Func(canonParams, canonRet), nil
		}
		if alias, target, qualified := splitQualifiedTypeBase(base); qualified {
			sig, found := c.resolveQualifiedStruct(alias, target)
			if !found {
				return "", fmt.Errorf("type error: package '%s' has no public type '%s'", alias, target)
			}
			if len(sig.TypeParams) != len(args) {
				return "", fmt.Errorf("type error: type '%s' expects %d args, got %d", base, len(sig.TypeParams), len(args))
			}
			canonArgs := make([]string, 0, len(args))
			for _, a := range args {
				canonArg, err := c.canonicalizeTypeRef(ast.Type(a), typeParams, false)
				if err != nil {
					return "", err
				}
				canonArgs = append(canonArgs, string(canonArg))
			}
			for i, tp := range sig.TypeParams {
				bound := sig.TypeParamBounds[tp]
				rawBound := structuredTypeToAST(bound)
				if rawBound == "" {
					continue
				}
				arg := ast.Type(args[i])
				if typeParams != nil && typeParams[string(arg)] {
					continue
				}
				if err := c.requireImplements(arg, rawBound); err != nil {
					return "", fmt.Errorf("type error: type argument '%s' does not satisfy bound %s: %w", arg, rawBound, err)
				}
			}
			return ast.Type(fmt.Sprintf("%s[%s]", firstNonEmpty(sig.InternalName, target), strings.Join(canonArgs, ","))), nil
		}
	}
	if alias, target, qualified := splitQualifiedTypeBase(name); qualified {
		if sig, ok := c.resolveQualifiedStruct(alias, target); ok {
			return ast.Type(firstNonEmpty(sig.InternalName, target)), nil
		}
		if sig, ok := c.resolveQualifiedEnum(alias, target); ok {
			return ast.Type(firstNonEmpty(sig.InternalName, target)), nil
		}
		if sig, ok := c.resolveQualifiedInterface(alias, target); ok {
			return ast.Type(firstNonEmpty(sig.InternalName, target)), nil
		}
		return "", fmt.Errorf("type error: package '%s' has no public type '%s'", alias, target)
	}
	if sig, status := c.resolveStruct(name); status == typeLookupFound {
		return ast.Type(firstNonEmpty(sig.InternalName, name)), nil
	}
	if sig, status := c.resolveEnum(name); status == typeLookupFound {
		return ast.Type(firstNonEmpty(sig.InternalName, name)), nil
	}
	if sig, status := c.resolveInterface(name); status == typeLookupFound {
		return ast.Type(firstNonEmpty(sig.InternalName, name)), nil
	}
	if _, status := c.resolveStruct(name); status == typeLookupAmbiguous {
		return "", fmt.Errorf("type error: ambiguous type '%s'", t)
	}
	if _, status := c.resolveEnum(name); status == typeLookupAmbiguous {
		return "", fmt.Errorf("type error: ambiguous type '%s'", t)
	}
	if _, status := c.resolveInterface(name); status == typeLookupAmbiguous {
		return "", fmt.Errorf("type error: ambiguous type '%s'", t)
	}
	if base, args, ok := splitGenericType(name); ok {
		sig, status := c.resolveStruct(base)
		if status == typeLookupAmbiguous {
			return "", fmt.Errorf("type error: ambiguous generic base type '%s'", base)
		}
		if status != typeLookupFound {
			return "", fmt.Errorf("type error: unknown generic base type '%s'", base)
		}
		if len(sig.TypeParams) != len(args) {
			return "", fmt.Errorf("type error: type '%s' expects %d args, got %d", base, len(sig.TypeParams), len(args))
		}
		canonArgs := make([]string, 0, len(args))
		for _, a := range args {
			canonArg, err := c.canonicalizeTypeRef(ast.Type(a), typeParams, false)
			if err != nil {
				return "", err
			}
			canonArgs = append(canonArgs, string(canonArg))
		}
		for i, tp := range sig.TypeParams {
			bound := sig.TypeParamBounds[tp]
			rawBound := structuredTypeToAST(bound)
			if rawBound == "" {
				continue
			}
			arg := ast.Type(args[i])
			if typeParams != nil && typeParams[string(arg)] {
				continue
			}
			if err := c.requireImplements(arg, rawBound); err != nil {
				return "", fmt.Errorf("type error: type argument '%s' does not satisfy bound %s: %w", arg, rawBound, err)
			}
		}
		return ast.Type(fmt.Sprintf("%s[%s]", firstNonEmpty(sig.InternalName, base), strings.Join(canonArgs, ","))), nil
	}
	return "", fmt.Errorf("type error: unknown type '%s'%s", t, c.suggestVisibleTypeName(name))
}

func splitGenericType(t string) (string, []string, bool) {
	base, ok := baztypes.Base(ast.Type(t))
	if !ok {
		return "", nil, false
	}
	args, ok := baztypes.Args(ast.Type(t))
	if !ok {
		return "", nil, false
	}
	out := make([]string, 0, len(args))
	for _, arg := range args {
		out = append(out, string(arg))
	}
	return base, out, true
}

func splitTopLevel(s string) []string {
	args, ok := baztypes.Args(ast.Type("X[" + s + "]"))
	if !ok {
		return nil
	}
	out := make([]string, 0, len(args))
	for _, arg := range args {
		out = append(out, string(arg))
	}
	return out
}

func splitQualifiedTypeBase(name string) (string, string, bool) {
	parts := strings.Split(name, ".")
	if len(parts) != 2 {
		return "", "", false
	}
	if parts[0] == "" || parts[1] == "" {
		return "", "", false
	}
	return parts[0], parts[1], true
}

func isBuiltin(t ast.Type) bool {
	switch t {
	case ast.TypeAny, ast.TypeBool, ast.TypeInt, ast.TypeFloat, ast.TypeString, ast.TypeVoid:
		return true
	default:
		return false
	}
}

func (c *Checker) isValidMapKeyType(t ast.Type, typeParams map[string]bool) bool {
	if typeParams != nil && typeParams[string(t)] {
		return true
	}
	switch t {
	case ast.TypeInt, ast.TypeFloat, ast.TypeBool, ast.TypeString:
		return true
	}
	if sig, ok := c.enums[string(t)]; ok {
		return !sig.HasPayloads
	}
	return false
}

func collectMissingEnumVariants(variants map[string]bool, covered map[string]bool) []string {
	missing := make([]string, 0, len(variants))
	for v := range variants {
		if !covered[v] {
			missing = append(missing, v)
		}
	}
	sort.Strings(missing)
	return missing
}

func contains(values []string, target string) bool {
	for _, v := range values {
		if v == target {
			return true
		}
	}
	return false
}

func typeContainsParam(t ast.Type, param string) bool {
	return baztypes.ContainsParam(t, param)
}

func typeParamSet(params []string) map[string]bool {
	if len(params) == 0 {
		return nil
	}
	out := make(map[string]bool, len(params))
	for _, param := range params {
		out[param] = true
	}
	return out
}

func (c *Checker) suggestVisibleName(name string) string {
	candidates := map[string]bool{}
	for _, n := range c.scopes.visibleNames() {
		candidates[n] = true
	}
	for n, g := range c.globals {
		if c.canAccessPackage(g.PackageID, g.Public) {
			candidates[n] = true
		}
	}
	if c.currentPackage != "" {
		if byPkg := c.packageGlobals[c.currentPackage]; byPkg != nil {
			for n := range byPkg {
				candidates[n] = true
			}
		}
		for _, pkgID := range c.currentBareImportPackageIDs() {
			if byPkg := c.packageGlobals[pkgID]; byPkg != nil {
				for n, g := range byPkg {
					if c.canAccessPackage(g.PackageID, g.Public) {
						candidates[n] = true
					}
				}
			}
		}
	}
	c.addQualifiedGlobalCandidates(candidates)
	return suggestNameSuffix(name, mapKeys(candidates))
}

func (c *Checker) suggestVisibleFunctionName(name string) string {
	candidates := map[string]bool{}
	for n, sig := range c.functions {
		if c.canAccessPackage(sig.PackageID, sig.Public) {
			candidates[n] = true
		}
	}
	if c.currentPackage != "" {
		if byPkg := c.packageFunctions[c.currentPackage]; byPkg != nil {
			for n := range byPkg {
				candidates[n] = true
			}
		}
		for _, pkgID := range c.currentBareImportPackageIDs() {
			if byPkg := c.packageFunctions[pkgID]; byPkg != nil {
				for n, sig := range byPkg {
					if c.canAccessPackage(sig.PackageID, sig.Public) {
						candidates[n] = true
					}
				}
			}
		}
	}
	c.addQualifiedFunctionCandidates(candidates)
	return suggestNameSuffix(name, mapKeys(candidates))
}

func (c *Checker) suggestVisibleTypeName(name string) string {
	candidates := map[string]bool{}
	for n, sig := range c.structs {
		if c.canAccessPackage(sig.PackageID, sig.Public) {
			candidates[n] = true
		}
	}
	for n, sig := range c.interfaces {
		if c.canAccessPackage(sig.PackageID, sig.Public) {
			candidates[n] = true
		}
	}
	for n, sig := range c.enums {
		if c.canAccessPackage(sig.PackageID, sig.Public) {
			candidates[n] = true
		}
	}
	if c.currentPackage != "" {
		if byPkg := c.packageStructs[c.currentPackage]; byPkg != nil {
			for n := range byPkg {
				candidates[n] = true
			}
		}
		if byPkg := c.packageInterfaces[c.currentPackage]; byPkg != nil {
			for n := range byPkg {
				candidates[n] = true
			}
		}
		if byPkg := c.packageEnums[c.currentPackage]; byPkg != nil {
			for n := range byPkg {
				candidates[n] = true
			}
		}
		for _, pkgID := range c.currentBareImportPackageIDs() {
			if byPkg := c.packageStructs[pkgID]; byPkg != nil {
				for n, sig := range byPkg {
					if c.canAccessPackage(sig.PackageID, sig.Public) {
						candidates[n] = true
					}
				}
			}
			if byPkg := c.packageInterfaces[pkgID]; byPkg != nil {
				for n, sig := range byPkg {
					if c.canAccessPackage(sig.PackageID, sig.Public) {
						candidates[n] = true
					}
				}
			}
			if byPkg := c.packageEnums[pkgID]; byPkg != nil {
				for n, sig := range byPkg {
					if c.canAccessPackage(sig.PackageID, sig.Public) {
						candidates[n] = true
					}
				}
			}
		}
	}
	c.addQualifiedTypeCandidates(candidates)
	return suggestNameSuffix(name, mapKeys(candidates))
}

func (c *Checker) addQualifiedGlobalCandidates(candidates map[string]bool) {
	for alias, targetPkg := range c.currentImportTargets() {
		if !isUsableQualifiedAlias(alias) {
			continue
		}
		if byPkg := c.packageGlobals[targetPkg]; byPkg != nil {
			for name, g := range byPkg {
				if g.Public {
					candidates[alias+"."+name] = true
				}
			}
		}
	}
}

func (c *Checker) addQualifiedFunctionCandidates(candidates map[string]bool) {
	for alias, targetPkg := range c.currentImportTargets() {
		if !isUsableQualifiedAlias(alias) {
			continue
		}
		if byPkg := c.packageFunctions[targetPkg]; byPkg != nil {
			for name, sig := range byPkg {
				if sig.Public {
					candidates[alias+"."+name] = true
				}
			}
		}
	}
}

func (c *Checker) addQualifiedTypeCandidates(candidates map[string]bool) {
	for alias, targetPkg := range c.currentImportTargets() {
		if !isUsableQualifiedAlias(alias) {
			continue
		}
		if byPkg := c.packageStructs[targetPkg]; byPkg != nil {
			for name, sig := range byPkg {
				if sig.Public {
					candidates[alias+"."+name] = true
				}
			}
		}
		if byPkg := c.packageInterfaces[targetPkg]; byPkg != nil {
			for name, sig := range byPkg {
				if sig.Public {
					candidates[alias+"."+name] = true
				}
			}
		}
		if byPkg := c.packageEnums[targetPkg]; byPkg != nil {
			for name, sig := range byPkg {
				if sig.Public {
					candidates[alias+"."+name] = true
				}
			}
		}
	}
}

func (c *Checker) currentImportTargets() map[string]string {
	out := map[string]string{}
	if c.currentPackage == "" {
		return out
	}
	byAlias := c.imports[c.currentPackage]
	for alias, binding := range byAlias {
		out[alias] = binding.TargetPackageID
	}
	return out
}

func (c *Checker) canAccessPackage(packageID string, public bool) bool {
	return packageID == "" || packageID == c.currentPackage || public
}

func (c *Checker) resolveImportedPackage(alias string) (string, bool) {
	if c.currentPackage == "" {
		return "", false
	}
	byAlias := c.imports[c.currentPackage]
	if byAlias == nil {
		return "", false
	}
	binding, ok := byAlias[alias]
	return binding.TargetPackageID, ok
}

func (c *Checker) canUseBarePackage(packageID string) bool {
	if packageID == "" || packageID == c.currentPackage {
		return true
	}
	byPkg := c.bareImports[c.currentPackage]
	return byPkg != nil && byPkg[packageID]
}

func (c *Checker) currentBareImportPackageIDs() []string {
	if c.currentPackage == "" {
		return nil
	}
	byPkg := c.bareImports[c.currentPackage]
	if len(byPkg) == 0 {
		return nil
	}
	out := make([]string, 0, len(byPkg))
	for pkgID := range byPkg {
		out = append(out, pkgID)
	}
	return out
}

func (c *Checker) updateStruct(name string, sig StructSig) {
	if sig.InternalName != "" {
		c.internalStructs[sig.InternalName] = sig
	}
	if sig.PackageID == "" {
		c.structs[name] = sig
		return
	}
	if byPkg := c.packageStructs[sig.PackageID]; byPkg != nil {
		byPkg[name] = sig
	}
}

func (c *Checker) registerStruct(name string, sig StructSig) error {
	if sig.InternalName != "" {
		if existing, exists := c.internalStructs[sig.InternalName]; exists && existing.PackageID != sig.PackageID {
			return fmt.Errorf("duplicate struct '%s'", name)
		}
		c.internalStructs[sig.InternalName] = sig
	}
	if sig.PackageID == "" {
		if _, exists := c.structs[name]; exists {
			return fmt.Errorf("duplicate struct '%s'", name)
		}
		c.structs[name] = sig
		return nil
	}
	byPkg := c.packageStructs[sig.PackageID]
	if byPkg == nil {
		byPkg = map[string]StructSig{}
		c.packageStructs[sig.PackageID] = byPkg
	}
	if _, exists := byPkg[name]; exists {
		return fmt.Errorf("duplicate struct '%s'", name)
	}
	byPkg[name] = sig
	return nil
}

func (c *Checker) registerInterface(name string, sig InterfaceSig) error {
	if sig.InternalName != "" {
		if existing, exists := c.internalInterfaces[sig.InternalName]; exists && existing.PackageID != sig.PackageID {
			return fmt.Errorf("duplicate interface '%s'", name)
		}
		c.internalInterfaces[sig.InternalName] = sig
	}
	if sig.PackageID == "" {
		if _, exists := c.interfaces[name]; exists {
			return fmt.Errorf("duplicate interface '%s'", name)
		}
		c.interfaces[name] = sig
		return nil
	}
	byPkg := c.packageInterfaces[sig.PackageID]
	if byPkg == nil {
		byPkg = map[string]InterfaceSig{}
		c.packageInterfaces[sig.PackageID] = byPkg
	}
	if _, exists := byPkg[name]; exists {
		return fmt.Errorf("duplicate interface '%s'", name)
	}
	byPkg[name] = sig
	return nil
}

func (c *Checker) registerEnum(name string, sig EnumSig) error {
	if sig.InternalName != "" {
		if existing, exists := c.internalEnums[sig.InternalName]; exists && existing.PackageID != sig.PackageID {
			return fmt.Errorf("duplicate enum '%s'", name)
		}
		c.internalEnums[sig.InternalName] = sig
	}
	if sig.PackageID == "" {
		if _, exists := c.enums[name]; exists {
			return fmt.Errorf("duplicate enum '%s'", name)
		}
		c.enums[name] = sig
		return nil
	}
	byPkg := c.packageEnums[sig.PackageID]
	if byPkg == nil {
		byPkg = map[string]EnumSig{}
		c.packageEnums[sig.PackageID] = byPkg
	}
	if _, exists := byPkg[name]; exists {
		return fmt.Errorf("duplicate enum '%s'", name)
	}
	byPkg[name] = sig
	return nil
}

func (c *Checker) resolveStruct(name string) (StructSig, typeLookupStatus) {
	if sig, ok := c.internalStructs[name]; ok {
		return sig, typeLookupFound
	}
	if c.currentPackage != "" {
		if byPkg := c.packageStructs[c.currentPackage]; byPkg != nil {
			if sig, ok := byPkg[name]; ok {
				return sig, typeLookupFound
			}
		}
	}
	if sig, ok := c.structs[name]; ok && sig.PackageID == "" {
		return sig, typeLookupFound
	}
	return c.resolveVisibleImportedStruct(name)
}

func (c *Checker) resolveVisibleImportedStruct(name string) (StructSig, typeLookupStatus) {
	found := StructSig{}
	count := 0
	for _, pkgID := range c.currentBareImportPackageIDs() {
		byPkg := c.packageStructs[pkgID]
		sig, ok := byPkg[name]
		if !ok || !c.canAccessPackage(sig.PackageID, sig.Public) {
			continue
		}
		found = sig
		count++
		if count > 1 {
			return StructSig{}, typeLookupAmbiguous
		}
	}
	if count == 1 {
		return found, typeLookupFound
	}
	return StructSig{}, typeLookupMissing
}

func (c *Checker) resolveInterface(name string) (InterfaceSig, typeLookupStatus) {
	if sig, ok := c.internalInterfaces[name]; ok {
		return sig, typeLookupFound
	}
	if c.currentPackage != "" {
		if byPkg := c.packageInterfaces[c.currentPackage]; byPkg != nil {
			if sig, ok := byPkg[name]; ok {
				return sig, typeLookupFound
			}
		}
	}
	if sig, ok := c.interfaces[name]; ok && sig.PackageID == "" {
		return sig, typeLookupFound
	}
	return c.resolveVisibleImportedInterface(name)
}

func (c *Checker) resolveVisibleImportedInterface(name string) (InterfaceSig, typeLookupStatus) {
	found := InterfaceSig{}
	count := 0
	for _, pkgID := range c.currentBareImportPackageIDs() {
		byPkg := c.packageInterfaces[pkgID]
		sig, ok := byPkg[name]
		if !ok || !c.canAccessPackage(sig.PackageID, sig.Public) {
			continue
		}
		found = sig
		count++
		if count > 1 {
			return InterfaceSig{}, typeLookupAmbiguous
		}
	}
	if count == 1 {
		return found, typeLookupFound
	}
	return InterfaceSig{}, typeLookupMissing
}

func (c *Checker) resolveEnum(name string) (EnumSig, typeLookupStatus) {
	if sig, ok := c.internalEnums[name]; ok {
		return sig, typeLookupFound
	}
	if c.currentPackage != "" {
		if byPkg := c.packageEnums[c.currentPackage]; byPkg != nil {
			if sig, ok := byPkg[name]; ok {
				return sig, typeLookupFound
			}
		}
	}
	if sig, ok := c.enums[name]; ok && sig.PackageID == "" {
		return sig, typeLookupFound
	}
	return c.resolveVisibleImportedEnum(name)
}

func (c *Checker) resolveVisibleImportedEnum(name string) (EnumSig, typeLookupStatus) {
	found := EnumSig{}
	count := 0
	for _, pkgID := range c.currentBareImportPackageIDs() {
		byPkg := c.packageEnums[pkgID]
		sig, ok := byPkg[name]
		if !ok || !c.canAccessPackage(sig.PackageID, sig.Public) {
			continue
		}
		found = sig
		count++
		if count > 1 {
			return EnumSig{}, typeLookupAmbiguous
		}
	}
	if count == 1 {
		return found, typeLookupFound
	}
	return EnumSig{}, typeLookupMissing
}

func (c *Checker) resolveFunction(name string) (FuncSig, typeLookupStatus) {
	if c.currentPackage != "" {
		if byPkg := c.packageFunctions[c.currentPackage]; byPkg != nil {
			if sig, ok := byPkg[name]; ok {
				return sig, typeLookupFound
			}
		}
	}
	if sig, ok := c.functions[name]; ok && sig.PackageID == "" {
		return sig, typeLookupFound
	}
	return c.resolveVisibleImportedFunction(name)
}

func (c *Checker) resolveVisibleImportedFunction(name string) (FuncSig, typeLookupStatus) {
	found := FuncSig{}
	count := 0
	for _, pkgID := range c.currentBareImportPackageIDs() {
		byPkg := c.packageFunctions[pkgID]
		sig, ok := byPkg[name]
		if !ok || !c.canAccessPackage(sig.PackageID, sig.Public) {
			continue
		}
		found = sig
		count++
		if count > 1 {
			return FuncSig{}, typeLookupAmbiguous
		}
	}
	if count == 1 {
		return found, typeLookupFound
	}
	return FuncSig{}, typeLookupMissing
}

func (c *Checker) resolveHiddenFunction(name string) (FuncSig, bool) {
	for _, pkgID := range c.currentBareImportPackageIDs() {
		byPkg := c.packageFunctions[pkgID]
		sig, ok := byPkg[name]
		if !ok {
			continue
		}
		if c.canAccessPackage(sig.PackageID, sig.Public) {
			continue
		}
		return sig, true
	}
	return FuncSig{}, false
}

func (c *Checker) resolveGlobalSymbol(name string) (GlobalSymbol, typeLookupStatus) {
	if c.currentPackage != "" {
		if byPkg := c.packageGlobals[c.currentPackage]; byPkg != nil {
			if g, ok := byPkg[name]; ok {
				return g, typeLookupFound
			}
		}
	}
	if g, ok := c.globals[name]; ok && g.PackageID == "" {
		return g, typeLookupFound
	}
	return c.resolveVisibleImportedGlobal(name)
}

func (c *Checker) resolveVisibleImportedGlobal(name string) (GlobalSymbol, typeLookupStatus) {
	found := GlobalSymbol{}
	count := 0
	for _, pkgID := range c.currentBareImportPackageIDs() {
		byPkg := c.packageGlobals[pkgID]
		g, ok := byPkg[name]
		if !ok || !c.canAccessPackage(g.PackageID, g.Public) {
			continue
		}
		found = g
		count++
		if count > 1 {
			return GlobalSymbol{}, typeLookupAmbiguous
		}
	}
	if count == 1 {
		return found, typeLookupFound
	}
	return GlobalSymbol{}, typeLookupMissing
}

func (c *Checker) registerFunction(name string, sig FuncSig) error {
	if sig.PackageID == "" {
		if _, exists := c.functions[name]; exists {
			return fmt.Errorf("duplicate function '%s'", name)
		}
		c.functions[name] = sig
		return nil
	}
	byPkg := c.packageFunctions[sig.PackageID]
	if byPkg == nil {
		byPkg = map[string]FuncSig{}
		c.packageFunctions[sig.PackageID] = byPkg
	}
	if _, exists := byPkg[name]; exists {
		return fmt.Errorf("duplicate function '%s'", name)
	}
	byPkg[name] = sig
	return nil
}

func (c *Checker) registerGlobal(name string, g GlobalSymbol) error {
	if g.PackageID == "" {
		if _, exists := c.globals[name]; exists {
			return fmt.Errorf("duplicate global '%s'", name)
		}
		c.globals[name] = g
		return nil
	}
	byPkg := c.packageGlobals[g.PackageID]
	if byPkg == nil {
		byPkg = map[string]GlobalSymbol{}
		c.packageGlobals[g.PackageID] = byPkg
	}
	if _, exists := byPkg[name]; exists {
		return fmt.Errorf("duplicate global '%s'", name)
	}
	byPkg[name] = g
	return nil
}

func (c *Checker) resolveQualifiedGlobal(alias, name string) (ast.Type, bool, bool) {
	targetPkg, ok := c.resolveImportedPackage(alias)
	if !ok {
		return ast.TypeInvalid, false, false
	}
	byPkg := c.packageGlobals[targetPkg]
	if byPkg == nil {
		return ast.TypeInvalid, false, false
	}
	g, ok := byPkg[name]
	if !ok || g.PackageID != targetPkg || !g.Public {
		return ast.TypeInvalid, false, false
	}
	return g.Type, g.Const, true
}

func (c *Checker) resolveQualifiedFunction(alias, name string) (FuncSig, bool) {
	targetPkg, ok := c.resolveImportedPackage(alias)
	if !ok {
		return FuncSig{}, false
	}
	byPkg := c.packageFunctions[targetPkg]
	if byPkg == nil {
		return FuncSig{}, false
	}
	sig, ok := byPkg[name]
	if !ok || sig.PackageID != targetPkg || !sig.Public {
		return FuncSig{}, false
	}
	return sig, true
}

func (c *Checker) resolveQualifiedStruct(alias, name string) (StructSig, bool) {
	targetPkg, ok := c.resolveImportedPackage(alias)
	if !ok {
		return StructSig{}, false
	}
	byPkg := c.packageStructs[targetPkg]
	if byPkg == nil {
		return StructSig{}, false
	}
	sig, ok := byPkg[name]
	if !ok || sig.PackageID != targetPkg || !sig.Public {
		return StructSig{}, false
	}
	return sig, true
}

func (c *Checker) resolveQualifiedInterface(alias, name string) (InterfaceSig, bool) {
	targetPkg, ok := c.resolveImportedPackage(alias)
	if !ok {
		return InterfaceSig{}, false
	}
	byPkg := c.packageInterfaces[targetPkg]
	if byPkg == nil {
		return InterfaceSig{}, false
	}
	sig, ok := byPkg[name]
	if !ok || sig.PackageID != targetPkg || !sig.Public {
		return InterfaceSig{}, false
	}
	return sig, true
}

func (c *Checker) resolveQualifiedEnum(alias, name string) (EnumSig, bool) {
	targetPkg, ok := c.resolveImportedPackage(alias)
	if !ok {
		return EnumSig{}, false
	}
	byPkg := c.packageEnums[targetPkg]
	if byPkg == nil {
		return EnumSig{}, false
	}
	sig, ok := byPkg[name]
	if !ok || sig.PackageID != targetPkg || !sig.Public {
		return EnumSig{}, false
	}
	return sig, true
}

func (c *Checker) suggestMethodName(base, name string) string {
	prefix := base + "_"
	candidates := []string{}
	for fn := range c.functions {
		if strings.HasPrefix(fn, prefix) {
			candidates = append(candidates, strings.TrimPrefix(fn, prefix))
		}
	}
	if c.currentPackage != "" {
		if byPkg := c.packageFunctions[c.currentPackage]; byPkg != nil {
			for fn := range byPkg {
				if strings.HasPrefix(fn, prefix) {
					candidates = append(candidates, strings.TrimPrefix(fn, prefix))
				}
			}
		}
		for _, pkgID := range c.currentBareImportPackageIDs() {
			if byPkg := c.packageFunctions[pkgID]; byPkg != nil {
				for fn, sig := range byPkg {
					if sig.Public && strings.HasPrefix(fn, prefix) {
						candidates = append(candidates, strings.TrimPrefix(fn, prefix))
					}
				}
			}
		}
	}
	return suggestNameSuffix(name, candidates)
}

func (c *Checker) isEnumVariantLiteral(name string, g GlobalSymbol) bool {
	if g.Type == ast.TypeInvalid {
		return false
	}
	sig, status := c.resolveEnum(string(g.Type))
	if status != typeLookupFound {
		return false
	}
	return sig.Variants[name]
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func suggestNameSuffix(target string, candidates []string) string {
	for _, candidate := range candidates {
		if strings.HasSuffix(candidate, "."+target) {
			return fmt.Sprintf(" (did you mean '%s'?)", candidate)
		}
	}
	best, ok := closestName(target, candidates)
	if !ok {
		return ""
	}
	return fmt.Sprintf(" (did you mean '%s'?)", best)
}

func isUsableQualifiedAlias(alias string) bool {
	if alias == "" {
		return false
	}
	parts := strings.Split(alias, ".")
	for _, part := range parts {
		if part == "" {
			return false
		}
		for i, r := range part {
			if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && r != '_' && (i == 0 || r < '0' || r > '9') {
				return false
			}
		}
	}
	return true
}

func closestName(target string, candidates []string) (string, bool) {
	best := ""
	bestScore := 1 << 30
	for _, c := range candidates {
		if c == "" {
			continue
		}
		score := levenshtein(strings.ToLower(target), strings.ToLower(c))
		if strings.HasPrefix(strings.ToLower(c), strings.ToLower(target)) || strings.HasPrefix(strings.ToLower(target), strings.ToLower(c)) {
			score--
		}
		if score < bestScore {
			bestScore = score
			best = c
		}
	}
	if best == "" {
		return "", false
	}
	if bestScore > 2 {
		return "", false
	}
	return best, true
}

func levenshtein(a, b string) int {
	if a == b {
		return 0
	}
	if len(a) == 0 {
		return len(b)
	}
	if len(b) == 0 {
		return len(a)
	}
	prev := make([]int, len(b)+1)
	for j := 0; j <= len(b); j++ {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		curr := make([]int, len(b)+1)
		curr[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 0
			if a[i-1] != b[j-1] {
				cost = 1
			}
			del := prev[j] + 1
			ins := curr[j-1] + 1
			sub := prev[j-1] + cost
			curr[j] = minInt(del, minInt(ins, sub))
		}
		prev = curr
	}
	return prev[len(b)]
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func mapKeys[T any](m map[string]T) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func firstArgNode(args []ast.Expr) ast.Node {
	if len(args) == 0 {
		return nil
	}
	return args[0]
}

func guardOrVariantNode(guard ast.Expr) ast.Node {
	if guard == nil {
		return nil
	}
	return guard
}

func (c *Checker) declare(name string, t ast.Type, isConst bool, span source.Span) error {
	if err := c.scopes.declare(name, t, isConst, span); err != nil {
		return c.diagAt(span, "%s", err.Error())
	}
	return nil
}

func (c *Checker) resolve(name string, markUsed bool) (ast.Type, bool) {
	t, _, ok := c.resolveVar(name, markUsed)
	return t, ok
}

func (c *Checker) resolveVar(name string, markUsed bool) (ast.Type, bool, bool) {
	if t, isConst, depth, ok := c.scopes.resolveWithDepth(name, markUsed); ok {
		if markUsed && len(c.closureStack) > 0 {
			for i := len(c.closureStack) - 1; i >= 0; i-- {
				frame := c.closureStack[i]
				if depth < frame.baseScopeDepth {
					if _, exists := frame.captureSet[name]; !exists {
						frame.captureSet[name] = t
						frame.captures = append(frame.captures, ast.CaptureVar{Name: name, Type: t})
					}
				}
			}
		}
		return t, isConst, true
	}
	if g, status := c.resolveGlobalSymbol(name); status == typeLookupFound {
		return g.Type, g.Const, true
	}
	return ast.TypeInvalid, false, false
}

func (c *Checker) isCapturedOuterLocal(name string) bool {
	if len(c.closureStack) == 0 {
		return false
	}
	_, _, depth, ok := c.scopes.resolveWithDepth(name, false)
	if !ok {
		return false
	}
	top := c.closureStack[len(c.closureStack)-1]
	return depth < top.baseScopeDepth
}

func isBuiltinFuncName(name string) bool {
	if name == "push" || name == "array_fill" {
		return true
	}
	for _, fn := range intrinsics.FunctionSpecs(nil) {
		if fn.Name == name {
			return true
		}
	}
	return false
}

func (c *Checker) lookupStructFieldType(objType ast.Type, field string) (ast.Type, bool) {
	base, args, _ := splitGenericType(string(objType))
	if base == "" {
		base = string(objType)
	}
	sig, status := c.resolveStruct(base)
	if status != typeLookupFound {
		return ast.TypeInvalid, false
	}
	mapping, err := bindTypeParams(sig.TypeParams, args)
	if err != nil {
		return ast.TypeInvalid, false
	}
	rawField, ok := sig.Fields[field]
	if !ok {
		return ast.TypeInvalid, false
	}
	return substType(structuredTypeToAST(rawField), mapping), true
}

func (c *Checker) checkIndirectCallWithType(ex *ast.CallExpr, calleeType ast.Type) (ast.Type, error) {
	params, ret, ok := baztypes.FuncParts(calleeType)
	if !ok {
		return ast.TypeInvalid, c.nodeError(ex, "cannot call non-function value of type %s", calleeType)
	}
	if len(ex.Args) != len(params) {
		return ast.TypeInvalid, c.nodeError(ex, "function value expects %d args, got %d", len(params), len(ex.Args))
	}
	for i, arg := range ex.Args {
		at, err := c.exprTypeWithExpected(arg, params[i])
		if err != nil {
			return ast.TypeInvalid, err
		}
		if params[i] != ast.TypeAny && at != params[i] {
			return ast.TypeInvalid, c.nodeError(arg, "arg %d to function value expected %s got %s", i+1, params[i], at)
		}
	}
	ex.ReturnType = ret
	return ret, nil
}

func (c *Checker) checkFuncLitExpr(ex *ast.FuncLitExpr) (ast.Type, error) {
	paramTypes := make([]ast.Type, 0, len(ex.Params))
	for i := range ex.Params {
		p := &ex.Params[i]
		canon, err := c.canonicalizeTypeRef(p.Type, c.fnTypes, false)
		if err != nil {
			return ast.TypeInvalid, c.nodeError(ex, "%s", err.Error())
		}
		p.Type = canon
		paramTypes = append(paramTypes, canon)
	}
	retType := ex.ReturnType
	if retType == "" || retType == ast.TypeInvalid {
		retType = ast.TypeVoid
	}
	canonRet, err := c.canonicalizeTypeRef(retType, c.fnTypes, true)
	if err != nil {
		return ast.TypeInvalid, c.nodeError(ex, "%s", err.Error())
	}
	ex.ReturnType = canonRet

	frame := &closureFrame{
		baseScopeDepth: c.scopes.depth(),
		captureSet:     map[string]ast.Type{},
	}
	c.closureStack = append(c.closureStack, frame)
	prevFn := c.currentFn
	prevLoopDepth := c.loopDepth
	c.currentFn = canonRet
	c.loopDepth = 0

	c.pushScope()
	for _, p := range ex.Params {
		if err := c.declare(p.Name, p.Type, false, p.Range); err != nil {
			_ = c.popScope()
			c.currentFn = prevFn
			c.loopDepth = prevLoopDepth
			c.closureStack = c.closureStack[:len(c.closureStack)-1]
			return ast.TypeInvalid, err
		}
	}
	for _, st := range ex.Body.Stmts {
		if err := c.checkStmt(st); err != nil {
			_ = c.popScope()
			c.currentFn = prevFn
			c.loopDepth = prevLoopDepth
			c.closureStack = c.closureStack[:len(c.closureStack)-1]
			return ast.TypeInvalid, err
		}
	}
	if canonRet != ast.TypeVoid && !blockAlwaysReturns(ex.Body) {
		_ = c.popScope()
		c.currentFn = prevFn
		c.loopDepth = prevLoopDepth
		c.closureStack = c.closureStack[:len(c.closureStack)-1]
		return ast.TypeInvalid, c.nodeError(ex, "closure missing return on some control paths")
	}
	if err := c.popScope(); err != nil {
		c.currentFn = prevFn
		c.loopDepth = prevLoopDepth
		c.closureStack = c.closureStack[:len(c.closureStack)-1]
		return ast.TypeInvalid, err
	}
	c.currentFn = prevFn
	c.loopDepth = prevLoopDepth
	c.closureStack = c.closureStack[:len(c.closureStack)-1]
	ex.Captures = frame.captures
	return baztypes.Func(paramTypes, canonRet), nil
}

func (c *Checker) pushScope() { c.scopes.push() }

func (c *Checker) popScope() error {
	scope := c.scopes.pop()
	if scope == nil {
		return nil
	}
	if err := c.scopes.validateScopeUsage(scope); err != nil {
		for _, info := range scope {
			if !info.used {
				return c.diagAt(info.declSpan, "%s", err.Error())
			}
		}
	}
	return nil
}

func blockAlwaysReturns(b *ast.BlockStmt) bool {
	if b == nil {
		return false
	}
	for _, s := range b.Stmts {
		if stmtAlwaysReturns(s) {
			return true
		}
	}
	return false
}

func stmtAlwaysReturns(s ast.Stmt) bool {
	switch st := s.(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.IfStmt:
		if st.Else == nil {
			return false
		}
		return blockAlwaysReturns(st.Then) && blockAlwaysReturns(st.Else)
	case *ast.MatchStmt:
		if len(st.Arms) == 0 {
			return false
		}
		for _, arm := range st.Arms {
			if !blockAlwaysReturns(arm.Body) {
				return false
			}
		}
		return true
	default:
		return false
	}
}
