#!/usr/bin/env bash
# Bazic-Lang v1.0.0 Installer for Linux & macOS
set -euo pipefail

INSTALL_DIR="${BAZIC_INSTALL_DIR:-$HOME/.bazic}"
BIN_DIR="$INSTALL_DIR/bin"
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

echo "=============================================="
echo "  Bazic-Lang v1.0.0 Installer (Linux / macOS) "
echo "=============================================="

mkdir -p "$BIN_DIR" "$INSTALL_DIR/std" "$INSTALL_DIR/runtime"

if [ -n "${BAZIC_RELEASE_URL:-}" ]; then
  echo "[1/3] Downloading prebuilt release from $BAZIC_RELEASE_URL ..."
  curl -fsSL "$BAZIC_RELEASE_URL" -o /tmp/bazic-release.tar.gz
  tar -xzf /tmp/bazic-release.tar.gz -C "$INSTALL_DIR"
  rm -f /tmp/bazic-release.tar.gz
else
  if ! command -v go >/dev/null 2>&1; then
    echo "Error: Go 1.22+ is required to build from source (or set BAZIC_RELEASE_URL)." >&2
    exit 1
  fi
  echo "[1/3] Building bazic, bazlsp, axiom-pm, and axiom-registry..."
  (cd "$REPO_ROOT" && go build -o "$BIN_DIR/bazic" ./cmd/bazic && go build -o "$BIN_DIR/bazlsp" ./cmd/bazlsp && go build -o "$BIN_DIR/axiom-pm" ./cmd/axiom-pm && go build -o "$BIN_DIR/axiom-registry" ./cmd/axiom-registry)
  echo "[2/3] Installing std/ and runtime/..."
  cp -R "$REPO_ROOT/std/"* "$INSTALL_DIR/std/"
  cp -R "$REPO_ROOT/runtime/"* "$INSTALL_DIR/runtime/"
fi

echo "[3/3] Verifying installation..."
"$BIN_DIR/bazic" version

echo ""
echo "Bazic-Lang v1.1.0 installed into $INSTALL_DIR!"
echo "Add to your shell profile (~/.bashrc or ~/.zshrc):"
echo "  export BAZIC_HOME=\"$INSTALL_DIR\""
echo "  export PATH=\"$BIN_DIR:\$PATH\""
