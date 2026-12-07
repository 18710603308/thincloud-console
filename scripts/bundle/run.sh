#!/bin/sh
# thincloud-console offline launcher (Linux / macOS, x86_64 / aarch64)
# No install, no runtime dependency, no network: runs the bundled static binary.
set -e
ROOT="$(cd "$(dirname "$0")" && pwd)"
exec "$ROOT/bin/console" "$@"
