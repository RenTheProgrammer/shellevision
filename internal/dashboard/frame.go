// Package dashboard draws the pane: the cards, their layout, and Clawd acting out what the agents do.
package dashboard

import (
	"cmp"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/RenTheProgrammer/shellevision/internal/ansi"
	"github.com/RenTheProgrammer/shellevision/internal/clawd"
	"github.com/RenTheProgrammer/shellevision/internal/clock"
	"github.com/RenTheProgrammer/shellevision/internal/config"
	"github.com/RenTheProgrammer/shellevision/internal/kit"
	"github.com/RenTheProgrammer/shellevision/internal/transcript"
)

// How much a card tells, by level: when not all cards fit in the pane, all of them get shorter.
// 0: everything; 1: one line of the goal, no to-do list; 2: only who, Clawd and the current action; 3: without Clawd;
// 4: one line without a frame. layouts are tried in this order: the level, and the fewest columns for a card when
// several stand side by side.
var layouts = [][2]int{{0, 54}, {0, 44}, {1, 54}, {1, 44}, {2, 44}, {2, 36}, {3, 36}, {4, 60}}

// longest is the first text that fits, or "".
func longest(room int, texts ...string) string {
	for _, t := range texts {
		if ansi.Length(t) <= room {
			return t
		}
	}
	return ""
}

// header: short: one line, for a low pane.
func header(width int, agents []*transcript.Agent, now float64, big bool, opts *Settings, project string, short bool) []string {
	const title = "Agents"
	running := 0
	for _, a := range agents {
		running += kit.Btoi(a.Status(now) == "running")
	}
	counted := fmt.Sprintf("%d running · %d hidden", running, len(agents)-running)
	keys := "a: show all  ·  q to quit"
	if opts.ShowAll {
		counted = fmt.Sprintf("%d running · %d shown", running, len(agents))
		keys = "a: running only  ·  q to quit"
	}
	if opts.Opened {
		keys = "esc: back  ·  q to quit"
	} else if opts.Selected != "" {
		keys = "enter: open  ·  esc: back  ·  q to quit"
	}
	full := counted
	if project != "" {
		full = filepath.Base(project) + " · " + counted
	}
	hour := time.UnixMicro(int64(now * 1e6)).Format("15:04:05")
	big = big && !short && 1+2*len(title)+3+ansi.Length(counted) <= width
	stats := longest(width-1-len(title)*(1+kit.Btoi(big))-3, full, counted, fmt.Sprintf("%d running", running))
	line := " " + ansi.Bold + ansi.Foreground(ansi.Ink) + title + ansi.Reset + ansi.Foreground(ansi.Muted) + "   " + stats + ansi.Reset
	if short {
		left := width - 1 - len(title) - 3 - ansi.Length(stats) - 3
		if left > 0 {
			line += "   "
		}
		return []string{line + ansi.Foreground(ansi.Faint) + opts.footnote(left, hour, keys) + ansi.Reset}
	}
	lines := []string{line}
	if big { // kitty text sizing protocol (OSC 66): double-size text spanning two rows
		lines = []string{" \x1b]66;s=2;" + title + "\x07" + ansi.Foreground(ansi.Muted) + "   " + stats + ansi.Reset, ""}
	}
	return append(lines, " "+ansi.Foreground(ansi.Faint)+opts.footnote(width-1, hour, keys)+ansi.Reset, "")
}

// footnote is the faint part of the header: the time, the keys, the version, and in amber what there is to know about it.
func (o *Settings) footnote(room int, hour, keys string) string {
	const dot = "  ·  "
	all := hour + dot + keys
	full := all
	if o.Version != "" {
		full += dot + o.Version
	}
	if o.Replaced { // this matters more than all the rest
		note := longest(room, "updated: quit and reopen", "updated")
		rest := longest(room-ansi.Length(dot+note), full, all, keys, hour)
		if rest != "" {
			rest += dot
		}
		return rest + ansi.Foreground(ansi.Amber) + note
	}
	if o.Newer != "" {
		note := o.Newer + " is out"
		if rest := longest(room-ansi.Length(dot+note), full, all); rest != "" {
			return rest + dot + ansi.Foreground(ansi.Amber) + note
		}
	}
	return longest(room, full, all, keys, hour)
}

// layout puts the cards side by side where the pane is wide, and as long as fits: the first level at which all are visible.
func layout(cards []*transcript.Agent, width, height int, now float64, tick int, opts *Settings) []string {
	if len(cards) == 0 {
		return nil
	}
	var columns [][]string
	var wide, tall int
	fits := false
	for _, try := range layouts {
		level, narrowest := try[0], try[1]
		across := max(1, min(len(cards), (width-1)/(narrowest+1)))
		wide = max(20, (width-1)/across-1)
		columns, tall = make([][]string, across), 0 // every card keeps its column, whatever the others' heights
		for n, a := range cards {
			c := &columns[n%across]
			*c = append(*c, card(a, wide, now, tick, opts, level)...)
			if level < 2 {
				*c = append(*c, "")
			}
			tall = max(tall, len(*c))
		}
		if fits = tall-kit.Btoi(level < 2) <= height; fits {
			break
		}
	}
	hidden := 0
	if !fits { // even as single lines there are too many
		tall = max(1, height-1)
		hidden = len(cards)
		for i, c := range columns {
			columns[i] = c[:min(tall, len(c))]
			hidden -= len(columns[i])
		}
	}
	out := make([]string, 0, tall+1)
	for row := range tall {
		var line strings.Builder
		empty := true
		for _, c := range columns {
			cell := ""
			if row < len(c) {
				cell = c[row]
			}
			empty = empty && cell == ""
			line.WriteString(" " + cell + ansi.Spaces(wide-ansi.VisibleLen(cell)))
		}
		if empty {
			out = append(out, "")
		} else {
			out = append(out, line.String())
		}
	}
	if hidden > 0 {
		out = append(out, ansi.Foreground(ansi.Faint)+ansi.Clip(fmt.Sprintf("  … %d more (make the pane larger)", hidden), width)+ansi.Reset)
	}
	return out
}

// Settings are the options of a run, and what is known of its terminal.
type Settings struct {
	config.Options
	Sprites  *Sprites // when the pixel style can be drawn
	Version  string   // of this program, for the header
	Newer    string   // the name of a newer release, if there is one
	Replaced bool     // the program's file is another one by now, so the pane should be reopened

	Selected string   // the id of the agent whose card is marked
	Opened   bool     // and shown in the whole pane
	shown    []string // the ids of the cards, in order
}

// View is what the pane shows.
type View struct {
	Agents, Sessions []*transcript.Agent // the main sessions go on top
	Project          string
	Note             string // shown instead of any agent, e.g. when the followed window has no Claude session
	Big              bool
	Opts             *Settings
}

// Frame draws the pane, as lines.
func (v View) Frame(width, height, tick int) []string {
	now, opts := clock.Now(), v.Opts
	agents, sessions := v.Agents, slices.Clone(v.Sessions)
	if v.Note != "" {
		agents, sessions = nil, nil
	}
	for _, s := range sessions {
		s.Helpers = slices.ContainsFunc(agents, func(a *transcript.Agent) bool {
			return a.Status(now) == "running" && strings.Contains(a.Path, "/"+s.ID+"/")
		})
	}
	slices.SortStableFunc(sessions, func(a, b *transcript.Agent) int {
		return cmp.Or(cmp.Compare(kit.Btoi(a.Status(now) != "running"), kit.Btoi(b.Status(now) != "running")), cmp.Compare(b.LastSeen, a.LastSeen))
	})
	if opts.drawsPixels() {
		opts.Sprites.relate(sessions, agents)
	}
	type place struct {
		*transcript.Agent
		group int
		by    float64
	}
	var visible []place
	for _, a := range agents {
		st := a.Status(now)
		p := place{a, map[string]int{"running": 0, "idle": 1, "done": 2}[st], -a.LastSeen}
		if st == "running" { // those at work keep their places, and new ones join at the end
			if p.by = a.Started; a.Started == 0 {
				p.by = now
			}
		}
		waves := st == "done" && opts.act(a, now) != nil // who has just finished stays until he has waved
		if waves {
			p.group = 0
		}
		if opts.ShowAll || st == "running" || waves {
			visible = append(visible, p)
		}
	}
	slices.SortStableFunc(visible, func(a, b place) int {
		return cmp.Or(cmp.Compare(a.group, b.group), cmp.Compare(a.by, b.by), cmp.Compare(a.ID, b.ID))
	})
	cards := sessions
	for _, p := range visible {
		cards = append(cards, p.Agent)
	}
	if opts.drawsPixels() {
		opts.Sprites.meet(cards, now)
	}
	opts.shown = opts.shown[:0]
	for _, a := range cards {
		opts.shown = append(opts.shown, a.ID)
	}
	if opts.Opened { // also when he is done by now
		for _, a := range slices.Concat(sessions, agents) {
			if a.ID == opts.Selected {
				out := header(width, agents, now, v.Big, opts, v.Project, height < 24)
				return append(out, opened(a, width, height-len(out), now, tick, opts)...)
			}
		}
	}
	if opts.Selected != "" && (opts.Opened || !slices.Contains(opts.shown, opts.Selected)) { // he is gone
		opts.Selected, opts.Opened = "", false
	}
	out := header(width, agents, now, v.Big, opts, v.Project, height < 24)
	var below []string
	if len(visible) == 0 && v.Note == "" && !opts.ShowAll {
		below = opts.summary(sessions, agents, now, width, max(4, height/2))
	}
	if len(visible) == 0 && below == nil {
		text := v.Note
		if text == "" && opts.ShowAll {
			text = "No subagents in this project recently."
		} else if text == "" {
			how := "press a"
			if opts.Once {
				how = "use --done"
			}
			text = fmt.Sprintf("No agents running · %s to see the last %.6g h", how, opts.Hours)
		}
		for _, l := range ansi.Wrap(text, width-2, 2) {
			below = append(below, ansi.Foreground(ansi.Muted)+"  "+l+ansi.Reset)
		}
	}
	out = append(out, layout(cards, width, height-len(out)-len(below), now, tick, opts)...)
	out = append(out, below...)
	return out[:min(len(out), height)]
}

func (o *Settings) tier(a *transcript.Agent) string {
	return cmp.Or(o.ForceRare, clawd.Rarity(a.ID, o.RareRate))
}

func (o *Settings) drawsPixels() bool { return o.Clawd && o.Sprites != nil && o.Sprites.cellW > 0 }

func (o *Settings) act(a *transcript.Agent, now float64) *act {
	if !o.drawsPixels() {
		return nil
	}
	return o.Sprites.act(a, now)
}
