#!/usr/bin/env bash
# Launch thincloud-console from source (development / build machine).
# Usage: ./scripts/run-console.sh [port]
set -euo pipefail

PORT="${1:-8765}"
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

# Compile frontend once (skip if static/main.js already present and up to date).
if [[ ! -f web/static/main.js ]]; then
  ( cd web && tsc -p tsconfig.json )
fi

exec go run . --host 127.0.0.1 --port "$PORT"
