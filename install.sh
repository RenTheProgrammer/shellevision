#!/bin/sh
# Installs or updates shellevision: the latest release, checked against its checksum.
#
#   curl -fsSL https://raw.githubusercontent.com/RenTheProgrammer/shellevision/main/install.sh | sh
#
# SHELLEVISION_DIR      where to put it (default: ~/.local/bin)
# SHELLEVISION_VERSION  a certain release, such as v1.2.3 (default: the latest)
set -eu

fail() {
	echo "shellevision: $1" >&2
	exit 1
}

# In a function, so that a download that breaks off halfway runs nothing.
main() {
	releases=${SHELLEVISION_RELEASES:-https://github.com/RenTheProgrammer/shellevision/releases}
	dir=${SHELLEVISION_DIR:-${AGENT_WATCH_DIR:-$HOME/.local/bin}}
	version=${SHELLEVISION_VERSION:-${AGENT_WATCH_VERSION:-}}
	if [ -n "$version" ]; then
		from=$releases/download/$version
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
	program=shellevision

	command -v curl >/dev/null || fail "curl is needed"
	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT
	curl -fsSL -o "$tmp/checksums.txt" "$from/checksums.txt" || fail "can't download $from/checksums.txt"
	if ! grep -q " shellevision_" "$tmp/checksums.txt"; then
		program=agent-watch # its name until v0.6.0
	fi
	file=${program}_${os}_$arch.tar.gz
	curl -fsSL -o "$tmp/$file" "$from/$file" || fail "can't download $from/$file"
	grep " $file\$" "$tmp/checksums.txt" >"$tmp/wanted" || fail "no checksum for $file"
	if command -v sha256sum >/dev/null; then
		(cd "$tmp" && sha256sum -c wanted >/dev/null 2>&1) || fail "the download is damaged: its checksum is wrong"
	else
		(cd "$tmp" && shasum -a 256 -c wanted >/dev/null 2>&1) || fail "the download is damaged: its checksum is wrong"
	fi
	tar -xzf "$tmp/$file" -C "$tmp" "$program"

	mkdir -p "$dir"
	# copied next to the old one and then renamed, so that a running shellevision isn't disturbed
	cp "$tmp/$program" "$dir/.shellevision.new"
	chmod 755 "$dir/.shellevision.new"
	mv -f "$dir/.shellevision.new" "$dir/shellevision"
	ln -sf shellevision "$dir/.agent-watch.new" # the old name keeps working
	mv -f "$dir/.agent-watch.new" "$dir/agent-watch"
	echo "Installed $("$dir/shellevision" --version) in $dir"
	case :$PATH: in
	*":$dir:"*) ;;
	*) echo "$dir is not in your PATH yet: add it, or run $dir/shellevision" ;;
	esac
}

main
