# Contributing

This repo now has a few maintained local validation paths. Use them instead of reconstructing CI by hand.

## Local validation

Run from the repo root:

```powershell
.\scripts\dev_validate.ps1 -Mode quick
.\scripts\dev_validate.ps1 -Mode full
.\scripts\dev_validate.ps1 -Mode release
.\scripts\dev_validate.ps1 -Mode release -JsonOut .\out\dev-validate.release.json
```

Modes:
- `quick`: package sync, compiler/unit tests, package verify, formatter check, lint
- `full`: `quick` plus Bazic checks/tests and Go conformance
- `release`: `full` plus LLVM conformance, runtime bench gate, strict bench baseline audit, smoke builds, and SBOM

Recommended workflow:
- ordinary compiler/runtime changes: `quick`
- language/backend/runtime changes: `full`
- release-hardening or CI gate changes: `release`

Automation notes:
- pass `-Json` to emit a machine-readable run summary to stdout
- pass `-JsonOut <file>` to capture the same summary on disk for local wrappers or release prep logs

## Package workflow

The repo uses the local package manager during tests and examples.

```powershell
go run .\cmd\bazc\ pkg sync
go run .\cmd\bazc\ pkg verify
```

If package integrity fails, fix that before debugging downstream compiler behavior.

## Benchmark workflow

Use the focused scripts before attempting small perf changes:

```powershell
.\scripts\bench_focus.ps1 -Name jwt_sign_verify -Backend go -Iterations 9 -Warmup 2
.\scripts\bench_profile.ps1 -Name jwt_sign_verify -Repeat 12 -List main.__std_hmac_sha256_sum
```

Use the gate only after a candidate change looks real:

```powershell
.\scripts\bench_gate.ps1 -Backend llvm
```

Baseline/audit helpers:

```powershell
.\scripts\bench_audit.ps1
.\scripts\bench_audit.ps1 -RequireAll
```

## Compiler hardening fixtures

Checked-in compiler corpus fixtures live under:

- `internal/compiler/testdata/corpus/entry`
- `internal/compiler/testdata/corpus/entry_negative`
- `internal/compiler/testdata/corpus/source`

Fixture conventions are documented in:

- `internal/compiler/testdata/corpus/README.md`

Use fixtures for new project-layout, import, package, and visibility regressions instead of adding more bespoke inline setup when possible.

## Parity fixtures

Checked-in Go-vs-LLVM parity fixtures live under:

- `internal/compiler/testdata/parity`

Add stable std/runtime parity cases there when you want a reusable fixture instead of another inline parity test.

## Scope guidance

Before widening a change:
- keep compiler contract changes aligned with `RUNTIME_CONTRACT.md`, `RELEASE_SCOPE.md`, and `STDLIB_TIERS.md`
- avoid changing release/support promises casually; those are enforced in code and docs now
- prefer measured perf changes over speculative helper rewrites

## Notes

- Set no manual `BAZIC_HOME` override when using `dev_validate.ps1`; the script forces repo-local resolution.
- The local validation path intentionally mirrors CI structure, so it can take time, especially `full` and `release`.
