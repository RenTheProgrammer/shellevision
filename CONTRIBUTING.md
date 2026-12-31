# Building, testing and releasing

You need [Go](https://go.dev/dl/) 1.26 or newer.

```sh
git clone https://github.com/RenTheProgrammer/shellevision && cd shellevision
go build ./cmd/shellevision     # makes ./shellevision
go test ./...
```

For another system: `GOOS=darwin GOARCH=arm64 go build ./cmd/shellevision`.

Open panes keep running the program they started with: after a new build, quit with `q` and reopen. Their header says so too.

## Where things are

`cmd/shellevision` only starts the program. The rest is in `internal/`, from the top down:

| Package | What |
|---|---|
| `app` | the arguments, the help text and the main loop |
| `dashboard` | the pane: cards, layout, and Clawd acting out what the agents do |
| `clawd` | Clawd himself: his looks, his scenes and the pixel art |
| `transcript` | finding and reading transcripts, and what an agent is doing |
| `mux` | opening, following and moving a split, in kitty and tmux |
| `terminal` | window size, keys, and whether the terminal draws images |
| `config` | the settings |
| `demo` | the made-up session of `--demo` |
| `notify` | noticing what is news, and sending notifications |
| `update` | looking for a newer release |
| `ansi`, `clock`, `kit`, `phase` | coloured text, the time, small helpers and shared names |
| `golden`, `testkit` | for the tests |

The gallery page is in `gallery/`.

## Tests

`testdata/golden.json.gz` records what the dashboard draws for made-up transcripts, down to every pixel, and the tests check that it still does.

After changing on purpose what the dashboard draws, record the new results and check the change by eye:

```sh
go test ./internal/clawd -run GoldenArt -update
go test ./internal/dashboard -run GoldenFrames -update
go test ./internal/transcript -run GoldenCommands -update   # which scene a command gets
```

The animations in the README are drawn by the program's own code:

```sh
go test ./internal/clawd -run TestDocs -docs
```

So are those in the gallery, a web page that plays every animation and lets you dress Clawd. `scripts/gallery.sh` compiles it into `dist/gallery/`; to look at it, serve that folder with any web server. GitHub puts it [online](https://rentheprogrammer.github.io/shellevision/) after every push to `main`.

`docs/pane.png` is a picture of an example pane and was made by hand.

## Linting

[golangci-lint](https://golangci-lint.run/docs/welcome/install/) checks the code and its formatting, with the rules in `.golangci.yml`. GitHub runs it too, and a pull request can't be merged until it passes.

```sh
golangci-lint run          # what is wrong
golangci-lint run --fix    # and repair what it can
```

## Releases

Merging and releasing are separate. A pull request can go into `main` as soon as it is ready; a release comes at most once a week, on Friday, and only if there is something new for users.

| | When | Version |
|---|---|---|
| Regular release | Friday | the middle number goes up: `v0.7.0` |
| Urgent fix | right away, when something is really broken, with nothing else in it | the last number goes up: `v0.6.1` |

Use a build of `main` yourself in the days before. If other changes are already waiting in `main`, make an urgent fix on a branch from the last tag, tag it there, and bring the fix to `main` too.

Before a regular release, read the notes (see below) and try `shellevision --demo`. Then:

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
