#!/bin/sh
# Writes the notes for a release: a line for each commit since the one before, by category. Usage: scripts/release-notes.sh v1.2.3
set -eu
version=${1:?usage: scripts/release-notes.sh v1.2.3}
repo=https://github.com/RenTheProgrammer/shellevision
before=$(git describe --tags --abbrev=0 --match 'v*.*.*' "$version^" 2>/dev/null || true)

# A commit's type, as in "feat: ..." or "fix(tmux): ...", decides where it goes. One without a type goes to Other.
git log --reverse --no-merges --format=%s "${before:+$before..}$version" | awk '
	BEGIN {
		split("New|Fixed|Faster|Documentation|Under the hood|Other", titles, "|")
		group["feat"] = 1; group["fix"] = 2; group["perf"] = 3; group["docs"] = 4
		group["refactor"] = group["test"] = group["build"] = group["ci"] = group["chore"] = group["style"] = 5
	}
	{
		type = $0
		sub(/(\([^)]*\))?!?: .*/, "", type)
		n = 6
		if (type != $0 && type in group) {
			n = group[type]
			breaking = $0 ~ /^[a-z]+(\([^)]*\))?!: /
			sub(/^[a-z]+(\([^)]*\))?!?: /, "")
			$0 = toupper(substr($0, 1, 1)) substr($0, 2)
			if (breaking) $0 = "**Breaking:** " $0
		}
		list[n] = list[n] "- " $0 "\n"
	}
	END {
		for (n = 1; n <= 6; n++)
			if (list[n] != "") printf "%s### %s\n\n%s", (shown++ ? "\n" : ""), titles[n], list[n]
	}'
echo
echo "Install or update: \`curl -fsSL https://raw.githubusercontent.com/RenTheProgrammer/shellevision/main/install.sh | sh\`"
if [ -n "$before" ]; then
	echo
	echo "[All changes]($repo/compare/$before...$version)"
fi
