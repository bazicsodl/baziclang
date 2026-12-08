package sema

import (
	"strings"
	"testing"

	"baziclang/internal/ast"
	"baziclang/internal/lexer"
	"baziclang/internal/parser"
)

func TestCheckPassPipelineCollectsFunctionsBeforeGlobals(t *testing.T) {
	src := `let answer = meaning();

fn meaning(): int { return 42; }

fn main(): void {
    println(answer);
}`
	prog := parseProgramForSema(t, src)
	if err := New().Check(prog); err != nil {
		t.Fatalf("check failed: %v", err)
	}
}

func TestCheckPassPipelineRequiresMain(t *testing.T) {
	src := `fn helper(): int { return 1; }`
	prog := parseProgramForSema(t, src)
	if err := New().Check(prog); err == nil {
		t.Fatalf("expected missing main error")
	}
}

func TestCheckPassPipelineRestoresFunctionTypeParamState(t *testing.T) {
	src := `fn id[T](value: T): T { return value; }

fn main(): void {
    let leaked: T = 1;
    println(leaked);
}`
	prog := parseProgramForSema(t, src)
	if err := New().Check(prog); err == nil {
		t.Fatalf("expected unknown type error for leaked function type param")
	}
}

func TestTypeRegistryResolvesCurrentPackageStructBeforeAmbiguousImports(t *testing.T) {
	c := New()
	if err := c.registerStruct("Thing", StructSig{PackageID: "pkg:one", Public: true}); err != nil {
		t.Fatalf("register pkg:one struct: %v", err)
	}
	if err := c.registerStruct("Thing", StructSig{PackageID: "pkg:two", Public: true}); err != nil {
		t.Fatalf("register pkg:two struct: %v", err)
	}
	c.currentPackage = "pkg:one"
	sig, status := c.resolveStruct("Thing")
	if status != typeLookupFound {
		t.Fatalf("expected current-package struct resolution, got status %v", status)
	}
	if sig.PackageID != "pkg:one" {
		t.Fatalf("expected pkg:one struct, got %q", sig.PackageID)
	}
}

func TestTypeRegistryMarksImportedStructsAmbiguousWhenMultiplePackagesExportSameName(t *testing.T) {
	c := New()
	if err := c.registerStruct("Thing", StructSig{PackageID: "pkg:one", Public: true}); err != nil {
		t.Fatalf("register pkg:one struct: %v", err)
	}
	if err := c.registerStruct("Thing", StructSig{PackageID: "pkg:two", Public: true}); err != nil {
		t.Fatalf("register pkg:two struct: %v", err)
	}
	c.currentPackage = "main"
	c.bareImports["main"] = map[string]bool{"pkg:one": true, "pkg:two": true}
	_, status := c.resolveStruct("Thing")
	if status != typeLookupAmbiguous {
		t.Fatalf("expected ambiguous imported struct resolution, got status %v", status)
	}
}

func TestTypeRegistryIgnoresPrivateImportedInterfaceWhenResolvingBounds(t *testing.T) {
	c := New()
	if err := c.registerInterface("Named", InterfaceSig{PackageID: "pkg:one", Public: false}); err != nil {
		t.Fatalf("register private interface: %v", err)
	}
	if err := c.registerInterface("Named", InterfaceSig{PackageID: "pkg:two", Public: true}); err != nil {
		t.Fatalf("register public interface: %v", err)
	}
	c.currentPackage = "main"
	c.bareImports["main"] = map[string]bool{"pkg:one": true, "pkg:two": true}
	sig, status := c.resolveInterface("Named")
	if status != typeLookupFound {
		t.Fatalf("expected visible imported interface resolution, got status %v", status)
	}
	if sig.PackageID != "pkg:two" {
		t.Fatalf("expected public pkg:two interface, got %q", sig.PackageID)
	}
}

func TestTypeRegistryResolvesSamePackageEnumBeforeImportedDuplicate(t *testing.T) {
	c := New()
	if err := c.registerEnum("Role", EnumSig{PackageID: "pkg:main", Public: false, Variants: map[string]bool{"Guest": true}}); err != nil {
		t.Fatalf("register same-package enum: %v", err)
	}
	if err := c.registerEnum("Role", EnumSig{PackageID: "pkg:util", Public: true, Variants: map[string]bool{"Admin": true}}); err != nil {
		t.Fatalf("register imported enum: %v", err)
	}
	c.currentPackage = "pkg:main"
	sig, status := c.resolveEnum("Role")
	if status != typeLookupFound {
		t.Fatalf("expected same-package enum resolution, got status %v", status)
	}
	if !sig.Variants["Guest"] || sig.PackageID != "pkg:main" {
		t.Fatalf("expected same-package enum variants, got %+v", sig)
	}
}

func TestValueRegistryResolvesCurrentPackageFunctionBeforeAmbiguousImports(t *testing.T) {
	c := New()
	if err := c.registerFunction("helper", FuncSig{PackageID: "pkg:one", Public: true}); err != nil {
		t.Fatalf("register pkg:one function: %v", err)
	}
	if err := c.registerFunction("helper", FuncSig{PackageID: "pkg:two", Public: true}); err != nil {
		t.Fatalf("register pkg:two function: %v", err)
	}
	c.currentPackage = "pkg:one"
	sig, status := c.resolveFunction("helper")
	if status != typeLookupFound {
		t.Fatalf("expected current-package function resolution, got status %v", status)
	}
	if sig.PackageID != "pkg:one" {
		t.Fatalf("expected pkg:one function, got %q", sig.PackageID)
	}
}

func TestValueRegistryIgnoresPrivateImportedGlobalWhenSingleVisibleCandidateExists(t *testing.T) {
	c := New()
	if err := c.registerGlobal("answer", GlobalSymbol{PackageID: "pkg:one", Public: false, Type: ast.TypeInt}); err != nil {
		t.Fatalf("register private global: %v", err)
	}
	if err := c.registerGlobal("answer", GlobalSymbol{PackageID: "pkg:two", Public: true, Type: ast.TypeInt}); err != nil {
		t.Fatalf("register public global: %v", err)
	}
	c.currentPackage = "main"
	c.bareImports["main"] = map[string]bool{"pkg:one": true, "pkg:two": true}
	g, status := c.resolveGlobalSymbol("answer")
	if status != typeLookupFound {
		t.Fatalf("expected visible imported global resolution, got status %v", status)
	}
	if g.PackageID != "pkg:two" {
		t.Fatalf("expected public pkg:two global, got %q", g.PackageID)
	}
}

func TestTypeRegistryDoesNotResolveImportedStructWithoutBareImportBinding(t *testing.T) {
	c := New()
	if err := c.registerStruct("Thing", StructSig{PackageID: "pkg:util", Public: true}); err != nil {
		t.Fatalf("register imported struct: %v", err)
	}
	c.currentPackage = "main"
	_, status := c.resolveStruct("Thing")
	if status != typeLookupMissing {
		t.Fatalf("expected missing imported struct without bare binding, got status %v", status)
	}
}

func TestValueRegistryDoesNotResolveImportedFunctionWithoutBareImportBinding(t *testing.T) {
	c := New()
	if err := c.registerFunction("helper", FuncSig{PackageID: "pkg:util", Public: true}); err != nil {
		t.Fatalf("register imported function: %v", err)
	}
	c.currentPackage = "main"
	_, status := c.resolveFunction("helper")
	if status != typeLookupMissing {
		t.Fatalf("expected missing imported function without bare binding, got status %v", status)
	}
}

func TestBreakAndContinueOutsideLoopRejected(t *testing.T) {
	for _, kw := range []string{"break", "continue"} {
		src := "fn main(): void {\n    " + kw + "\n}\n"
		prog := parseProgramForSema(t, src)
		err := New().Check(prog)
		if err == nil || !strings.Contains(err.Error(), "only allowed inside a loop") {
			t.Fatalf("expected loop-only error for %s, got: %v", kw, err)
		}
	}
}

func TestCompoundAssignmentValidation(t *testing.T) {
	constSrc := "fn main(): void {\n    const x = 1\n    x += 2\n}\n"
	if err := New().Check(parseProgramForSema(t, constSrc)); err == nil || !strings.Contains(err.Error(), "cannot assign to const") {
		t.Fatalf("expected const assignment error, got: %v", err)
	}
	badModSrc := "fn main(): void {\n    let x = 1.5\n    x %= 0.5\n}\n"
	if err := New().Check(parseProgramForSema(t, badModSrc)); err == nil || !strings.Contains(err.Error(), "only supports int") {
		t.Fatalf("expected modulo float error, got: %v", err)
	}
	mismatchSrc := "fn main(): void {\n    let x = 1\n    x += \"a\"\n}\n"
	if err := New().Check(parseProgramForSema(t, mismatchSrc)); err == nil || !strings.Contains(err.Error(), "matching operands") {
		t.Fatalf("expected operand mismatch error, got: %v", err)
	}
}

func TestArrayValidationErrors(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "empty without type",
			src:  "fn main(): void {\n    let xs = []\n    println(len(xs))\n}\n",
			want: "explicit element type",
		},
		{
			name: "element mismatch",
			src:  "fn main(): void {\n    let xs = [1, \"two\"]\n    println(len(xs))\n}\n",
			want: "array element 1 expected int, got string",
		},
		{
			name: "non-int index",
			src:  "fn main(): void {\n    let xs = [1, 2]\n    println(xs[\"0\"])\n}\n",
			want: "array index must be int",
		},
		{
			name: "index non-array",
			src:  "fn main(): void {\n    let x = 42\n    println(x[0])\n}\n",
			want: "cannot index into non-array",
		},
		{
			name: "array equality rejected",
			src:  "fn main(): void {\n    let a = [1]\n    let b = [1]\n    println(a == b)\n}\n",
			want: "arrays cannot be compared",
		},
		{
			name: "const array element mutation rejected",
			src:  "fn main(): void {\n    const a = [1, 2]\n    a[0] = 9\n}\n",
			want: "cannot assign to const",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := New().Check(parseProgramForSema(t, tc.src))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected error containing %q, got: %v", tc.want, err)
			}
		})
	}
}

func TestForInValidationErrors(t *testing.T) {
	badIter := "fn main(): void {\n    for x in 42 {\n        println(x)\n    }\n}\n"
	if err := New().Check(parseProgramForSema(t, badIter)); err == nil || !strings.Contains(err.Error(), "for-in requires an array or integer range") {
		t.Fatalf("expected for-in iterable error, got: %v", err)
	}
	badRange := "fn main(): void {\n    for i in 0..\"10\" {\n        println(i)\n    }\n}\n"
	if err := New().Check(parseProgramForSema(t, badRange)); err == nil || !strings.Contains(err.Error(), "for range end must be int") {
		t.Fatalf("expected for range end error, got: %v", err)
	}
	constLoopVar := "fn main(): void {\n    for i in 0..3 {\n        i = 9\n        println(i)\n    }\n}\n"
	if err := New().Check(parseProgramForSema(t, constLoopVar)); err == nil || !strings.Contains(err.Error(), "cannot assign to const 'i'") {
		t.Fatalf("expected immutable loop var error, got: %v", err)
	}
}

func TestClosureValidationErrors(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "reassign captured outer local",
			src:  "fn main(): void {\n    let x = 1\n    let f = fn(): int {\n        x = 2\n        return x\n    }\n    println(f())\n}\n",
			want: "cannot assign to captured variable 'x' inside closure",
		},
		{
			name: "break inside closure inside loop",
			src:  "fn main(): void {\n    for i in 0..3 {\n        let f = fn(): void {\n            break\n        }\n        f()\n        let _ = i\n    }\n}\n",
			want: "'break' is only allowed inside a loop",
		},
		{
			name: "call non-function value",
			src:  "fn main(): void {\n    let x = 5\n    let _ = x(1)\n}\n",
			want: "cannot call non-function variable 'x' of type int",
		},
		{
			name: "closure arg count mismatch",
			src:  "fn main(): void {\n    let f = fn(a: int): int { return a }\n    let _ = f(1, 2)\n}\n",
			want: "expects 1 args, got 2",
		},
		{
			name: "closure arg type mismatch",
			src:  "fn main(): void {\n    let f = fn(a: int): int { return a }\n    let _ = f(\"hi\")\n}\n",
			want: "arg 1 to function value expected int got string",
		},
		{
			name: "function equality rejected",
			src:  "fn main(): void {\n    let a = fn(x: int): int { return x }\n    let b = fn(x: int): int { return x }\n    let _ = (a == b)\n}\n",
			want: "functions cannot be compared",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := New().Check(parseProgramForSema(t, tc.src))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected error containing %q, got: %v", tc.want, err)
			}
		})
	}
}

func TestMapValidationErrors(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "non-hashable map key",
			src:  "fn main(): void {\n    let m = Map[[]int, int]{}\n    println(len(m))\n}\n",
			want: "map key type 'Array[int]' must be int, float, bool, string, or enum",
		},
		{
			name: "map key mismatch on index",
			src:  "fn main(): void {\n    let m = Map[string, int]{}\n    println(m[123])\n}\n",
			want: "map key expected string, got int",
		},
		{
			name: "map value mismatch on literal",
			src:  "fn main(): void {\n    let m = Map[string, int] { \"a\": \"bad\" }\n    println(len(m))\n}\n",
			want: "map value expected int, got string",
		},
		{
			name: "map equality rejected",
			src:  "fn main(): void {\n    let a = Map[string, int]{}\n    let b = Map[string, int]{}\n    let _ = (a == b)\n}\n",
			want: "maps cannot be compared",
		},
		{
			name: "direct map struct field mutation rejected",
			src:  "struct P { x: int }\nfn main(): void {\n    let m = Map[string, P] { \"a\": P { x: 1 } }\n    m[\"a\"].x = 2\n}\n",
			want: "cannot assign directly to struct field of map entry",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := New().Check(parseProgramForSema(t, tc.src))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected error containing %q, got: %v", tc.want, err)
			}
		})
	}
}

func TestTryAndWildcardValidationErrors(t *testing.T) {
	prelude := "struct Error { message: string }\nstruct Result[T, E] { is_ok: bool\n value: T\n err: E }\n"
	cases := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "try on non-result",
			src:  prelude + "fn f(): Result[int, Error] {\n    let x = 5?\n    return Result[int, Error] { is_ok: true, value: x, err: Error { message: \"\" } }\n}\nfn main(): void {}\n",
			want: "'?' requires a Result[T, E] expression",
		},
		{
			name: "try in non-result function",
			src:  prelude + "fn f(): int {\n    return parse_int(\"1\")?\n}\nfn main(): void {}\n",
			want: "'?' can only be used in a function returning Result",
		},
		{
			name: "try error type mismatch",
			src:  prelude + "fn f(r: Result[int, string]): Result[int, Error] {\n    let x = r?\n    return Result[int, Error] { is_ok: true, value: x, err: Error { message: \"\" } }\n}\nfn main(): void {}\n",
			want: "'?' error type mismatch",
		},
		{
			name: "guarded wildcard rejected",
			src:  "enum C { R, G }\nfn f(c: C): int {\n    return match c { _ if true: 1 }\n}\nfn main(): void {}\n",
			want: "wildcard match arm '_' cannot have a guard",
		},
		{
			name: "arm after wildcard rejected",
			src:  "enum C { R, G }\nfn f(c: C): int {\n    return match c { _: 1, R: 2 }\n}\nfn main(): void {}\n",
			want: "unreachable match arm after wildcard '_'",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			prog := parseProgramForSema(t, tc.src)
			err := New().Check(prog)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected error containing %q, got: %v", tc.want, err)
			}
		})
	}
}

func TestPayloadEnumValidationErrors(t *testing.T) {
	enumDef := "enum Shape { Circle(float), Rect(float, float), Point }\n"
	cases := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "missing payload args",
			src:  enumDef + "fn main(): void { let _ = Circle }\n",
			want: "requires 1 payload arguments",
		},
		{
			name: "wrong payload arg count",
			src:  enumDef + "fn main(): void { let _ = Rect(1.0) }\n",
			want: "expects 2 payload arguments, got 1",
		},
		{
			name: "wrong payload arg type",
			src:  enumDef + "fn main(): void { let _ = Circle(\"bad\") }\n",
			want: "payload 1 expected float, got string",
		},
		{
			name: "unit variant called with args",
			src:  enumDef + "fn main(): void { let _ = Point(1) }\n",
			want: "takes no payload arguments",
		},
		{
			name: "missing match bindings",
			src:  enumDef + "fn main(): void { let s = Point\n let _ = match s { Circle: 1, _: 0 } }\n",
			want: "expects 1 payload bindings, got 0",
		},
		{
			name: "duplicate pattern binding",
			src:  enumDef + "fn main(): void { let s = Point\n let _ = match s { Rect(x, x): x, _: 0.0 } }\n",
			want: "duplicate pattern binding 'x'",
		},
		{
			name: "payload enum equality rejected",
			src:  enumDef + "fn main(): void { let a = Point\n let b = Point\n let _ = (a == b) }\n",
			want: "tagged payload enum 'Shape' cannot be compared",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := New().Check(parseProgramForSema(t, tc.src))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected error containing %q, got: %v", tc.want, err)
			}
		})
	}
}

func parseProgramForSema(t *testing.T, src string) *ast.Program {
	t.Helper()
	tokens, err := lexer.New(src).Tokenize()
	if err != nil {
		t.Fatalf("tokenize: %v", err)
	}
	prog, err := parser.New(tokens).ParseProgram()
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return prog
}
