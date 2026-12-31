#!/bin/sh
# Installs or updates agent-watch: the latest release, checked against its checksum.
#
#   curl -fsSL https://raw.githubusercontent.com/RenTheProgrammer/shellevision/main/install.sh | sh
#
# AGENT_WATCH_DIR      where to put it (default: ~/.local/bin)
# AGENT_WATCH_VERSION  a certain release, such as v1.2.3 (default: the latest)
set -eu

fail() {
	echo "agent-watch: $1" >&2
	exit 1
}

# In a function, so that a download that breaks off halfway runs nothing.
main() {
	releases=${AGENT_WATCH_RELEASES:-https://github.com/RenTheProgrammer/shellevision/releases}
	dir=${AGENT_WATCH_DIR:-$HOME/.local/bin}
	if [ -n "${AGENT_WATCH_VERSION:-}" ]; then
		from=$releases/download/$AGENT_WATCH_VERSION
	else
		from=$releases/latest/download
	fi

	case $(uname -s) in
	Linux) os=linux ;;
	Darwin) os=darwin ;;
	*) fail "there is no build for $(uname -s), only for Linux and macOS (on Windows, use WSL)" ;;
	esac
	case $(uname -m) in
	x86_64 | amd64) arch=amd64 ;;
	aarch64 | arm64) arch=arm64 ;;
	*) fail "there is no build for $(uname -m), only for x86-64 and ARM64" ;;
	esac
	file=agent-watch_${os}_$arch.tar.gz

	command -v curl >/dev/null || fail "curl is needed"
	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT
	for name in "$file" checksums.txt; do
		curl -fsSL -o "$tmp/$name" "$from/$name" || fail "can't download $from/$name"
	done
	grep " $file\$" "$tmp/checksums.txt" >"$tmp/wanted" || fail "no checksum for $file"
	if command -v sha256sum >/dev/null; then
		(cd "$tmp" && sha256sum -c wanted >/dev/null 2>&1) || fail "the download is damaged: its checksum is wrong"
	else
		(cd "$tmp" && shasum -a 256 -c wanted >/dev/null 2>&1) || fail "the download is damaged: its checksum is wrong"
	fi
	tar -xzf "$tmp/$file" -C "$tmp" agent-watch

	mkdir -p "$dir"
	# copied next to the old one and then renamed, so that a running agent-watch isn't disturbed
	cp "$tmp/agent-watch" "$dir/.agent-watch.new"
	chmod 755 "$dir/.agent-watch.new"
	mv -f "$dir/.agent-watch.new" "$dir/agent-watch"
	echo "Installed $("$dir/agent-watch" --version) in $dir"
	case :$PATH: in
	*":$dir:"*) ;;
	*) echo "$dir is not in your PATH yet: add it, or run $dir/agent-watch" ;;
	esac
}

main
