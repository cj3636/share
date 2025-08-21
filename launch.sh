#!/usr/bin/env bash
set -euo pipefail

# Environment-driven launcher for Share
PUBLIC_URL="${PUBLIC_URL:-http://localhost:8222}"
DATA_DIR="${DATA_DIR:-./data}"
PORT="${PORT:-8222}"
MAX_FILE="${MAX_FILE:-100000000}"
MAX_TOTAL="${MAX_TOTAL:-10000000000}"
MIN_PER_GIG="${MIN_PER_GIG:-30}"
DEBUG_FLAG="${DEBUG:-true}"
UPLOAD_SECRET="${UPLOAD_SECRET:-password}"

exec ./share \
  -debug="${DEBUG_FLAG}" \
  -port "${PORT}" \
  -public "${PUBLIC_URL}" \
  -data "${DATA_DIR}" \
  -max-file "${MAX_FILE}" \
  -max-total "${MAX_TOTAL}" \
  -min-per-gig "${MIN_PER_GIG}" \
  -upload-secret "${UPLOAD_SECRET}"
