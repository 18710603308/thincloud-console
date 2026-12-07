#!/bin/sh
# thincloud-console offline launcher (Linux / macOS, x86_64 / aarch64)
# No install, no pip, no network: uses the bundled relocatable Python.
set -e
ROOT="$(cd "$(dirname "$0")" && pwd)"
exec "$ROOT/runtime/bin/python3" "$ROOT/app/launcher.py" "$@"
