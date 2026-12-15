#!/bin/sh
# Build + zip everything the Kindle needs into dist/kindle-agent-face.zip
set -eu
cd "$(dirname "$0")/.."
./scripts/build.sh
rm -rf dist/pkg dist/kindle-agent-face.zip
mkdir -p dist/pkg
cp -R kindle/extensions dist/pkg/
cp -R kindle/documents dist/pkg/
cp README.md dist/pkg/ 2>/dev/null || true
# Ship the example config as the live config too (token auto-generates).
cp dist/pkg/extensions/agentface/agentface.conf.example \
   dist/pkg/extensions/agentface/agentface.conf
cd dist/pkg && zip -r ../kindle-agent-face.zip extensions documents README.md >/dev/null
cd ../..
ls -lh dist/kindle-agent-face.zip
echo "Unzip onto the Kindle drive root: extensions/ and documents/ merge with the existing folders."
