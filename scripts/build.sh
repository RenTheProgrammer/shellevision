#!/bin/sh
# Builds agent-watch for every system into dist/, with checksums. Usage: scripts/build.sh v1.2.3
set -eu
version=${1:?usage: scripts/build.sh v1.2.3}
cd "$(dirname "$0")/.."
rm -rf dist
mkdir dist
for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64; do
	os=${target%/*} arch=${target#*/}
	CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -ldflags "-s -w -X github.com/RenTheProgrammer/shellevision/internal/update.Version=$version" -o dist/agent-watch ./cmd/agent-watch
	cp LICENSE dist/
	tar -czf "dist/agent-watch_${os}_$arch.tar.gz" -C dist agent-watch LICENSE
	rm dist/agent-watch dist/LICENSE
done
cd dist
sha256sum ./*.tar.gz | sed 's|\./||' >checksums.txt
cat checksums.txt
