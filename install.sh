#!/usr/bin/env sh
# One-line Linux/macOS installer for Bazic-Lang v1.1.0
# Usage (Zero Go required):
#   curl -fsSL https://bazicsodl.github.io/baziclang-/install.sh | sh
set -eu

INSTALL_DIR="${BAZIC_INSTALL_DIR:-$HOME/.bazic}"
BIN_DIR="$INSTALL_DIR/bin"
REPO_ROOT=""
if [ -n "${0:-}" ] && [ -f "$0" ]; then
  REPO_ROOT="$(CDPATH= cd -- "$(dirname -- "$0")" 2>/dev/null && pwd || true)"
fi

echo "=============================================="
echo "  Bazic-Lang v1.1.0 Installer (Linux/macOS)   "
echo "=============================================="

mkdir -p "$BIN_DIR" "$INSTALL_DIR/std" "$INSTALL_DIR/runtime"

OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
ARCH="$(uname -m)"
case "$ARCH" in
  x86_64|amd64) ARCH="amd64" ;;
  arm64|aarch64) ARCH="arm64" ;;
esac

if [ -z "${BAZIC_RELEASE_URL:-}" ] && { [ -z "$REPO_ROOT" ] || [ ! -f "$REPO_ROOT/cmd/bazic/main.go" ]; }; then
  BAZIC_RELEASE_URL="https://github.com/bazicsodl/baziclang-/releases/latest/download/bazic-${OS}-${ARCH}.tar.gz"
fi

if [ -n "${BAZIC_RELEASE_URL:-}" ]; then
  echo "[1/3] Downloading prebuilt bundle (${OS}-${ARCH}, zero Go required)..."
  TMP_DIR="$(mktemp -d)"
  curl -fsSL "$BAZIC_RELEASE_URL" -o "$TMP_DIR/bazic.tar.gz"
  tar -xzf "$TMP_DIR/bazic.tar.gz" -C "$TMP_DIR"
  SRC_DIR="$TMP_DIR/${OS}-${ARCH}"
  [ -d "$SRC_DIR" ] || SRC_DIR="$TMP_DIR"
  for b in bazic bazc bazlsp axiom-pm axiom-registry; do
    if [ -f "$SRC_DIR/$b" ]; then
      cp "$SRC_DIR/$b" "$BIN_DIR/$b"
      chmod +x "$BIN_DIR/$b"
    fi
  done
  [ -d "$SRC_DIR/std" ] && cp -R "$SRC_DIR/std/"* "$INSTALL_DIR/std/"
  [ -d "$SRC_DIR/runtime" ] && cp -R "$SRC_DIR/runtime/"* "$INSTALL_DIR/runtime/"
  rm -rf "$TMP_DIR"
else
  if ! command -v go >/dev/null 2>&1; then
    echo "Error: Go 1.22+ is required to build from source (or set BAZIC_RELEASE_URL)." >&2
    exit 1
  fi
  echo "[1/3] Building bazic, bazlsp, axiom-pm, and axiom-registry from source..."
  (cd "$REPO_ROOT" && go build -o "$BIN_DIR/bazic" ./cmd/bazic && go build -o "$BIN_DIR/bazlsp" ./cmd/bazlsp && go build -o "$BIN_DIR/axiom-pm" ./cmd/axiom-pm && go build -o "$BIN_DIR/axiom-registry" ./cmd/axiom-registry)
  echo "[2/3] Installing std/ and runtime/..."
  cp -R "$REPO_ROOT/std/"* "$INSTALL_DIR/std/"
  cp -R "$REPO_ROOT/runtime/"* "$INSTALL_DIR/runtime/"
fi

if ! command -v clang >/dev/null 2>&1; then
  echo "No system clang found - installing Bazic's self-contained portable toolchain..."
  BAZIC_HOME="$INSTALL_DIR" "$BIN_DIR/bazic" toolchain install || true
fi

echo "[3/3] Verifying installation..."
"$BIN_DIR/bazic" version

echo ""
echo "Bazic-Lang v1.1.0 installed into $INSTALL_DIR!"
echo "Add to your shell profile (~/.bashrc or ~/.zshrc):"
echo "  export BAZIC_HOME=\"$INSTALL_DIR\""
echo "  export PATH=\"$BIN_DIR:\$PATH\""
