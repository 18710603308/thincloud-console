#!/usr/bin/env bash
# Build zero-install offline bundles across platforms.
#
# Usage:
#   scripts/build-offline-bundle.sh                 # build all targets
#   scripts/build-offline-bundle.sh linux-x86_64   # build one target
#
# Targets:
#   windows-x86_64   linux-x86_64   linux-aarch64
#   macos-x86_64    macos-aarch64
#
# Each bundle embeds: application code, vendored PyMySQL, single-page frontend,
# and a relocatable CPython 3.12 (python-build-standalone install_only tarball).
# No pip install, no network access at runtime.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DIST="$ROOT/dist"
CACHE="$DIST/.cache"
REL="20261201"
PY="3.12.16"
BASE="https://github.com/astral-sh/python-build-standalone/releases/download/$REL"

ALL_TARGETS="windows-x86_64 linux-x86_64 linux-aarch64 macos-x86_64 macos-aarch64"
TARGETS="${*:-$ALL_TARGETS}"

triple_for() {
  case "$1" in
    windows-x86_64)  echo "x86_64-pc-windows-msvc" ;;
    linux-x86_64)    echo "x86_64-unknown-linux-gnu" ;;
    linux-aarch64)   echo "aarch64-unknown-linux-gnu" ;;
    macos-x86_64)    echo "x86_64-apple-darwin" ;;
    macos-aarch64)   echo "aarch64-apple-darwin" ;;
    *) echo "unknown target: $1" >&2; exit 1 ;;
  esac
}

build_target() {
  local target="$1"
  local triple asset rt bundle out_archive
  triple="$(triple_for "$target")"
  asset="cpython-${PY}+${REL}-${triple}-install_only.tar.gz"
  rt="$CACHE/$target.tar.gz"
  bundle="$DIST/$target/thincloud-console"

  echo "[build] $target ($triple)"
  rm -rf "$DIST/$target"
  mkdir -p "$bundle/app" "$bundle/runtime" "$CACHE"

  # --- application code -----------------------------------------------------
  cp -R "$ROOT/console" "$bundle/app/console"
  cp -R "$ROOT/web" "$bundle/app/web"
  cp "$ROOT/scripts/bundle/launcher.py" "$bundle/app/launcher.py"
  find "$bundle" -name __pycache__ -type d -exec rm -rf {} + 2>/dev/null || true

  # --- relocatable Python runtime ------------------------------------------
  if [[ ! -f "$rt" ]]; then
    echo "  downloading $asset"
    curl -fL --retry 3 -o "$rt" "$BASE/$asset"
  fi
  tar -xzf "$rt" -C "$bundle/runtime" --strip-components=1

  # --- launcher + docs -------------------------------------------------------
  if [[ "$target" == windows-* ]]; then
    cp "$ROOT/scripts/bundle/run.bat" "$bundle/run.bat"
    out_archive="$DIST/thincloud-console-$target.zip"
    (cd "$DIST/$target" && zip -qr "$out_archive" "thincloud-console")
  else
    cp "$ROOT/scripts/bundle/run.sh" "$bundle/run.sh"
    chmod +x "$bundle/run.sh"
    out_archive="$DIST/thincloud-console-$target.tar.gz"
    (cd "$DIST/$target" && tar -czf "$out_archive" "thincloud-console")
  fi
  cp "$ROOT/scripts/bundle/README-OFFLINE.md" "$bundle/README-OFFLINE.md"

  echo "  -> $out_archive"
}

for t in $TARGETS; do
  build_target "$t"
done

echo "[build] done. artifacts in $DIST"
