package dashboard

import (
	"slices"
	"strings"

	"github.com/RenTheProgrammer/shellevision/internal/ansi"
	"github.com/RenTheProgrammer/shellevision/internal/transcript"
)

// Select moves to the next card, or with -1 to the one before. The first time it takes the first one, or the last.
func (o *Settings) Select(by int) {
	if len(o.shown) == 0 {
		return
	}
	at := slices.Index(o.shown, o.Selected)
	switch {
	case at < 0 && by < 0:
		at = len(o.shown) - 1
	case at < 0:
		at = 0
	default:
		at = (at + by + len(o.shown)) % len(o.shown)
	}
	o.Selected = o.shown[at]
}

// Back closes the open card, or else lets go of the selected one. It tells whether there was anything to do.
func (o *Settings) Back() bool {
	switch {
	case o.Opened:
		o.Opened = false
	case o.Selected != "":
		o.Selected = ""
	default:
		return false
	}
	return true
}

// opened is one agent in the whole pane: the card, his full task and to-do list, and what he did last.
func opened(a *transcript.Agent, width, height int, now float64, tick int, opts *Settings) []string {
	wide := max(20, width-2)
	var out []string
	for _, l := range card(a, wide, now, tick, opts, 1) {
		out = append(out, " "+l)
	}
	section := func(name string) {
		out = append(out, "", " "+ansi.Bold+ansi.Foreground(ansi.Ink)+ansi.Clip(name, wide)+ansi.Reset)
	}
	add := func(colour ansi.RGB, text string) {
		out = append(out, " "+ansi.Foreground(colour)+ansi.Clip(text, wide)+ansi.Reset)
	}
	if task := strings.TrimSpace(a.Task()); task != "" {
		section("Task")
		most := max(2, (height-len(out))/3)
		n := 0
		for l := range strings.Lines(task) {
			for _, part := range ansi.Wrap(l, wide, most) {
				if n++; n <= most {
					add(ansi.Muted, part)
				}
			}
		}
		if n > most {
			add(ansi.Faint, "…")
		}
	}
	if len(a.Todos) > 0 {
		section("To do")
		for _, t := range a.Todos {
			switch t.Status {
			case "completed":
				add(ansi.Faint, "✓ "+ansi.Trunc(t.Content, wide-2))
			case "in_progress":
				add(ansi.Ink, "◉ "+ansi.Trunc(t.Content, wide-2))
			default:
				add(ansi.Muted, "○ "+ansi.Trunc(t.Content, wide-2))
			}
		}
	}
	if len(a.Recent) > 0 {
		section("Lately")
		for _, did := range slices.Backward(a.Recent) { // the newest first, as many as fit
			if len(out) >= height {
				break
			}
			since, sign, colour := ansi.Ago(now-did.At)+" ago", "  ", ansi.Muted
			if did.Failed {
				sign, colour = "✗ ", ansi.Amber
			}
			room := max(1, wide-2-ansi.Length(since)-2)
			what := ansi.Trunc(strings.Join(strings.Fields(did.What), " "), room)
			add(colour, sign+what+ansi.Spaces(room-ansi.Length(what)+2)+since)
		}
	}
	return out[:min(len(out), max(0, height))]
}
