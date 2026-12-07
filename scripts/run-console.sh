#!/usr/bin/env bash
# Launch thincloud-console locally.
# Usage: ./scripts/run-console.sh [port]
set -euo pipefail

PORT="${1:-8765}"
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

if ! python3 -c "import pymysql" 2>/dev/null; then
  echo "[thincloud] installing PyMySQL ..."
  pip3 install -r requirements.txt
fi

exec python3 -m console --host 127.0.0.1 --port "$PORT"
