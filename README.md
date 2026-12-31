<h1 align="center">shellevision</h1>

<p align="center">
  <b>Television for your shell. The show: your Claude Code agents.</b>
</p>

<p align="center">
  <img src="docs/spell.gif" alt="Clawd in a top hat waves a wand, and a new Clawd appears in a beam of light" width="468">
</p>

`shellevision` is a live dashboard for the terminal. It shows what your Claude Code session and each of its subagents are doing, and a little Clawd acts it out.

![A pane with four cards: the main session and three subagents, each with its goal, progress and current action](docs/pane.png)

## Install

```sh
curl -fsSL https://raw.githubusercontent.com/RenTheProgrammer/shellevision/main/install.sh | sh
```

For Linux and macOS. Run it again to update. Panes that are open tell you to reopen them.

## Use

```sh
shellevision                       # agents of the project you are in
shellevision --split               # in a split next to your session (kitty or tmux)
shellevision --clawd-style pixel   # Clawd as pixel art, as in the pictures here
shellevision --all                 # agents of every project
shellevision --demo                # a made-up session, to see what it is like
```

Press `a` to also show finished agents, and `q` to quit. Select a card with the arrow keys and open it with Enter, to see the whole task and what the agent did lately; Esc goes back. When all agents are done, you get a summary. `shellevision --help` lists everything else.

## Notifications

You get a message when:

- Claude needs your answer, or is done after a minute or more
- an agent is stuck: the same thing failed twice, or three things in a row
- agents are done

In kitty they only come while you can't see the pane. `--no-notify` turns them off.

## Tokens

Each card tells how full the agent's context is, such as `context 142k (14%)`. It turns amber from 80%. Where there is room, it also tells how many tokens the agent wrote.

## What he acts out

| | | | |
|:-:|:-:|:-:|:-:|
| ![](docs/running-tests.gif) | ![](docs/writing-code.gif) | ![](docs/reading.gif) | ![](docs/searching.gif) |
| Running tests | Writing code | Reading | Searching code |
| ![](docs/web.gif) | ![](docs/git.gif) | ![](docs/building.gif) | ![](docs/plumbing.gif) |
| Searching the web | Using git | Building | Other work |
| ![](docs/cheering.gif) | ![](docs/falling.gif) | ![](docs/stuck.gif) | ![](docs/waiting.gif) |
| Tests passed | Tests failed | Stuck | Waiting for you |

The main session summons each new agent with a spell. When an agent is done, it hands over its report and waves goodbye:

![A cat Clawd sends up a scroll; a Clawd in a top hat catches it, reads it and ticks it off](docs/handover.gif)

Agents also get tired after an hour, and dress for the season.

**[See all the animations in the gallery](https://rentheprogrammer.github.io/shellevision/)**, where you can also dress Clawd yourself.

Every agent has a look of its own, and a few are rare:

![A teal Clawd with a crown, a purple one with sunglasses, and three rare ones: golden, rainbow and ghost](docs/looks.gif)

## Terminals

| | Works in |
|---|---|
| Dashboard, with Clawd as text | any terminal with 24-bit colour, also inside tmux |
| Pixel Clawd | kitty; other terminals with [kitty's graphics protocol](https://sw.kovidgoyal.net/kitty/graphics-protocol/) should work too |
| `--split` | kitty and tmux |

Where pixel Clawd isn't possible, you get the text one.

## Settings

Put these in `~/.config/shellevision.toml`, or in `.shellevision.toml` for one project. All are optional.

```toml
clawd_style = "pixel"     # or "text"
clawd_size  = "large"     # or "small"
clawd_color = "teal"      # a name, a hex colour, or "accent" for each card's own
accessories = true        # hats and glasses
main = true               # a card for the main session
notify = true             # or false, or some of ["waiting", "stuck", "done"]
hours = 3                 # how far back to look
update_check = true       # look for a new release once a day
```

`shellevision --help` has the full list.

## Privacy

It only reads Claude Code's own files on your computer, and never changes them. The one thing it does online is asking GitHub for the latest version once a day, which `update_check = false` turns off.

## It used to be called agent-watch

Until v0.6.0 the command was `agent-watch`. That still works, and so do settings in `agent-watch.toml` if there is no `shellevision.toml`.

## More

- [Building, testing and releasing](CONTRIBUTING.md)
- [MIT license](LICENSE)

This is an unofficial project, not made or endorsed by Anthropic. Clawd is Anthropic's mascot; the license covers this code, not him.
