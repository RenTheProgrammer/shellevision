# agent-watch

A live, read-only terminal dashboard of Claude Code subagents: each agent's goal, progress, current work and status, with a Clawd that acts out what it is doing.

One Python file, standard library only.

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

In Claude Code, `/agent-watch` opens the split. That skill runs `~/.claude/bin/agent-watch`, which is a symlink to the file here.

Open panes keep running the code they started with: after a change, quit with `q` and reopen.

## Pixel style

Clawd has a scene for each activity: running tests, writing code or tests, checking, reading, searching code or the web, git, building, waiting. The main session summons its new agents with a spell. He reacts when he starts, when tests pass or fail, when a to-do is done and when he finishes, and a neighbour waves back. After an hour he gets tired, and hats follow the season. The text style shows none of this beyond its own few scenes.

## Test

```sh
python3 -B tests/test_agent_watch.py            # everything
python3 -B tests/test_agent_watch.py Reactions  # one class
```

`python3 -m unittest` on the file doesn't work.
