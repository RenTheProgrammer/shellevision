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
AGENT_WATCH_RELEASES=file://$tmp/web # curl reads files too
export AGENT_WATCH_RELEASES AGENT_WATCH_DIR="$tmp/a folder/bin"

sh install.sh
[ "$("$AGENT_WATCH_DIR/agent-watch" --version)" = "agent-watch $version" ]
AGENT_WATCH_VERSION=$version sh install.sh >/dev/null # over the old one
if AGENT_WATCH_VERSION=v0.0.0 sh install.sh 2>/dev/null; then echo "installed a release that isn't there"; exit 1; fi
for f in "$tmp"/web/latest/download/*.tar.gz; do echo x >>"$f"; done
rm "$AGENT_WATCH_DIR/agent-watch"
if sh install.sh 2>"$tmp/said"; then echo "installed a damaged download"; exit 1; fi
grep -q 'checksum is wrong' "$tmp/said"
[ ! -e "$AGENT_WATCH_DIR/agent-watch" ]
echo "install.sh works"
