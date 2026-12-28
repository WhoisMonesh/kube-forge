#!/usr/bin/env bash
set -euo pipefail

REPO_URL="https://github.com/WhoisMonesh/kube-forge.git"
INSTALL_DIR="${KUBE_FORGE_HOME:-$HOME/.kube-forge}"
BIN_DIR="${KUBE_FORGE_BIN:-$HOME/.local/bin}"
REF="${KUBE_FORGE_REF:-v0.3.0}"

echo "Installing kube-forge (${REF})..."

if ! command -v git >/dev/null 2>&1; then
  echo "Error: git is required to install kube-forge." >&2
  exit 1
fi

if [ -d "$INSTALL_DIR/.git" ]; then
  echo "Updating existing installation at ${INSTALL_DIR}..."
  git -C "$INSTALL_DIR" fetch --tags origin
  git -C "$INSTALL_DIR" checkout "$REF"
else
  echo "Cloning ${REPO_URL} into ${INSTALL_DIR}..."
  git clone --depth 1 --branch "$REF" "$REPO_URL" "$INSTALL_DIR"
fi

chmod +x "$INSTALL_DIR/kf"
mkdir -p "$BIN_DIR"
ln -sf "$INSTALL_DIR/kf" "$BIN_DIR/kube-forge"

echo ""
echo "Installed kube-forge -> ${BIN_DIR}/kube-forge"
case ":$PATH:" in
  *":$BIN_DIR:"*) ;;
  *)
    echo "Add ${BIN_DIR} to your PATH:"
    echo "  export PATH=\"${BIN_DIR}:\$PATH\""
    ;;
esac

if ! command -v docker >/dev/null 2>&1; then
  echo ""
  echo "Note: Docker / OrbStack was not found on PATH."
  echo "  macOS:   brew install --cask orbstack   (or Docker Desktop)"
  echo "  Linux:   https://docs.docker.com/engine/install/"
fi

echo ""
echo "Next steps:"
echo "  kube-forge doctor"
echo "  kube-forge up"
echo "  open http://localhost:8090"
