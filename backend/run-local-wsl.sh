#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ENV_FILE="${1:-.env.local}"
ENV_PATH="$SCRIPT_DIR/$ENV_FILE"
RUN_DIR="$SCRIPT_DIR/.local-run-wsl"
PRESET_SERVER_PORT="${SERVER_PORT:-}"
PRESET_SERVER_HOST="${SERVER_HOST:-}"
PRESET_DATA_DIR="${DATA_DIR:-}"

if [[ ! -f "$ENV_PATH" ]]; then
  echo "Env file not found: $ENV_PATH" >&2
  exit 1
fi

cd "$SCRIPT_DIR"

mkdir -p "$RUN_DIR/.gocache" "$RUN_DIR/.gomodcache" "$SCRIPT_DIR/.local-data"

if [[ ! -f "$SCRIPT_DIR/internal/web/dist/index.html" ]]; then
  echo "Frontend assets not found: $SCRIPT_DIR/internal/web/dist/index.html" >&2
  exit 1
fi

set -a
source <(tr -d '\r' < "$ENV_PATH")
set +a

if [[ -n "$PRESET_SERVER_PORT" ]]; then
  export SERVER_PORT="$PRESET_SERVER_PORT"
else
  export SERVER_PORT="${SERVER_PORT:-18081}"
fi

if [[ -n "$PRESET_SERVER_HOST" ]]; then
  export SERVER_HOST="$PRESET_SERVER_HOST"
fi

if [[ -n "$PRESET_DATA_DIR" ]]; then
  export DATA_DIR="$PRESET_DATA_DIR"
else
  export DATA_DIR="${DATA_DIR:-./.local-data}"
fi
export GOCACHE="$RUN_DIR/.gocache"
export GOMODCACHE="$RUN_DIR/.gomodcache"
export GOTOOLCHAIN="${GOTOOLCHAIN:-local}"

echo "Using env file: $ENV_PATH"
echo "DATA_DIR: $DATA_DIR"
echo "GOCACHE: $GOCACHE"
echo "GOMODCACHE: $GOMODCACHE"
echo "SERVER_HOST: ${SERVER_HOST:-}"
echo "SERVER_PORT: $SERVER_PORT"
echo "Frontend embed: enabled"

exec "$SCRIPT_DIR/.wsl-go/go/bin/go" run -tags embed ./cmd/server
