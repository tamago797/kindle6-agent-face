#!/bin/sh
# Copy the extension onto a USB-mounted Kindle.
# Usage: scripts/install-to-kindle.sh /Volumes/Kindle   (macOS)
#        scripts/install-to-kindle.sh /media/$USER/Kindle (Linux)
#        scripts/install-to-kindle.sh /e                    (Windows Git Bash)
set -eu
cd "$(dirname "$0")/.."
KINDLE="${1:-}"
[ -n "$KINDLE" ] && [ -d "$KINDLE/documents" ] || {
    echo "Usage: $0 <path-to-mounted-kindle>  (the folder containing documents/)"
    exit 1
}
[ -f kindle/extensions/agentface/bin/agentface-armv7 ] || ./scripts/build.sh
mkdir -p "$KINDLE/extensions" "$KINDLE/documents"
cp -R kindle/extensions/agentface "$KINDLE/extensions/"
cp kindle/documents/AgentFace.sh kindle/documents/AgentFace-Stop.sh "$KINDLE/documents/"
if [ ! -f "$KINDLE/extensions/agentface/agentface.conf" ]; then
    cp kindle/extensions/agentface/agentface.conf.example \
       "$KINDLE/extensions/agentface/agentface.conf"
fi
sync 2>/dev/null || true
echo "Installed. Eject the Kindle, then start it from KUAL > Agent Face"
echo "or tap the AgentFace book (scriptlet). The screen will show its IP and token."
