# Bazic Language Specification (v1 Draft)

Status note: this file is a draft companion overview. `LANGUAGE.md` is the authoritative v1.0 specification when the two documents differ.

This document summarizes the intended stable surface area for Bazic v1.0. It is a companion overview for planning, examples, and release communication. The v1 policy is: **no breaking changes** without a major version bump.

## 1. Lexical Structure
- Source files are UTF-8 text.
- Comments:
  - Line comment: `// ...`
- Identifiers: ASCII letters, digits, and `_`, not starting with a digit.
- Keywords include: `package`, `pub`, `fn`, `let`, `const`, `if`, `else`, `while`, `return`, `struct`, `enum`, `interface`, `impl`, `match`, `import`, `as`, `true`, `false`.
- Semicolons are optional; newlines terminate statements unless inside `(...)` or `[...]`.

## 2. Types
### Primitive types
- `int` (signed 64-bit)
- `float` (IEEE 64-bit)
- `bool`
- `string`
- `void`

### Generic types
- `Option[T]`
- `Result[T,E]`
- Imported package generics may be qualified: `util.Box[int]`

### Structs
```
struct User {
  id: int
  name: string
}
```

### Enums
```
enum Role { Admin, User, Guest }
```

### Interfaces
```
interface Named { fn label(self: User): string; }
```

## 3. Literals
- `int`: `123`, `-5`
- `float`: `3.14`, `-0.1`
- `bool`: `true`, `false`
- `string`: double-quoted, supports escape sequences (`\n`, `\t`, `\"`)

## 4. Declarations
### Functions
```
fn add(a: int, b: int): int { return a + b }
pub fn exported(): int { return 1 }
```

### Global variables
```
const VERSION = "1.0"
let counter = 0
pub const ANSWER = 42
```

### Imports
```
import "std"
import "std" as core
import "./local_module"
```

### Packages
```bazic
package main
```
- Entry files may omit the declaration; omission is treated as `package main`.
- Relative imports are treated as same-package files and must agree on package name when declared.
- Imported packages must not declare `package main`.
- Absolute/package imports are package-bound. Access imported exports through the package binding: `import "util"` => `util.answer`, `util.Box[int]`; `import "util" as tools` => `tools.answer`, `tools.Box[int]`.
- `pub` marks exported top-level declarations in imported packages.
- Imported packages that use `pub` become explicit-visibility packages: unmarked functions, globals, and types are package-private.
- Imported packages with no `pub` declarations keep legacy all-public behavior. Non-aliased legacy imports may still expose bare names for compatibility, but qualified access remains supported.
- Imported packages that opt into `pub` do not leak bare imported names into the caller; use qualified package access for values and types.
- Imported package types may be referenced with qualified names such as `util.Visible`, `util.Box[int]`, and `util.Named`.

## 5. Statements
- `let`, `const` declarations
- assignment (`name = expr` or `obj.field = expr`)
- `if` / `else`
- `while`
- `return`
- expression statement

## 6. Expressions
- arithmetic: `+ - * / %`
- comparisons: `== != < <= > >=`
- boolean: `&& || !`
- string: `+` for concatenation
- calls: `fn(...)`
- member access: `obj.field`
- qualified imported types: `util.Type`, `util.Type[T]`
- qualified imported enum variants in expressions and match arms: `util.Admin`
- method call: `obj.method()` is sugar for `Type_method(obj)` if compatible

## 6.1 Const Rules
- `const` binds an immutable value.
- Assigning to a `const` (including its fields) is a type error.

## 7. Control Flow
### if / else
```
if cond { ... } else { ... }
```

### while
```
while cond { ... }
```

### match
```
match role {
  Admin: { ... }
  User: { ... }
  Guest: { ... }
}
```

## 8. Options & Results
Built-in helpers:
- `some(value)` / `none(fallback)`
- `ok(value, err)` / `err(fallback, err)`
- `unwrap_or(opt, fallback)`
- `result_or(res, fallback)`

## 9. Standard Library (v1 Surface)
The stdlib package `std` is stable under v1. See `std/README.md` for full API list.

## 10. Runtime Targets
- Go backend (release default)
- LLVM backend (experimental native backend)
- WASM backend via the Go backend (UI/web)

Compatibility requirements are defined in `COMPATIBILITY_MATRIX.md`.

## 11. Errors
Errors are values (no exceptions). Runtime may abort on unrecoverable conditions; this is documented in `SAFETY.md`.

## 12. SemVer & Stability
See `STABILITY_POLICY.md`.
