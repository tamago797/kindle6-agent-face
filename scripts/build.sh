#!/bin/sh
# Build the on-Kindle binaries (static, no libc dependency).
# Requires Go 1.23+ on the build computer: https://go.dev/dl/
set -eu
cd "$(dirname "$0")/.."
command -v go >/dev/null 2>&1 || { echo "Go not found. Install it from https://go.dev/dl/ then re-run."; exit 1; }

mkdir -p kindle/extensions/agentface/bin dist
echo "Building linux/arm (GOARM=6, Paperwhite 2 .. Paperwhite 6)..."
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=6 \
    go build -trimpath -ldflags="-s -w" \
    -o kindle/extensions/agentface/bin/agentface-armv7 ./cmd/agentface
echo "Building linux/arm64 (newer 64-bit firmware)..."
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 \
    go build -trimpath -ldflags="-s -w" \
    -o kindle/extensions/agentface/bin/agentface-arm64 ./cmd/agentface
echo "Building host binary for local preview/testing..."
go build -trimpath -o dist/agentface-host ./cmd/agentface
ls -lh kindle/extensions/agentface/bin/agentface-* dist/agentface-host
