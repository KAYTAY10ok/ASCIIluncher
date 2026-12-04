#!/bin/bash
# ASCII Launcher — double-cliquez pour installer (la première fois : clic droit → Ouvrir).
cd "$(dirname "$0")" || exit 1
xattr -dr com.apple.quarantine . 2>/dev/null
./asciilauncher install --pause
