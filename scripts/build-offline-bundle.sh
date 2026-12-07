#!/usr/bin/env bash
# Build zero-install, offline, cross-platform bundles.
#
# Usage:
#   scripts/build-offline-bundle.sh                 # build all targets
#   scripts/build-offline-bundle.sh linux-x86_64   # build one target
#
# Targets:
#   windows-x86_64   linux-x86_64   linux-aarch64
#   macos-x86_64    macos-aarch64
#
# Architecture: a single static Go binary embeds the compiled TS/JS frontend
# and talks MySQL through the pure-Go driver. No interpreter runtime, no npm
# install, no network access at runtime. CGO is disabled so the binary
# cross-compiles cleanly for every target.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DIST="$ROOT/dist"
ALL_TARGETS="windows-x86_64 linux-x86_64 linux-aarch64 macos-x86_64 macos-aarch64"
TARGETS="${*:-$ALL_TARGETS}"

echo "[build] compiling frontend (tsc -> web/static)"
( cd "$ROOT/web" && tsc -p tsconfig.json )

echo "[build] vendoring go modules"
( cd "$ROOT" && go mod vendor )

build_target() {
  local target="$1"
  local goos goarch ext
  case "$target" in
    windows-x86_64) goos=windows; goarch=amd64; ext=.exe ;;
    linux-x86_64)   goos=linux;   goarch=amd64; ext= ;;
    linux-aarch64)  goos=linux;   goarch=arm64; ext= ;;
    macos-x86_64)   goos=darwin;  goarch=amd64; ext= ;;
    macos-aarch64)  goos=darwin;  goarch=arm64; ext= ;;
    *) echo "unknown target: $target" >&2; exit 1 ;;
  esac

  local bundle="$DIST/$target/thincloud-console"
  rm -rf "$DIST/$target"
  mkdir -p "$bundle"

  # Windows: a root-level .exe you double-click directly, no launcher script.
  # Unix:    bin/console started by run.sh (no executable double-click idiom).
  local binPath
  if [[ "$target" == windows-* ]]; then
    binPath="thincloud-console.exe"
  else
    mkdir -p "$bundle/bin"
    binPath="bin/console"
  fi

  echo "[build] $target ($goos/$goarch)"
  GOOS="$goos" GOARCH="$goarch" CGO_ENABLED=0 \
    go build -mod=vendor -trimpath -ldflags "-s -w" \
    -o "$bundle/$binPath" .

  local archive
  cp "$ROOT/scripts/bundle/README-OFFLINE.md" "$bundle/README-OFFLINE.md"
  if [[ "$target" == windows-* ]]; then
    archive="$DIST/thincloud-console-$target.zip"
    ( cd "$DIST/$target" && zip -qr "$archive" "thincloud-console" )
  else
    cp "$ROOT/scripts/bundle/run.sh" "$bundle/run.sh"
    chmod +x "$bundle/run.sh" "$bundle/bin/console"
    archive="$DIST/thincloud-console-$target.tar.gz"
    ( cd "$DIST/$target" && tar -czf "$archive" "thincloud-console" )
  fi
  echo "  -> $archive"
}

for t in $TARGETS; do
  build_target "$t"
done

echo "[build] done. artifacts in $DIST"
