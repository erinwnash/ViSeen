#!/usr/bin/env bash
set -euo pipefail

REPO="${EYESAFE_REPO:-erinwnash/ViSeen}"
INSTALL_DIR="${EYESAFE_INSTALL_DIR:-$HOME/.local/bin}"
VERSION="${EYESAFE_VERSION:-latest}"

os="$(uname -s | tr '[:upper:]' '[:lower:]')"
arch="$(uname -m)"

case "$os" in
  linux|darwin) ;;
  *) echo "Unsupported OS: $os" >&2; exit 1 ;;
esac

case "$arch" in
  x86_64|amd64) arch="amd64" ;;
  arm64|aarch64) arch="arm64" ;;
  *) echo "Unsupported architecture: $arch" >&2; exit 1 ;;
esac

asset="eyesafe-${os}-${arch}"
tmpdir="$(mktemp -d)"
trap 'rm -rf "$tmpdir"' EXIT

mkdir -p "$INSTALL_DIR"

if [ "$VERSION" = "latest" ]; then
  base_url="https://github.com/${REPO}/releases/latest/download"
else
  base_url="https://github.com/${REPO}/releases/download/${VERSION}"
fi

echo "Downloading ${asset} from ${REPO} (${VERSION})..."
if curl -fsSL "${base_url}/${asset}" -o "${tmpdir}/${asset}" && \
   curl -fsSL "${base_url}/checksums.txt" -o "${tmpdir}/checksums.txt"; then
  expected="$(awk -v f="$asset" '$2 == f { print $1 }' "${tmpdir}/checksums.txt")"
  if [ -z "$expected" ]; then
    echo "Checksum entry not found for ${asset}" >&2
    exit 1
  fi
  if command -v sha256sum >/dev/null 2>&1; then
    actual="$(sha256sum "${tmpdir}/${asset}" | awk '{ print $1 }')"
  else
    actual="$(shasum -a 256 "${tmpdir}/${asset}" | awk '{ print $1 }')"
  fi
  if [ "$actual" != "$expected" ]; then
    echo "SHA256 checksum mismatch! Expected ${expected}, got ${actual}" >&2
    exit 1
  fi
  install -m 0755 "${tmpdir}/${asset}" "${INSTALL_DIR}/eyesafe"
  echo "Installed eyesafe to ${INSTALL_DIR}/eyesafe (SHA256 verified)"
elif command -v go >/dev/null 2>&1; then
  echo "Release binary unavailable; building via go install..."
  GOBIN="$INSTALL_DIR" CGO_ENABLED=0 go install -trimpath -ldflags="-s -w" "github.com/${REPO}/cmd/eyesafe@latest"
  echo "Installed eyesafe to ${INSTALL_DIR}/eyesafe"
else
  echo "Failed to download release binary and 'go' is not installed." >&2
  exit 1
fi

case ":$PATH:" in
  *":${INSTALL_DIR}:"*) ;;
  *) echo "Note: Add ${INSTALL_DIR} to your PATH, then run: eyesafe install-hook" ;;
esac
