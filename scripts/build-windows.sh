#!/bin/sh
# Cross-compile a self-contained Windows 10 x64 GUI executable.
set -eu
cd "$(dirname "$0")/.."
mkdir -p artifacts/release
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 \
  go build -trimpath -ldflags "-s -w -H windowsgui" \
  -o "artifacts/release/九宫格拼图.exe" .
echo "wrote artifacts/release/九宫格拼图.exe"
