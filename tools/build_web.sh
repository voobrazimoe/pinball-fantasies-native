#!/bin/sh
# Builds the browser version into the folder $1 (default bin/web): static
# files for any HTTPS host. The only game files in it are the official demo.
set -eu
cd "$(dirname "$0")/.."
out=${1:-bin/web}
mkdir -p "$out"
GOOS=js GOARCH=wasm go build -buildvcs=false -trimpath -ldflags='-s -w' -o "$out/pinball.wasm" ./cmd/pfweb
cp hosts/web/* "$out/"
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$out/"
# The alphabet of the Android overlay, itself generated from the game's sidebar font.
font=trilogy/hosts/android/java/io/github/voobrazimoe/trilogy/PixelFont.java
printf "const FONT = '%s';\n" "$(grep -o '"[0-9a-f]\{16\}"' "$font" | tr -d '"\n')" > "$out/font.js"
cp art/app-icon/png/256/pinballfantasies.png "$out/icon-256.png"
cp art/app-icon/png/512/pinballfantasies.png "$out/icon-512.png"
