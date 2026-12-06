package compiler

import "testing"

func FuzzCompileToGo(f *testing.F) {
	for _, seed := range []string{
		`fn main(): void { println("hello"); }`,
		`fn add(a: int, b: int): int { return a + b; } fn main(): void { println(str(add(1, 2))); }`,
		`enum Role { Admin, User } fn main(): void { let r = Admin; match r { Admin: { println("a"); } User: { println("u"); } } }`,
		`struct Box[T] { value: T } fn main(): void { let b = Box[int]{ value: 1 }; println(str(b.value)); }`,
		`import "std"; fn main(): void { let x = parse_int("42"); if x.is_ok { println(str(x.value)); } }`,
		`package main

fn main(): void {
    let i = 0
    while (i < 3) {
        println(str(i))
        i = (i + 1)
    }
}`,
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("CompileToGo panicked for %q: %v", input, r)
			}
		}()
		_, _ = CompileToGo(input)
	})
}
