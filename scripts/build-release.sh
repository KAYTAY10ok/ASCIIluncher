#!/usr/bin/env bash
# Builds every release archive into dist/.  Usage: scripts/build-release.sh v0.1.0
set -euo pipefail
VERSION="${1:-dev}"
cd "$(dirname "$0")/.."
rm -rf dist && mkdir -p dist
LD="-s -w -X main.version=$VERSION"

for arch in amd64 arm64; do
  d="$(mktemp -d)"
  GOOS=linux GOARCH=$arch CGO_ENABLED=0 go build -trimpath -ldflags "$LD" -o "$d/asciilauncher" ./cmd/asciilauncher
  cp README.md "$d/"
  tar -czf "dist/asciilauncher-linux-$arch.tar.gz" -C "$d" asciilauncher README.md
  rm -rf "$d"
done

for arch in amd64 arm64; do
  d="$(mktemp -d)"
  GOOS=windows GOARCH=$arch CGO_ENABLED=0 go build -trimpath -ldflags "$LD" -o "$d/asciilauncher.exe" ./cmd/asciilauncher
  GOOS=windows GOARCH=$arch CGO_ENABLED=0 go build -trimpath -ldflags "$LD -H=windowsgui" -o "$d/asciilauncherw.exe" ./cmd/asciilauncher
  printf '@echo off\r\n"%%~dp0asciilauncher.exe" install --pause\r\n' > "$d/Installer.cmd"
  printf '@echo off\r\nif exist "%%LOCALAPPDATA%%\\ASCIILauncher\\asciilauncher.exe" (\r\n  "%%LOCALAPPDATA%%\\ASCIILauncher\\asciilauncher.exe" uninstall --pause\r\n) else (\r\n  "%%~dp0asciilauncher.exe" uninstall --pause\r\n)\r\n' > "$d/Desinstaller.cmd"
  cp README.md "$d/"
  (cd "$d" && zip -q -9 "$OLDPWD/dist/asciilauncher-windows-$arch.zip" asciilauncher.exe asciilauncherw.exe Installer.cmd Desinstaller.cmd README.md)
  rm -rf "$d"
done

cp scripts/install.sh scripts/install.ps1 dist/
(cd dist && sha256sum asciilauncher-* install.* > SHA256SUMS)

cat > dist/NOTES.md <<NOTES
## Installation

**Windows** (PowerShell) :
\`\`\`powershell
irm https://github.com/KAYTAY10ok/ASCIIluncher/releases/latest/download/install.ps1 | iex
\`\`\`
ou téléchargez \`asciilauncher-windows-amd64.zip\`, décompressez et double-cliquez \`Installer.cmd\`.

**macOS et Linux** (Terminal) :
\`\`\`bash
curl -fsSL https://github.com/KAYTAY10ok/ASCIIluncher/releases/latest/download/install.sh | bash
\`\`\`

L'installateur détecte Claude, ChatGPT, Visual Studio Code, Visual Studio, Brave, Helium et les principaux navigateurs, puis branche l'animation sur leurs raccourcis, leurs entrées de menu et leurs commandes console (sur macOS, un petit agent d'arrière-plan la joue à chaque ouverture, depuis le Dock, le Launchpad, le Finder ou Spotlight). \`asciilauncher uninstall\` remet tout comme avant.
NOTES
ls -la dist
