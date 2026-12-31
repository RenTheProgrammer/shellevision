#!/bin/sh
# Tries install.sh with the builds in dist/. Usage: scripts/test-install.sh v1.2.3
set -eu
version=${1:?usage: scripts/test-install.sh v1.2.3}
cd "$(dirname "$0")/.."
tmp=$(mktemp -d)
mkdir -p "$tmp/web/latest" "$tmp/web/download"
cp -r dist "$tmp/web/latest/download"
cp -r dist "$tmp/web/download/$version"
trap 'rm -rf "$tmp"' EXIT
SHELLEVISION_RELEASES=file://$tmp/web # curl reads files too
export SHELLEVISION_RELEASES SHELLEVISION_DIR="$tmp/a folder/bin"

sh install.sh
[ "$("$SHELLEVISION_DIR/shellevision" --version)" = "shellevision $version" ]
[ "$("$SHELLEVISION_DIR/agent-watch" --version)" = "shellevision $version" ] # the old name
SHELLEVISION_VERSION=$version sh install.sh >/dev/null # over the old one
if SHELLEVISION_VERSION=v0.0.0 sh install.sh 2>/dev/null; then echo "installed a release that isn't there"; exit 1; fi
for f in "$tmp"/web/latest/download/*.tar.gz; do echo x >>"$f"; done
rm "$SHELLEVISION_DIR/shellevision"
if sh install.sh 2>"$tmp/said"; then echo "installed a damaged download"; exit 1; fi
grep -q 'checksum is wrong' "$tmp/said"
[ ! -e "$SHELLEVISION_DIR/shellevision" ]

# a release from before the new name
old=$tmp/web/download/v0.5.0
mkdir -p "$old" "$tmp/old"
printf '#!/bin/sh\necho agent-watch v0.5.0\n' >"$tmp/old/agent-watch"
chmod 755 "$tmp/old/agent-watch"
for target in linux_amd64 linux_arm64 darwin_amd64 darwin_arm64; do
	tar -czf "$old/agent-watch_$target.tar.gz" -C "$tmp/old" agent-watch
done
(cd "$old" && sha256sum ./*.tar.gz | sed 's|\./||' >checksums.txt)
SHELLEVISION_VERSION=v0.5.0 sh install.sh >/dev/null
[ "$("$SHELLEVISION_DIR/shellevision" --version)" = "agent-watch v0.5.0" ]
echo "install.sh works"
