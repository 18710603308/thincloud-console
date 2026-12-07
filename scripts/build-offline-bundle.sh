#!/usr/bin/env bash
# Build the Windows x64 zero-install offline bundle.
#
# Outputs:
#   dist/thincloud-console-windows-x64/thincloud-console/   (unzipped bundle)
#   dist/thincloud-console-windows-x64.zip                  (portable archive)
#
# The bundle embeds: application code, vendored PyMySQL, single-page frontend,
# and the Windows embeddable Python 3.12. No pip install, no network at runtime.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DIST="$ROOT/dist/thincloud-console-windows-x64"
BUNDLE="$DIST/thincloud-console"
CACHE="$ROOT/dist/.cache"
EMBED="$CACHE/python-3.12.10-embed-amd64.zip"
EMBED_URL="https://www.python.org/ftp/python/3.12.10/python-3.12.10-embed-amd64.zip"

rm -rf "$DIST"
mkdir -p "$BUNDLE/app" "$BUNDLE/runtime" "$CACHE"

# --- application code -------------------------------------------------------
cp -R "$ROOT/console" "$BUNDLE/app/console"
cp -R "$ROOT/web" "$BUNDLE/app/web"
cp "$ROOT/scripts/bundle/launcher.py" "$BUNDLE/app/launcher.py"
find "$BUNDLE" -name __pycache__ -type d -exec rm -rf {} + 2>/dev/null || true

# --- bundled embeddable Python ---------------------------------------------
if [[ ! -f "$EMBED" ]]; then
  echo "[build] downloading embeddable Python 3.12.10 (amd64) ..."
  curl -fL -o "$EMBED" "$EMBED_URL"
fi
unzip -q -o "$EMBED" -d "$BUNDLE/runtime"

# --- bundle assets ----------------------------------------------------------
cp "$ROOT/scripts/bundle/run.bat" "$BUNDLE/run.bat"
cp "$ROOT/scripts/bundle/README-OFFLINE.md" "$BUNDLE/README-OFFLINE.md"

# --- archive ----------------------------------------------------------------
(cd "$DIST" && zip -qr "$ROOT/dist/thincloud-console-windows-x64.zip" "thincloud-console")

echo "[build] bundle: $BUNDLE"
echo "[build] zip:    $ROOT/dist/thincloud-console-windows-x64.zip"
