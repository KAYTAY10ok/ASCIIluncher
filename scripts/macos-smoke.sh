#!/usr/bin/env bash
# Smoke test on a Mac (used by CI): shows the overlay, detects apps, runs the
# launch watcher against a real browser launch and installs/uninstalls the
# background agent. Screenshots and logs go to smoke/.
set -uo pipefail
cd "$(dirname "$0")/.."
mkdir -p smoke
go build -o smoke/asciilauncher ./cmd/asciilauncher || exit 1
AL="$PWD/smoke/asciilauncher"
DATA="$HOME/Library/Application Support/ASCIILauncher"
fail=0

echo "== overlay"
"$AL" preview claude --gui >smoke/preview.log 2>&1 &
p=$!
sleep 1.4
screencapture -x smoke/overlay.png || echo "screencapture unavailable"
wait $p; rc=$?
cat smoke/preview.log
echo "preview exit code: $rc"
[ $rc = 0 ] || fail=1

echo "== list"
"$AL" list | tee smoke/list.txt

echo "== watcher"
"$AL" watch >smoke/watch.log 2>&1 &
w=$!
sleep 2
for app in "Firefox" "Microsoft Edge" "Google Chrome"; do
  if [ -d "/Applications/$app.app" ]; then
    # in the background: `open` can wait forever on a first-run dialog
    open -a "$app" >/dev/null 2>&1 &
    echo "launching $app"
    break
  fi
done
sleep 1.3
screencapture -x smoke/watch.png || true
sleep 3
kill $w 2>/dev/null
pkill -x firefox 2>/dev/null; pkill -x "Microsoft Edge" 2>/dev/null; pkill -x "Google Chrome" 2>/dev/null
cat smoke/watch.log
grep -q "animation" smoke/watch.log && echo "watcher animated the launch" || echo "WARNING: no launch animated"

echo "== install / status / uninstall"
"$AL" install | tee smoke/install.txt
launchctl print "gui/$(id -u)/com.asciilauncher.watch" 2>&1 | head -20 | tee smoke/agent.txt
grep -q "state = running" smoke/agent.txt && echo "agent running" || { echo "agent NOT running"; fail=1; }
"$DATA/asciilauncher" status
"$DATA/asciilauncher" uninstall
[ ! -e "$HOME/Library/LaunchAgents/com.asciilauncher.watch.plist" ] || { echo "plist left behind"; fail=1; }
cp "$DATA"/*.log smoke/ 2>/dev/null
exit $fail
