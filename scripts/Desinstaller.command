#!/bin/bash
# ASCII Launcher — double-cliquez pour tout désinstaller.
cd "$(dirname "$0")" || exit 1
xattr -dr com.apple.quarantine . 2>/dev/null
if [ -x "$HOME/Library/Application Support/ASCIILauncher/asciilauncher" ]; then
  "$HOME/Library/Application Support/ASCIILauncher/asciilauncher" uninstall --pause
else
  ./asciilauncher uninstall --pause
fi
