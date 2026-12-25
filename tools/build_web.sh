#!/bin/sh
# Builds the browser version into the folder $1 (default bin/web): static
# files for any HTTPS host. The only game files in it are the official demo.
set -eu
cd "$(dirname "$0")/.."
out=${1:-bin/web}
# An older build is replaced as a whole, but no other folder.
if [ -e "$out" ] && [ -n "$(ls -A "$out")" ]; then
	[ -f "$out/pinball.wasm" ] || { echo "$out holds something else" >&2; exit 1; }
	rm -rf "$out"
fi
mkdir -p "$out"
GOOS=js GOARCH=wasm go build -buildvcs=false -trimpath -ldflags='-s -w' -o "$out/pinball.wasm" ./cmd/pfweb
cp hosts/web/* "$out/"
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$out/"
# The alphabet of the Android overlay, itself generated from the game's sidebar font.
font=trilogy/hosts/android/java/io/github/voobrazimoe/trilogy/PixelFont.java
printf "const FONT = '%s';\n" "$(grep -o '"[0-9a-f]\{16\}"' "$font" | tr -d '"\n')" > "$out/font.js"
cp art/app-icon/png/256/pinballfantasies.png "$out/icon-256.png"
cp art/app-icon/png/512/pinballfantasies.png "$out/icon-512.png"
cp trilogy/crt/shader.glsl "$out/crt.glsl"
# The offline copy: its version is a digest of every file it holds.
version=$(cd "$out" && find . -type f ! -name sw.js | LC_ALL=C sort | xargs cat | { sha256sum 2>/dev/null || shasum -a 256; } | cut -c1-16)
files=$(cd "$out" && find . -type f ! -name sw.js ! -name '.*' ! -name index.html | LC_ALL=C sort | sed "s|^\./\(.*\)|'\1',|" | tr '\n' ' ')
sed -e "s|@VERSION@|$version|" -e "s|/\*@FILES@\*/|$files|" hosts/web/sw.js > "$out/sw.js"
