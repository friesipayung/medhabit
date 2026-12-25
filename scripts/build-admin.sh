#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ADMIN="$ROOT/apps/admin"
DEST="$ROOT/services/server/internal/httpapi/adminui/dist"

cd "$ADMIN"
if [ ! -d node_modules ]; then
  npm ci
fi
npm run build

rm -rf "$DEST"
mkdir -p "$DEST"
cp -R build/. "$DEST/"
printf 'placeholder: file ini menjaga direktori embed tetap ada sebelum UI admin dibangun.\n' > "$DEST/placeholder.txt"
echo "UI admin disalin ke $DEST"
