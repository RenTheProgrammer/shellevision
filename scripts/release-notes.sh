#!/bin/sh
# Writes the notes for a release: the commits since the one before. Usage: scripts/release-notes.sh v1.2.3
set -eu
version=${1:?usage: scripts/release-notes.sh v1.2.3}
repo=https://github.com/RenTheProgrammer/shellevision
before=$(git describe --tags --abbrev=0 --match 'v*.*.*' "$version^" 2>/dev/null || true)

echo "## What's new"
echo
# the subject in bold, its explanation below; without trailers such as Co-authored-by
git log --reverse --no-merges --format='- **%s**%n%n%w(0,2,2)%b' "${before:+$before..}$version" |
	grep -viE '^ *(co-authored-by|signed-off-by|[a-z-]+-session):' | cat -s
echo
echo "## Install or update"
echo
echo '```sh'
echo "curl -fsSL https://raw.githubusercontent.com/RenTheProgrammer/shellevision/main/install.sh | sh"
echo '```'
if [ -n "$before" ]; then
	echo
	echo "All changes: $repo/compare/$before...$version"
fi
