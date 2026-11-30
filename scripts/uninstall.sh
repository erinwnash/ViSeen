#!/usr/bin/env bash
set -euo pipefail

INSTALL_DIR="${VISEEN_INSTALL_DIR:-$HOME/.local/bin}"

if command -v ViSeen >/dev/null 2>&1; then
  ViSeen uninstall || true
fi

rm -f "${INSTALL_DIR}/ViSeen" "${INSTALL_DIR}/eyesafe"
rm -rf "${XDG_CONFIG_HOME:-$HOME/.config}/viseen" "${XDG_CONFIG_HOME:-$HOME/.config}/eyesafe"
rm -f "$HOME/.config/foot/viseen.ini" "$HOME/.config/foot/eyesafe.ini"

echo "ViSeen has been completely removed."
