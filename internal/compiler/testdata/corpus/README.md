Compiler corpus fixture conventions:

- `entry/`
  Positive multi-file project cases.
  Default entry file is `main.bz`.
  Optional `entry.txt` overrides the relative entry path.

- `entry_negative/`
  Negative multi-file project cases.
  Must include `expected.txt` with an error substring expected from `CheckEntry(...)`.
  Optional `entry.txt` overrides the relative entry path.

- `source/`
  Positive single-source cases for `CompileToGo(src)`.

Guidelines:

- Keep fixtures minimal and purpose-built.
- Prefer relative-import cases unless package-manager behavior is the thing under test.
- Use one directory per project-layout case so future regressions can be added without editing test logic.
