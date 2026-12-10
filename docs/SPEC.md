# Bazic-Lang v1.0 Language Specification

**Status:** Stable v1.0 Specification  
**Compiler Pipeline:** `Lexer -> Parser -> AST -> Semantic Analysis & Type Checker -> HIR -> MIR (CFG + Optimizations) -> Native LLVM Backend (ARC) / Go Backend`  
**Package Manager:** `axiom-pm` (`axiom.toml` + `axiom.lock`)

---

## 1. Design Philosophy

Bazic-Lang is a statically typed, ahead-of-time (AOT) compiled general-purpose programming language. Programs compile directly to native machine executables (via LLVM IR + Clang) or static/shared C-ABI libraries, with a secondary Go backend for rapid portability and WebAssembly.

- **No interpreter**: Source code is compiled to machine code.
- **Deterministic memory management**: The native LLVM backend uses **Automatic Reference Counting (ARC)** with atomic reference counts, stack-allocated value types, copy-on-write slices, and per-element container destructors.
- **Memory & null safety**: No implicit `null`/`nil` pointers in user code; fallible operations return `Option[T]` or `Result[T, Error]`.

---

## 2. Lexical Structure

### 2.1 Comments
- Single-line comments: `// ...`
- Documentation comments: `/// ...` (extracted by `bazic doc` and surfaced in `bazlsp` hover)
- Block comments: `/* ... */`

### 2.2 Literals
- **Integers** (`int`, signed 64-bit): decimal (`42`), hexadecimal (`0xFF`), binary (`0b1010`).
- **Floats** (`float`, IEEE 754 64-bit): `3.14`, `1e-6`.
- **Booleans** (`bool`): `true`, `false`.
- **Strings** (`string`, UTF-8): `"hello"`, escape sequences (`\n`, `\r`, `\t`, `\\`, `\"`, `\${`), and string interpolation (`"Hello, ${name}!"`).

### 2.3 Keywords
`package`, `import`, `as`, `pub`, `let`, `const`, `fn`, `struct`, `enum`, `interface`, `impl`, `if`, `else`, `while`, `for`, `in`, `break`, `continue`, `match`, `return`, `true`, `false`.  
Contextual keywords: `extern` (in `extern "C" fn ...`).

---

## 3. Type System

### 3.1 Primitive Types
| Type | Representation (LLVM Native) | C ABI Equivalent |
|---|---|---|
| `int` | `i64` (signed 64-bit) | `int64_t` |
| `float` | `double` (IEEE 754 64-bit) | `double` |
| `bool` | `i8` (`0` or `1`) | `bool` |
| `string` | `ptr` (ARC-managed NUL-terminated UTF-8) | `const char *` |
| `void` | `void` | `void` |

### 3.2 Composite & Generic Types
- **Arrays**: `[]T` (or `Array[T]`) — dynamic growable arrays with bounds checking, `len(a)`, `push(a, v)`, indexing `a[i]`, and slicing `a[start..end]`, `a[start..]`, `a[..end]`.
- **Hash Maps**: `Map[K, V]` — open-addressing hash tables supporting `len(m)`, `has(m, k)`, `delete(m, k)`, `keys(m)`, `m[k]`, and `m[k] = v`.
- **Structs**: `struct Point { x: float, y: float }` and generic structs `struct Box[T] { value: T }`.
- **Enums & Tagged Unions**:
  - Plain enums: `enum Color { Red, Green, Blue }`
  - Payload enums: `enum Shape { Circle(float), Rect(float, float), Point }`
- **Interfaces & Implementations**: `interface Printable { fn format(): string }` and `impl User: Printable`.
- **Function Types & Closures**: `fn(int, int): int` — first-class functions and value-snapshot closures.
- **Safety Prelude**: `Error`, `Option[T]`, `Result[T, E]`, `ok`, `err`, `some`, `none`, `assert`, `assert_msg`.

---

## 4. Expressions & Control Flow

- **Operators**:
  - Arithmetic: `+`, `-`, `*`, `/`, `%` (checked overflow via `--check-overflow` or `-g` on LLVM)
  - Compound assignment: `+=`, `-=`, `*=`, `/=`, `%=`
  - Comparison: `==`, `!=`, `<`, `<=`, `>`, `>=`
  - Short-circuit logical: `&&`, `||`, `!`
  - Bitwise: `&`, `|`, `^`, `<<`, `>>`, `~`
  - Error propagation: `expr?` inside functions returning `Result[T, E]`
- **Control Flow**: `if / else`, `while`, `for item in arr`, `for i in start..end`, `break`, `continue`, `match` statements and expressions (exhaustive, with optional payload destructuring, guards `if cond`, and wildcard `_`).

---

## 5. Memory Model (Native LLVM ARC)

- **Primitives and structs** live on the stack (passed by value).
- **Heap-allocated objects** (`string`, `[]T` buffers, `Map[K, V]`, closure environments) are prefixed with a 32-byte atomic `BazicArcHeader { magic, refcount, kind, flags, drop_fn }`.
- Static string literals carry an immortal header (`refcount = -1`), so retain/release is a safe no-op.
- Containers holding managed element types (`[]string`, `[][]T`, `Map[K, string]`, `Map[K, []T]`) register per-element drop callbacks so nested structures reclaim deterministically when their refcount hits zero.
- **Diagnostics**: Set `BAZIC_ARC_STATS=1` on any compiled native executable to print `[bazic-arc] live=<N> freed=<M>` on exit.

---

## 6. Modules, Visibility & `axiom-pm`

- Declarations are package-private by default; mark exported APIs with `pub`.
- Projects are configured via `axiom.toml` (or legacy `bazic.mod.json`) and locked via Ed25519-signed `axiom.lock`.
- `axiom-pm` resolves local path, Git (`tag`/`branch`/`rev`), and SemVer 2.0 HTTP registry dependencies using a backtracking diamond solver and content-addressed SHA-256 cache (`~/.axiom/cache`).

---

## 7. Foreign Function Interface (C FFI) & Embedding

### Calling C from Bazic
```bazic
extern "C" fn sin(x: float): float
extern "C" fn my_c_kernel(a: int, b: int): int
```
Link object files, static libraries, or system libraries via `BAZIC_CLANG_FLAGS`.

### Embedding Bazic in C / C++ / Swift / Android NDK
```bash
bazc build --backend llvm --emit staticlib -o libmylib.a mylib.bz
```
Produces `libmylib.a` and an auto-generated C header `libmylib.h` for all `pub fn` exports (no `main()` required).

---

## 8. Standard Library Overview (`import "std"`)

| Module | Capabilities |
|---|---|
| `std/io`, `std/fs`, `std/path`, `std/os` | Stdin/stdout, filesystem CRUD, paths, env vars, args, home/temp dirs |
| `std/collections` | O(1) `StringBuilder`, `StringSet`, `IntSet`, `arr_map`, `arr_filter`, `arr_reduce`, `arr_reverse`, `arr_sort_ints`, `arr_sort_by` |
| `std/math` | Constants (`MATH_PI`, `MATH_E`, `MATH_TAU`), `math_sqrt`, `math_pow`, trig, `math_log`, `math_exp`, `math_floor`/`ceil`/`round`, clamp/min/max |
| `std/sync` | Native OS threads (`thread_spawn`/`thread_join`), `Mutex`, thread-safe `Channel` |
| `std/net`, `std/http`, `std/ws` | Raw TCP & UDP sockets, HTTP client/server, RFC 6455 WebSocket client & server |
| `std/process` | Subprocess execution (`proc_run`) capturing exit code, stdout, stderr |
| `std/regex` | Linear-time Thompson NFA regular expressions (`regex_match`, `regex_find`, `regex_replace`) |
| `std/compress` | RFC 1952/1951 GZIP compression & decompression (`gzip_compress_base64`, `gzip_decompress_base64`) |
| `std/json`, `std/base64`, `std/crypto`, `std/jwt`, `std/auth` | JSON parsing/escaping, Base64, SHA-256, HMAC-SHA256, CSPRNG, HS256 JWT, bcrypt |
| `std/time`, `std/log`, `std/db`, `std/session`, `std/web`, `std/desktop` | Timestamps/sleep, structured JSON logging, SQL/SQLite, sessions, web/desktop helpers |
