#!/bin/sh
# Builds the gallery, a web page that plays every pixel animation, into dist/gallery/.
set -eu
cd "$(dirname "$0")/.."
out=dist/gallery
rm -rf "$out"
mkdir -p "$out"
GOOS=js GOARCH=wasm go build -trimpath -ldflags "-s -w" -o "$out/gallery.wasm" ./gallery
cp gallery/index.html "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$out/"
ls -l "$out"
