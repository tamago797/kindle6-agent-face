#!/bin/sh
# Minimal curl client. Usage:
#   KINDLE_FACE_URL=http://192.168.1.50:8765 KINDLE_FACE_TOKEN=xxxx \
#     ./kindle-face.sh muse working "hello"
set -eu
URL="${KINDLE_FACE_URL:-http://127.0.0.1:8765}"
TOKEN="${KINDLE_FACE_TOKEN:-}"
AGENT="${1:-muse}"; STATE="${2:-idle}"; MSG="${3:-}"
# Escape backslashes/quotes for the tiny JSON body.
MSG="$(printf '%s' "$MSG" | sed 's/\\/\\\\/g; s/"/\\"/g')"
curl -s -m 4 -X POST "$URL/face" \
    -H "Authorization: Bearer $TOKEN" \
    -H "Content-Type: application/json" \
    -d "{\"agent\":\"$AGENT\",\"state\":\"$STATE\",\"message\":\"$MSG\"}"
echo
