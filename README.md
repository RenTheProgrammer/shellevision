# agent-watch

A live, read-only terminal dashboard of Claude Code subagents: each agent's goal, progress, current work and status, with a Clawd that acts out what it is doing.

One program file, for Linux and macOS.

## Install

With [Go](https://go.dev/dl/) 1.26 or newer:

```sh
git clone https://github.com/RenTheProgrammer/agent-watch && cd agent-watch
go build        # makes ./agent-watch
```

The result needs nothing else, so it can be copied to any machine with the same system. For another one: `GOOS=darwin GOARCH=arm64 go build`.

## Run

```sh
./agent-watch            # the project of the current directory
./agent-watch --all      # every project
./agent-watch --split    # open in a kitty split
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
| `kitty.go` | opening, following and moving a kitty split |
