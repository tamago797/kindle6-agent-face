#!/bin/sh
# Stop Agent Face and bring the normal Kindle UI back.
set -u
EXT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
LOG="$EXT_DIR/agentface.log"
PIDFILE="/tmp/agentface.pid"
PORT=8765
TOKEN=""
[ -f "$EXT_DIR/agentface.conf" ] && . "$EXT_DIR/agentface.conf"
[ -z "$TOKEN" ] && [ -f "$EXT_DIR/token.txt" ] && TOKEN="$(cat "$EXT_DIR/token.txt")"

# Ask the daemon to exit cleanly (it runs the restore command itself).
if command -v curl >/dev/null 2>&1; then
    curl -s -m 3 -X POST -H "Authorization: Bearer $TOKEN" \
        "http://127.0.0.1:$PORT/exit" >> "$LOG" 2>&1
    sleep 1
fi

# Fallback: kill by pidfile, then restore the UI ourselves.
if [ -f "$PIDFILE" ]; then
    PID="$(cat "$PIDFILE")"
    if kill -0 "$PID" 2>/dev/null; then
        kill "$PID" 2>/dev/null
        sleep 1
        kill -9 "$PID" 2>/dev/null
    fi
    rm -f "$PIDFILE"
fi
# Close the firewall port start.sh opened.
if command -v iptables >/dev/null 2>&1; then
    iptables -D INPUT -p tcp --dport "$PORT" -j ACCEPT 2>/dev/null
fi
lipc-set-prop com.lab126.powerd preventScreenSaver 0 2>/dev/null
if [ -x /etc/init.d/framework ]; then
    /etc/init.d/framework start >> "$LOG" 2>&1
fi
echo "$(date '+%Y-%m-%d %H:%M:%S') stopped" >> "$LOG"
exit 0
