#!/bin/sh
# Stage only the app sources, compiled mo frontend, licenses and Go dependencies.
set -eu
unset MYGO_UPDATER_PRIVATE_KEY GOWORK
root=$(pwd)
version=${1:?expected a release version}
printf '%s\n' "$version" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$' || exit 1
out="$root/dist/build-kit"
mkdir -p "$out"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
name=mymo-$version-go
dir="$tmp/$name"
mkdir -p "$dir/.build" "$dir/upstream"
cp ./*.go go.mod go.sum go.work LICENSE LICENSE-mo "$dir/"
cp -R locales resources "$dir/"
cp -R .build/notices "$dir/.build/"
cp upstream/bridge.go upstream/go.mod "$dir/upstream/"
ln -s "$root/.build/mo" "$dir/.build/mo"
# Package managers own upgrades. Never let the in-app updater replace their files.
node -e '
  const config = require("./mygo.json");
  config.version = process.argv[1];
  delete config.updates;
  console.log(JSON.stringify(config, null, 2));
' "$version" > "$dir/mygo.json"
(
  cd "$dir"
  # Include the CLI without changing the development module.
  go mod edit -tool=github.com/egoist/mygo/cmd/mygo
  go work vendor
  unlink .build/mo
)
cat > "$dir/README.md" <<'DOC'
# Build mymo locally

An unofficial desktop app powered by [k1LoW/mo](https://github.com/k1LoW/mo).
Thank you to k1LoW and the mo contributors for the Markdown viewer, live preview, search and original logo.

Extract the whole archive, including the hidden .build directory. In this directory run the following command with the Go version specified in go.mod or later and the standard platform tools.

    go tool mygo build -skip-dmg -skip-installer

Look in dist/<platform>-<architecture> for the app. On macOS copy the entire mymo.app bundle. On Linux or Windows keep the application and its resources together. Linux needs GTK 3 and WebKitGTK 4.1 at runtime. Windows needs WebView2.

This kit includes the compiled desktop web UI and vendored Go sources. You can run go test ./... without downloading dependencies. Leave workspace and vendor mode enabled. Install updates through your package manager. In-app updates are disabled for this build.

[Full source and frontend build instructions](https://github.com/syumai/mymo)
DOC
COPYFILE_DISABLE=1 tar -czf "$tmp/$name.tar.gz" -C "$tmp" "$name"
mv "$tmp/$name.tar.gz" "$out/"
ls -lh "$out/$name.tar.gz"
