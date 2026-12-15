#!/bin/sh
# Show Agent Face status on the e-ink screen (KUAL menu action).
set -u
EXT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
PORT=8765
TOKEN=""
[ -f "$EXT_DIR/agentface.conf" ] && . "$EXT_DIR/agentface.conf"
[ -z "$TOKEN" ] && [ -f "$EXT_DIR/token.txt" ] && TOKEN="$(cat "$EXT_DIR/token.txt")"
IP="$(ip addr show wlan0 2>/dev/null | sed -n 's/.*inet \([0-9.]*\).*/\1/p' | head -1)"
[ -z "$IP" ] && IP="$(ifconfig wlan0 2>/dev/null | sed -n 's/.*inet addr:\([0-9.]*\).*/\1/p' | head -1)"

MSG="AGENT FACE ${IP:-NO-WIFI}:$PORT TOKEN $TOKEN"
# Prefer the daemon's own text screen; fall back to fbink/eips text.
if command -v curl >/dev/null 2>&1 && curl -s -m 3 -X POST \
    -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
    -d "{\"title\":\"AGENT FACE\",\"body\":\"$MSG\"}" \
    "http://127.0.0.1:$PORT/text" >/dev/null 2>&1; then
    exit 0
fi
for FB in /mnt/us/libkh/bin/fbink /mnt/us/usbnet/bin/fbink /usr/bin/fbink; do
    if [ -x "$FB" ]; then "$FB" -q -c -m -M "$MSG" 2>/dev/null; exit 0; fi
done
[ -x /usr/sbin/eips ] && /usr/sbin/eips -c 2>/dev/null && /usr/sbin/eips 2 2 "$MSG" 2>/dev/null
exit 0
