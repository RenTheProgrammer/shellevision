package dashboard

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/RenTheProgrammer/shellevision/internal/ansi"
	"github.com/RenTheProgrammer/shellevision/internal/transcript"
)

// summary looks back on the agents of the sessions' last turn, when all of them are done. Without any it is nil.
func (o *Settings) summary(sessions, agents []*transcript.Agent, now float64, width, room int) []string {
	var team []*transcript.Agent
	for _, a := range agents {
		if a.Status(now) == "done" && slices.ContainsFunc(sessions, func(s *transcript.Agent) bool {
			return s.Started != 0 && a.Started >= s.Started && strings.Contains(a.Path, "/"+s.ID+"/")
		}) {
			team = append(team, a)
		}
	}
	if len(team) == 0 {
		return nil
	}
	slices.SortStableFunc(team, func(a, b *transcript.Agent) int {
		return cmp.Or(cmp.Compare(a.Started, b.Started), cmp.Compare(a.ID, b.ID))
	})
	first, last, written, longest := team[0].Started, 0.0, 0, 0
	for _, a := range team {
		last, written = max(last, a.LastSeen), written+a.Written
		longest = max(longest, ansi.Length(a.Title()))
	}
	const dot = "  ·  "
	heading := fmt.Sprintf("All %d agents are done", len(team))
	if len(team) == 1 {
		heading = "The agent is done"
	}
	heading = "  " + ansi.Foreground(ansi.Green) + "✓ " + ansi.Bold + ansi.Foreground(ansi.Ink) + heading + ansi.Reset + ansi.Foreground(ansi.Muted) + dot + ansi.Ago(last-first)
	if written > 0 {
		heading += dot + thousands(written) + " written"
	}
	out := []string{ansi.Clip(heading, width) + ansi.Reset, ""}
	longest = min(longest, max(12, width/3))
	for n, a := range team {
		if len(out) >= room-1 && n < len(team)-1 {
			out = append(out, ansi.Clip(ansi.Foreground(ansi.Faint)+fmt.Sprintf("    … and %d more", len(team)-n), width)+ansi.Reset)
			break
		}
		colours, label := o.typeLook(a.Kind())
		title := ansi.Trunc(a.Title(), longest)
		line := "    " + ansi.Foreground(ansi.Ink) + title + ansi.Spaces(longest-ansi.Length(title)) + "  " + ansi.Foreground(colours[0]) + label + ansi.Foreground(ansi.Muted) + dot + ansi.Ago(a.LastSeen-a.Started)
		if a.Tests != "" {
			line += dot + a.Tests
		}
		if a.Stuck != 0 {
			line += dot + ansi.Foreground(ansi.Amber) + "✗ was stuck"
		}
		out = append(out, ansi.Clip(line, width)+ansi.Reset)
	}
	return out
}
