#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BIN="$ROOT/bin/marketing-cli"

cd "$ROOT"

if [[ ! -x "$BIN" ]]; then
  echo "missing $BIN, run 'make' first" >&2
  exit 1
fi

exec "$BIN" "$@"
