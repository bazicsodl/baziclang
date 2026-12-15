#!/usr/bin/env bash
set -euo pipefail

VERSION="${BAZIC_VERSION:-latest}"
REPO="${BAZIC_REPO:-baziclang/baziclang}"
INSTALL_DIR="${BAZIC_HOME:-$HOME/.baziclang}"
SOURCE_DIR="${1:-}"

OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
ARCH="$(uname -m)"
case "$ARCH" in
  x86_64|amd64) ARCH="amd64" ;;
  arm64|aarch64) ARCH="arm64" ;;
  *) echo "Unsupported architecture: $ARCH" >&2; exit 1 ;;
esac

mkdir -p "$INSTALL_DIR/bin"

if [ -n "$SOURCE_DIR" ]; then
  for bin in bazic bazc bazlsp axiom-pm axiom-registry; do
    if [ -f "$SOURCE_DIR/$bin" ]; then
      cp "$SOURCE_DIR/$bin" "$INSTALL_DIR/bin/$bin"
      chmod +x "$INSTALL_DIR/bin/$bin"
    fi
  done
  rm -rf "$INSTALL_DIR/std" "$INSTALL_DIR/runtime"
  [ -d "$SOURCE_DIR/std" ] && cp -R "$SOURCE_DIR/std" "$INSTALL_DIR/std"
  [ -d "$SOURCE_DIR/runtime" ] && cp -R "$SOURCE_DIR/runtime" "$INSTALL_DIR/runtime"
else
  if [ "$VERSION" = "latest" ]; then
    VERSION="$(curl -fsSL "https://api.github.com/repos/$REPO/releases/latest" | grep '"tag_name"' | sed -E 's/.*"([^"]+)".*/\1/')"
  fi
  ARCHIVE="bazic-${VERSION}-${OS}-${ARCH}.tar.gz"
  URL="https://github.com/$REPO/releases/download/$VERSION/$ARCHIVE"
  TMP_DIR="$(mktemp -d)"
  trap 'rm -rf "$TMP_DIR"' EXIT
  echo "Downloading $URL..."
  curl -fsSL "$URL" -o "$TMP_DIR/$ARCHIVE"
  tar -xzf "$TMP_DIR/$ARCHIVE" -C "$TMP_DIR"
  for bin in bazic bazc bazlsp axiom-pm axiom-registry; do
    if [ -f "$TMP_DIR/$bin" ]; then
      cp "$TMP_DIR/$bin" "$INSTALL_DIR/bin/$bin"
      chmod +x "$INSTALL_DIR/bin/$bin"
    fi
  done
  rm -rf "$INSTALL_DIR/std" "$INSTALL_DIR/runtime"
  [ -d "$TMP_DIR/std" ] && cp -R "$TMP_DIR/std" "$INSTALL_DIR/std"
  [ -d "$TMP_DIR/runtime" ] && cp -R "$TMP_DIR/runtime" "$INSTALL_DIR/runtime"
fi

echo ""
echo "Bazic-Lang installed to $INSTALL_DIR"
echo "Add to your shell profile:"
echo "  export BAZIC_HOME=\"$INSTALL_DIR\""
echo "  export PATH=\"\$BAZIC_HOME/bin:\$PATH\""
