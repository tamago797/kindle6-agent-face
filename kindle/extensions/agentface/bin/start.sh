#!/bin/sh
# Start Agent Face on a jailbroken Kindle (KUAL extension or scriptlet).
# POSIX sh only: Kindle firmware has BusyBox, not bash.
set -u

EXT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
CONF="$EXT_DIR/agentface.conf"
LOG="$EXT_DIR/agentface.log"
PIDFILE="/tmp/agentface.pid"

# Defaults, overridden by agentface.conf
PORT=8765
TOKEN=""
SHOW_TOKEN=1
WIDTH=0
HEIGHT=0
DISPLAY=auto
ANIMATE_SECONDS=6
STOP_FRAMEWORK=1
TAP_EXIT=5
WEATHER=1
WEATHER_LAT=22.62
WEATHER_LON=120.31
FULL_REFRESH_EVERY=5
PREVENT_SCREENSAVER=1
if [ -f "$CONF" ]; then
    # shellcheck disable=SC1090
    . "$CONF"
fi

log() { echo "$(date '+%Y-%m-%d %H:%M:%S') $*" >> "$LOG"; }

# Already running?
if [ -f "$PIDFILE" ] && kill -0 "$(cat "$PIDFILE")" 2>/dev/null; then
    log "already running pid=$(cat "$PIDFILE")"
    exit 0
fi

# Pick the binary for this CPU. PW2..PW6 are 32-bit ARM; some newer
# firmware is aarch64, and a 32-bit static binary usually still runs.
ARCH="$(uname -m)"
BIN=""
case "$ARCH" in
    aarch64|arm64)
        [ -f "$EXT_DIR/bin/agentface-arm64" ] && BIN="$EXT_DIR/bin/agentface-arm64"
        [ -z "$BIN" ] && [ -f "$EXT_DIR/bin/agentface-armv7" ] && BIN="$EXT_DIR/bin/agentface-armv7"
        ;;
    *)
        [ -f "$EXT_DIR/bin/agentface-armv7" ] && BIN="$EXT_DIR/bin/agentface-armv7"
        ;;
esac
if [ -z "$BIN" ]; then
    log "ERROR: no agentface binary for arch=$ARCH in $EXT_DIR/bin (build it: scripts/build.sh)"
    exit 1
fi
chmod +x "$BIN" 2>/dev/null

# Token: config value wins, then a previously generated one, else generate.
GENERATED=0
if [ -z "$TOKEN" ] && [ -f "$EXT_DIR/token.txt" ]; then
    TOKEN="$(cat "$EXT_DIR/token.txt")"
fi
if [ -z "$TOKEN" ]; then
    TOKEN="$(tr -dc 'a-zA-Z0-9' < /dev/urandom | head -c 20)"
    echo "$TOKEN" > "$EXT_DIR/token.txt"
    GENERATED=1
    log "generated new token (saved to token.txt)"
fi

# LAN IP for the hello screen (best effort across firmware versions).
IP="$(ip addr show wlan0 2>/dev/null | sed -n 's/.*inet \([0-9.]*\).*/\1/p' | head -1)"
[ -z "$IP" ] && IP="$(ifconfig wlan0 2>/dev/null | sed -n 's/.*inet addr:\([0-9.]*\).*/\1/p' | head -1)"
HELLO="READY ${IP:-NO-WIFI}:$PORT"
# USBNetwork gadget interface (if installed/enabled): same HTTP API
# is reachable over the USB cable at this address.
USBIP="$(ip addr show usb0 2>/dev/null | sed -n 's/.*inet \([0-9.]*\).*/\1/p' | head -1)"
[ -n "$USBIP" ] && HELLO="$HELLO USB $USBIP:$PORT"
if [ "$GENERATED" = "1" ] && [ "$SHOW_TOKEN" = "1" ]; then
    HELLO="$HELLO TOKEN $TOKEN"
fi
log "starting bin=$BIN arch=$ARCH ip=${IP:-unknown} port=$PORT display=$DISPLAY"

if [ "$PREVENT_SCREENSAVER" = "1" ]; then
    lipc-set-prop com.lab126.powerd preventScreenSaver 1 2>/dev/null
fi

# Kindle's iptables drops inbound Wi-Fi connections by default; open our
# port (best effort: needs root, which KUAL/scriptlets have). stop.sh
# removes the rule again.
if command -v iptables >/dev/null 2>&1; then
    if iptables -C INPUT -p tcp --dport "$PORT" -j ACCEPT 2>/dev/null; then
        log "iptables: port $PORT already open"
    elif iptables -I INPUT -p tcp --dport "$PORT" -j ACCEPT 2>/dev/null; then
        log "iptables: opened port $PORT"
    else
        log "WARNING: iptables failed to open port $PORT (Wi-Fi control may not connect)"
    fi
fi

RESTORE_CMD=""
if [ "$STOP_FRAMEWORK" = "1" ] && [ -x /etc/init.d/framework ]; then
    RESTORE_CMD="/etc/init.d/framework start; lipc-set-prop com.lab126.powerd preventScreenSaver 0"
fi

AGENTFACE_ADDR=":$PORT" \
AGENTFACE_TOKEN="$TOKEN" \
AGENTFACE_WIDTH="$WIDTH" \
AGENTFACE_HEIGHT="$HEIGHT" \
AGENTFACE_DISPLAY="$DISPLAY" \
AGENTFACE_ANIMATE_SECONDS="$ANIMATE_SECONDS" \
AGENTFACE_TAP_EXIT="$TAP_EXIT" \
AGENTFACE_WEATHER="$WEATHER" \
AGENTFACE_WEATHER_LAT="$WEATHER_LAT" \
AGENTFACE_WEATHER_LON="$WEATHER_LON" \
AGENTFACE_FULL_REFRESH_EVERY="$FULL_REFRESH_EVERY" \
AGENTFACE_HELLO="$HELLO" \
AGENTFACE_COMMAND_FILE="$EXT_DIR/command.json" \
AGENTFACE_RESTORE_CMD="$RESTORE_CMD" \
    nohup "$BIN" >> "$LOG" 2>&1 &
echo $! > "$PIDFILE"
log "started pid=$!"

# Stop the reader UI after the daemon is up so it cannot paint over the
# face. Wi-Fi (wifid) is a separate service and stays connected.
if [ "$STOP_FRAMEWORK" = "1" ] && [ -x /etc/init.d/framework ]; then
    sleep 2
    /etc/init.d/framework stop >> "$LOG" 2>&1
    log "framework stopped (stop.sh restores it)"
fi
exit 0
