# shellevision

Television for your shell, and the show is your coding agents. The program is called `agent-watch`. It is a live, read-only dashboard of Claude Code subagents: each agent's goal, progress, current work and status, with a Clawd that acts out what it is doing.

One program file, for Linux and macOS.

## Install

```sh
curl -fsSL https://raw.githubusercontent.com/RenTheProgrammer/shellevision/main/install.sh | sh
```

This puts the latest release in `~/.local/bin`, after checking its checksum. Run it again to update. `AGENT_WATCH_DIR` chooses another folder and `AGENT_WATCH_VERSION` a certain release.

Once a day a running agent-watch asks GitHub for the name of the latest release, and its header tells when there is a newer one. `--no-update-check`, or `update_check = false` in a config file, turns that off. `agent-watch --check-update` asks right away.

Or build it, with [Go](https://go.dev/dl/) 1.26 or newer:

```sh
git clone https://github.com/RenTheProgrammer/shellevision && cd shellevision
go build -o agent-watch .
```

The result needs nothing else, so it can be copied to any machine with the same system. For another one: `GOOS=darwin GOARCH=arm64 go build -o agent-watch .`.

## Run

```sh
./agent-watch            # the project of the current directory
./agent-watch --all      # every project
./agent-watch --split    # open in a split, in kitty or tmux
./agent-watch --clawd-style pixel   # Clawd as a real picture (needs kitty's graphics protocol)
./agent-watch --help     # all options, keys and config file settings
```

The card on top is the main session, the one you talk to: your last prompt, what it is doing, and whether it waits for you or for its subagents. `--no-main` hides it.

The cards adapt to the pane: side by side when it is wide, and shorter when they would not all fit, down to one line each.

Open panes keep running the program they started with: after a new build, quit with `q` and reopen.

## Pixel style

Clawd has a scene for each activity: running tests, writing code or tests, checking, reading, searching code or the web, git, building, waiting. The main session summons its new agents with a spell. He reacts when he starts, when tests pass or fail, when a to-do is done and when he finishes, and a neighbour waves back. After an hour he gets tired, and hats follow the season. The text style shows none of this beyond its own few scenes.

## Test

```sh
go test .
```

agent-watch was first written in Python. That version is in `python/`, for reference. `testdata/golden.json.gz` records what it does with made-up transcripts, and the tests check that this one does exactly the same. After changing on purpose what the dashboard draws, record the new results with `go test -run 'Golden(Art|Frames)' . -update`, and check the change by eye.

## Release

```sh
git tag v1.2.3 && git push origin v1.2.3
```

GitHub then tests it, builds it for Linux and macOS, and publishes a release. Its notes are the commit messages since the release before, so those are worth writing well. `scripts/release-notes.sh v1.2.3` shows them beforehand, once the tag exists.

## Files

| File | What |
|---|---|
| `main.go`, `terminal.go` | arguments, the main loop, keys and window size |
| `config.go` | settings and config files |
| `discover.go`, `agent.go` | finding and reading transcripts |
| `commands.go` | what a shell command is for, and test results |
| `cards.go` | cards, header and layout |
| `clawd.go`, `look.go` | Clawd as text, and what he looks like |
| `art.go`, `sprites.go` | the pixel style: drawings, reactions, and images in the terminal |
| `kitty.go`, `tmux.go` | opening, following and moving a split |
| `update.go` | looking for a newer release |
| `install.sh`, `scripts/` | installing, building and release notes |

## License

[MIT](LICENSE). This is an unofficial project, not made or endorsed by Anthropic. Clawd is Anthropic's mascot; the license covers this code, not him.
