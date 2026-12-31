# Building, testing and releasing

You need [Go](https://go.dev/dl/) 1.26 or newer.

```sh
git clone https://github.com/RenTheProgrammer/shellevision && cd shellevision
go build ./cmd/agent-watch     # makes ./agent-watch
go test ./...
```

For another system: `GOOS=darwin GOARCH=arm64 go build ./cmd/agent-watch`.

Open panes keep running the program they started with: after a new build, quit with `q` and reopen.

## Where things are

`cmd/agent-watch` only starts the program. The rest is in `internal/`, from the top down:

| Package | What |
|---|---|
| `app` | the arguments, the help text and the main loop |
| `dashboard` | the pane: cards, layout, and Clawd acting out what the agents do |
| `clawd` | Clawd himself: his looks, his scenes and the pixel art |
| `transcript` | finding and reading transcripts, and what an agent is doing |
| `mux` | opening, following and moving a split, in kitty and tmux |
| `terminal` | window size, keys, and whether the terminal draws images |
| `config` | the settings |
| `update` | looking for a newer release |
| `ansi`, `clock`, `kit` | coloured text, the time, and small helpers |
| `golden`, `testkit` | for the tests |

## Tests

agent-watch was first written in Python. That version is in `python/`, for reference. `testdata/golden.json.gz` records what it did with made-up transcripts, and the tests check that this one does the same.

After changing on purpose what the dashboard draws, record the new results and check the change by eye:

```sh
go test ./internal/clawd -run GoldenArt -update
go test ./internal/dashboard -run GoldenFrames -update
```

The animations in the README are drawn by the program's own code:

```sh
go test ./internal/clawd -run TestDocs -docs
```

`docs/pane.png` is a picture of an example pane and was made by hand.

## Releases

```sh
git tag v1.2.3 && git push origin v1.2.3
```

GitHub then tests it, builds it for Linux and macOS, and publishes a release. Its notes list the first line of each commit message since the release before. So make that line say what changed for the user, and start it with a type, which decides the category:

| Type | Category |
|---|---|
| `feat:` | New |
| `fix:` | Fixed |
| `perf:` | Faster |
| `docs:` | Documentation |
| `refactor:`, `test:`, `build:`, `ci:`, `chore:`, `style:` | Under the hood |
| none | Other |

For example `fix(tmux): the split opens in the right folder`. With an exclamation mark, as in `feat!:`, a change is marked as breaking.

To see the notes beforehand, make the tag and run `scripts/release-notes.sh v1.2.3` before you push it.
