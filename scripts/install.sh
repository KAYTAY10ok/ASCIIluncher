#!/usr/bin/env bash
# ASCII Launcher — installation en une ligne (Linux et macOS)
#
#   curl -fsSL https://github.com/KAYTAY10ok/ASCIIluncher/releases/latest/download/install.sh | bash
#
# Désinstaller :
#   curl -fsSL https://github.com/KAYTAY10ok/ASCIIluncher/releases/latest/download/install.sh | bash -s -- uninstall
#
# Variables : ASCIILAUNCHER_VERSION=v0.1.0 pour une version précise.
# Depuis un clone du dépôt (Go requis) : ./scripts/install.sh --from-source
set -euo pipefail

REPO="KAYTAY10ok/ASCIIluncher"
VERSION="${ASCIILAUNCHER_VERSION:-latest}"
case "$(uname -s)" in
  Linux) os=linux; DATA="${XDG_DATA_HOME:-$HOME/.local/share}/asciilauncher" ;;
  Darwin) os=darwin; DATA="$HOME/Library/Application Support/ASCIILauncher" ;;
  *) os=""; DATA="" ;;
esac

say() { printf '\033[38;5;245m::\033[0m %s\n' "$*"; }
die() { printf '\033[31merreur:\033[0m %s\n' "$*" >&2; exit 1; }

action="install"
from_source=0
args=()
for a in "$@"; do
  case "$a" in
    uninstall|repair|list|status) action="$a" ;;
    --from-source) from_source=1 ;;
    *) args+=("$a") ;;
  esac
done

if [ "$action" != "install" ]; then
  [ -x "$DATA/asciilauncher" ] || die "ASCII Launcher n'est pas installé."
  exec "$DATA/asciilauncher" "$action" ${args[@]+"${args[@]}"}
fi

[ -n "$os" ] || die "ce script est pour Linux et macOS (Windows : voir install.ps1)."

case "$(uname -m)" in
  x86_64|amd64) arch=amd64 ;;
  aarch64|arm64) arch=arm64 ;;
  *) die "architecture non prise en charge : $(uname -m)" ;;
esac
# A terminal running under Rosetta reports x86_64 on Apple Silicon.
if [ "$os" = darwin ] && [ "$(sysctl -n hw.optional.arm64 2>/dev/null || echo 0)" = 1 ]; then
  arch=arm64
fi

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

if [ "$from_source" = 1 ]; then
  command -v go >/dev/null || die "Go est requis pour --from-source."
  root="$(cd "$(dirname "$0")/.." && pwd)"
  say "Compilation depuis $root"
  (cd "$root" && go build -trimpath -ldflags "-s -w -X main.version=$(git describe --tags --always 2>/dev/null || echo dev)" -o "$tmp/asciilauncher" ./cmd/asciilauncher)
else
  if [ "$VERSION" = "latest" ]; then
    url="https://github.com/$REPO/releases/latest/download/asciilauncher-$os-$arch.tar.gz"
  else
    url="https://github.com/$REPO/releases/download/$VERSION/asciilauncher-$os-$arch.tar.gz"
  fi
  say "Téléchargement de $url"
  if command -v curl >/dev/null; then
    curl -fsSL "$url" -o "$tmp/a.tar.gz" || die "téléchargement impossible"
  elif command -v wget >/dev/null; then
    wget -qO "$tmp/a.tar.gz" "$url" || die "téléchargement impossible"
  else
    die "curl ou wget est requis."
  fi
  tar -xzf "$tmp/a.tar.gz" -C "$tmp"
fi

chmod +x "$tmp/asciilauncher"
if [ "$os" = darwin ]; then
  xattr -d com.apple.quarantine "$tmp/asciilauncher" 2>/dev/null || true
fi
"$tmp/asciilauncher" install ${args[@]+"${args[@]}"}

if [ "$os" = linux ] && ! command -v kitty >/dev/null && ! command -v alacritty >/dev/null && ! command -v wezterm >/dev/null \
   && ! command -v ghostty >/dev/null && ! command -v foot >/dev/null; then
  echo
  say "Astuce : installez kitty ou alacritty pour une fenêtre sans barre de titre et translucide"
  say "(sinon l'animation s'ouvre dans le terminal par défaut, avec sa barre)."
fi
