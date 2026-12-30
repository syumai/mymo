#!/usr/bin/env bash
# Exercise MyGo's production updater in a disposable macOS bundle.
set -euo pipefail
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
app="$work/mymo.app"
mkdir -p "$app/Contents/MacOS"
key=$(node -p 'require("./mygo.json").updates.publicKey')
go build -ldflags "-X github.com/egoist/mygo.production=1 -X github.com/egoist/mygo.packageUpdateKey=$key -X github.com/egoist/mygo.packageUpdateFeed=https://example.invalid" \
  -o "$app/Contents/MacOS/check" scripts/check-update.go
"$app/Contents/MacOS/check" "${1:?expected release version}"
# The replacement is staged until the old process exits.
for ((i=0; i<200; i++)); do
  if [[ -f "$app/Contents/Info.plist" ]]; then
    codesign --verify --strict "$app"
    diff -qr dist/darwin-universal/mymo.app "$app"
    echo "Verified the updated Universal app"
    exit 0
  fi
  sleep .1
done
echo "Timed out waiting for the updated app" >&2
exit 1
