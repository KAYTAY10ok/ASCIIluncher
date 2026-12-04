#!/usr/bin/env bash
# Builds the macOS archives into dist/. Must run on a Mac: the overlay window
# uses Cocoa through cgo.  Usage: scripts/build-macos.sh v0.1.0
set -euo pipefail
VERSION="${1:-dev}"
cd "$(dirname "$0")/.."
mkdir -p dist
LD="-s -w -X main.version=$VERSION"

for arch in arm64 amd64; do
  d="$(mktemp -d)"
  GOOS=darwin GOARCH=$arch CGO_ENABLED=1 go build -trimpath -ldflags "$LD" -o "$d/asciilauncher" ./cmd/asciilauncher
  codesign --force --sign - "$d/asciilauncher" # ad-hoc signature (required on Apple Silicon)
  cp README.md scripts/Installer.command scripts/Desinstaller.command "$d/"
  chmod +x "$d/Installer.command" "$d/Desinstaller.command"
  tar -czf "dist/asciilauncher-darwin-$arch.tar.gz" -C "$d" asciilauncher Installer.command Desinstaller.command README.md
  rm -rf "$d"
done
ls -la dist
