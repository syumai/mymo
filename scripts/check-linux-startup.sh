#!/usr/bin/env bash
# Run inside Xvfb. Exercise the archive's normal entry point, without smoke tags.
set -euo pipefail
archive=$(realpath "${1:?expected a Linux tar.gz archive}")
work=$(mktemp -d)
pid=
stop_viewer() {
  if [[ -n $pid ]]; then
    kill "$pid" 2>/dev/null || true
    wait "$pid" 2>/dev/null || true
    pid=
  fi
}
cleanup() {
  stop_viewer
  # WebKit child processes may still flush cache files after the viewer exits.
  cd /
  for delay in 0.1 0.3 1; do
    rm -rf -- "$work" 2>/dev/null && return 0
    sleep "$delay"
  done
  rm -rf -- "$work"
}
trap cleanup EXIT

export XDG_CONFIG_HOME="$work/config" XDG_CACHE_HOME="$work/cache" XDG_DATA_HOME="$work/data"
# Manual checks already chosen, so the native first-run prompt will not
# intercept the automated WebView startup checks.
mkdir -p "$XDG_CONFIG_HOME/mymo"
printf '{"automaticChecks":false}\n' > "$XDG_CONFIG_HOME/mymo/updater.json"
cd "$work"
tar -xzf "$archive"
printf '# Startup check\n\nThe packaged viewer opened a local document.\n' > startup.md

check_window() {
  local expected=$1 id title colors
  shift
  ./mymo "$@" >viewer.log 2>&1 &
  pid=$!
  for ((attempt=0; attempt<100; attempt++)); do
    sleep 0.25
    kill -0 "$pid" 2>/dev/null || break
    id=$(xdotool search --onlyvisible --pid "$pid" 2>/dev/null | head -n 1 || true)
    [[ -n $id ]] || continue
    title=$(xdotool getwindowname "$id" 2>/dev/null || true)
    [[ $title == "$expected"* ]] || continue
    # A GTK window with only its menus visible can still have the right
    # title. Check that the WebView has painted below the toolbars.
    colors=$(import -silent -window "$id" -crop 860x560+30+110 -format '%k' info: 2>/dev/null || true)
    if [[ $colors =~ ^[0-9]+$ ]] && ((colors > 16)); then
      echo "Rendered $title ($colors colors in the document area)"
      stop_viewer
      return
    fi
  done
  echo "Could not display $expected" >&2
  cat viewer.log >&2
  return 1
}
check_window mymo
check_window 'Startup check - startup.md' "$work/startup.md"
