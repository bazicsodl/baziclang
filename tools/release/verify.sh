#!/usr/bin/env bash
set -euo pipefail

OUT_DIR="${1:-dist/release}"
PACKAGE_DIR="${2:-dist/packages}"
REQUIRE_MSI="${REQUIRE_MSI:-0}"
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT_DIR"

assert_path_exists() {
  local path="$1"
  local desc="$2"
  [[ -e "$path" ]] || { echo "missing $desc: $path" >&2; exit 1; }
}

assert_checksums() {
  local checksum_file="$1"
  local artifact="$2"
  local rel="${artifact#"$ROOT_DIR"/}"
  local expected
  expected="$(awk -v target="$rel" '$2 == target { print $1 }' "$checksum_file")"
  [[ -n "$expected" ]] || { echo "missing checksum entry for $rel" >&2; exit 1; }
  local actual
  actual="$(sha256sum "$artifact" | awk '{print $1}')"
  [[ "$actual" == "$expected" ]] || { echo "checksum mismatch for $rel" >&2; exit 1; }
}

for target in windows-amd64 linux-amd64 darwin-amd64 darwin-arm64; do
  assert_path_exists "$OUT_DIR/$target" "release target $target"
  case "$target" in
    windows-amd64)
      ext=".exe"
      ;;
    *)
      ext=""
      ;;
  esac
  assert_path_exists "$OUT_DIR/$target/bazic$ext" "$target bazic binary"
  assert_path_exists "$OUT_DIR/$target/bazc$ext" "$target bazc binary"
  assert_path_exists "$OUT_DIR/$target/bazlsp$ext" "$target bazlsp binary"
  assert_path_exists "$OUT_DIR/$target/std" "$target std dir"
  assert_path_exists "$OUT_DIR/$target/runtime" "$target runtime dir"
done

required_files=(
  "$PACKAGE_DIR/bazic-windows-amd64.zip"
  "$PACKAGE_DIR/bazic-linux-amd64.tar.gz"
  "$PACKAGE_DIR/bazic-darwin-amd64.tar.gz"
  "$PACKAGE_DIR/bazic-darwin-arm64.tar.gz"
  "$PACKAGE_DIR/SHA256SUMS.txt"
  "$PACKAGE_DIR/VERIFY_CHECKSUMS_WINDOWS.txt"
  "$PACKAGE_DIR/RELEASE_MANIFEST.txt"
  "$OUT_DIR/bazic.sbom.json"
)

if [[ "$REQUIRE_MSI" == "1" ]]; then
  required_files+=("$PACKAGE_DIR/bazic-windows-amd64.msi")
fi

for file in "${required_files[@]}"; do
  assert_path_exists "$file" "$file"
done

checksum_file="$PACKAGE_DIR/SHA256SUMS.txt"
checksummed_files=(
  "$PACKAGE_DIR/bazic-windows-amd64.zip"
  "$PACKAGE_DIR/bazic-linux-amd64.tar.gz"
  "$PACKAGE_DIR/bazic-darwin-amd64.tar.gz"
  "$PACKAGE_DIR/bazic-darwin-arm64.tar.gz"
  "$OUT_DIR/bazic.sbom.json"
)
if [[ "$REQUIRE_MSI" == "1" ]]; then
  checksummed_files+=("$PACKAGE_DIR/bazic-windows-amd64.msi")
fi

for file in "${checksummed_files[@]}"; do
  assert_checksums "$checksum_file" "$file"
done

grep -q 'SHA256SUMS.txt' "$PACKAGE_DIR/VERIFY_CHECKSUMS_WINDOWS.txt" || {
  echo "VERIFY_CHECKSUMS_WINDOWS.txt does not reference SHA256SUMS.txt" >&2
  exit 1
}

manifest="$PACKAGE_DIR/RELEASE_MANIFEST.txt"
for name in \
  bazic-windows-amd64.zip \
  bazic-linux-amd64.tar.gz \
  bazic-darwin-amd64.tar.gz \
  bazic-darwin-arm64.tar.gz \
  SHA256SUMS.txt \
  VERIFY_CHECKSUMS_WINDOWS.txt; do
  grep -q "$name" "$manifest" || {
    echo "release manifest missing artifact entry: $name" >&2
    exit 1
  }
done

if [[ "$REQUIRE_MSI" == "1" ]]; then
  grep -q 'bazic-windows-amd64.msi' "$manifest" || {
    echo "release manifest missing artifact entry: bazic-windows-amd64.msi" >&2
    exit 1
  }
fi

echo "Release artifacts verified."
