#!/usr/bin/env bash
set -euo pipefail

VERSION="0.52.2"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DEST="$ROOT/cmd/server/static/vendor/monaco"

echo "Fetching monaco-editor@${VERSION} into ${DEST}…"
rm -rf "$DEST"
mkdir -p "$DEST"

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

curl -fsSL "https://registry.npmjs.org/monaco-editor/-/monaco-editor-${VERSION}.tgz" \
  | tar -xz -C "$TMP"

cp -R "$TMP/package/min" "$DEST/"
echo "Done. Monaco is at cmd/server/static/vendor/monaco/min/vs/"
