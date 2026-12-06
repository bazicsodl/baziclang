# Bazic Release Process

This document defines the release process for Bazic.

## Versioning policy
- Releases follow `MAJOR.MINOR.PATCH`.
- `MAJOR`: incompatible language or CLI changes.
- `MINOR`: backward-compatible feature additions.
- `PATCH`: bug fixes and performance improvements.

## Stability promise (v1.0)
- v1.0 guarantees stable syntax and semantics as defined in `LANGUAGE.md`.
- Breaking changes are **major‑version only** and must include a migration guide.
- Deprecations require **at least one minor release** before removal.
- Stdlib surface is stable for v1.0, except where marked experimental in docs.

## Channels
- `nightly`: every commit to main.
- `beta`: release candidates.
- `stable`: signed release with changelog and migration notes.

## Release steps
1. Run the local validation path that matches the intended release depth:
   - `.\scripts\dev_validate.ps1 -Mode full` before ordinary release prep
   - `.\scripts\dev_validate.ps1 -Mode release` before stable release-readiness work
   - add `-JsonOut .\out\dev-validate.release.json` if you want a saved machine-readable record of the local gate run
2. Ensure CI gates are green.
3. Build release artifacts: `tools/release/build.ps1` or `tools/release/build.sh`.
4. Package and checksum: `tools/release/package.ps1` or `tools/release/package.sh`.
   - This now writes `dist/packages/RELEASE_MANIFEST.txt` and `dist/packages/VERIFY_CHECKSUMS_WINDOWS.txt` alongside `SHA256SUMS.txt`.
5. Sign binaries: `tools/release/sign.ps1` (Windows) / `tools/release/sign.sh` (macOS).
6. Build installers: `tools/release/installer.ps1` (MSI) / `tools/release/installer.sh` (PKG).
   - If WiX is not installed, run `tools/release/install_wix.ps1`.
7. Verify the final `dist/` layout before publish: `tools/release/verify.ps1 -RequireMsi` or `tools/release/verify.sh` with `REQUIRE_MSI=1`.
8. Update `LANGUAGE.md` version header if needed.
9. Update `MIGRATIONS.md` with changes since last release.
10. Update `CHANGELOG.md` (or release notes section in README).
11. Tag release: `vX.Y.Z`.
12. Publish binaries and `bazic.lock.json` schema if changed.
13. Publish SBOM and checksums.
14. Audit benchmark baselines with `scripts/bench_audit.ps1`; if new CI captures were promoted, ensure `bench/baseline.xml` matches the intended platform snapshot.
15. For a stable release-readiness run, dispatch the CI workflow with `release_readiness=true`.
    - This turns on the strict benchmark baseline audit automatically.
    - It only reports success after `quality-gates`, `runtime-bench-gate`, `bench-baseline-audit`, and `compat-matrix` all pass.
16. If local validation was captured with `dev_validate.ps1 -JsonOut`, keep that JSON summary with the release-prep notes so failures and durations are auditable.

## Required artifacts
- `bazc` binary (native + wasm toolchain support).
- `bazic.lock.json` schema version in release notes.
- SBOM (`bazic.sbom.json`).
- Checksums for binaries.

## Backward compatibility
- Only `MAJOR` releases may break source compatibility.
- `MINOR` releases must keep existing code compiling with no changes.
- Deprecations require at least one minor release before removal.
