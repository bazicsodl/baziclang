#!/usr/bin/env bash
set -euo pipefail

OUT_DIR="${1:-dist/release}"
PACKAGE_DIR="${2:-dist/packages}"
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT_DIR"

if [[ ! -d "$OUT_DIR" ]]; then
  ./tools/release/build.sh "$OUT_DIR"
fi

mkdir -p "$PACKAGE_DIR"

echo "Generating SBOM..."
go run ./cmd/bazic pkg sbom -o "$OUT_DIR/bazic.sbom.json"

declare -a targets=(
  "windows-amd64:zip"
  "linux-amd64:tar"
  "darwin-amd64:tar"
  "darwin-arm64:tar"
)

for t in "${targets[@]}"; do
  IFS=":" read -r name kind <<< "$t"
  dir="$OUT_DIR/$name"
  [[ -d "$dir" ]] || continue
  base="$PACKAGE_DIR/bazic-$name"
  if [[ "$kind" == "zip" ]]; then
    zipfile="$base.zip"
    rm -f "$zipfile"
    (cd "$dir" && zip -r -q "$zipfile" .)
    echo "Wrote $zipfile"
  else
    tarfile="$base.tar.gz"
    rm -f "$tarfile"
    tar -czf "$tarfile" -C "$OUT_DIR" "$name"
    echo "Wrote $tarfile"
  fi
done

checksum="$PACKAGE_DIR/SHA256SUMS.txt"
rm -f "$checksum"
for f in "$PACKAGE_DIR"/*.zip "$PACKAGE_DIR"/*.tar.gz "$PACKAGE_DIR"/*.msi "$OUT_DIR/bazic.sbom.json"; do
  [[ -f "$f" ]] || continue
  hash="$(sha256sum "$f" | awk '{print $1}')"
  rel="${f#$ROOT_DIR/}"
  echo "$hash  $rel" >> "$checksum"
done

echo "Checksums written to $checksum"

verify="$PACKAGE_DIR/VERIFY_CHECKSUMS_WINDOWS.txt"
cat > "$verify" <<'EOF'
Windows verification:
1) Get-FileHash -Algorithm SHA256 .\dist\packages\bazic-windows-amd64.msi
2) Compare with the matching line in dist\packages\SHA256SUMS.txt
EOF
echo "Wrote $verify"

manifest="$PACKAGE_DIR/RELEASE_MANIFEST.txt"
{
  echo "Bazic Release Manifest"
  echo "Generated: $(date +%Y-%m-%dT%H:%M:%S)"
  echo
  shopt -s nullglob
  for f in "$PACKAGE_DIR"/*; do
    [[ -f "$f" ]] || continue
    [[ "$(basename "$f")" == "RELEASE_MANIFEST.txt" ]] && continue
    hash="$(sha256sum "$f" | awk '{print $1}')"
    size="$(wc -c < "$f" | tr -d ' ')"
    echo "$hash  $(basename "$f")  $size bytes"
  done | sort
} > "$manifest"
echo "Wrote $manifest"
