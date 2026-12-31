package dashboard

import (
	"cmp"
	"fmt"
	"regexp"
	"strings"

	"github.com/RenTheProgrammer/shellevision/internal/ansi"
	"github.com/RenTheProgrammer/shellevision/internal/clawd"
	"github.com/RenTheProgrammer/shellevision/internal/config"
	"github.com/RenTheProgrammer/shellevision/internal/kit"
	names "github.com/RenTheProgrammer/shellevision/internal/phase"
	"github.com/RenTheProgrammer/shellevision/internal/transcript"
)

var (
	spin        = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	eighths     = []string{" ", "▏", "▎", "▍", "▌", "▋", "▊", "▉"}
	typeColours = map[string]config.Gradient{ // start, end; other types get theirs from their name
		"backend-developer":  {{52, 211, 190}, {59, 130, 246}},
		"frontend-developer": {{192, 132, 252}, {244, 114, 182}},
		"agent":              {{148, 163, 184}, {203, 213, 225}},
	}
)

func nameGradient(kind string) config.Gradient {
	n := kit.Digest("colour2773", kind) // a salt that keeps the common agent types apart
	hue, saturation, lightness := float64(n%360), 0.65+float64(n/360%4)*0.07, 0.66+float64(n/1440%3)*0.04
	return config.Gradient{ansi.Hsl(hue, saturation, lightness), ansi.Hsl(hue+35, saturation, lightness)}
}

// typeLook is an agent type's gradient and display name.
func (o *Settings) typeLook(kind string) (config.Gradient, string) {
	conf := o.Types[kind]
	colours, ok := typeColours[kind]
	if conf.Colors != nil {
		colours = *conf.Colors
	} else if !ok {
		colours = nameGradient(kind)
	}
	return colours, cmp.Or(conf.Label, kind)
}

func bar(width int, part float64, g config.Gradient) string {
	var out strings.Builder
	full := part * float64(width)
	for i := range width {
		c := ansi.Lerp(g[0], g[1], float64(i)/float64(max(1, width-1)))
		if i < int(full) {
			out.WriteString(ansi.Foreground(c) + "█")
			continue
		}
		if i == int(full) && part < 1 {
			if e := eighths[int((full-float64(int(full)))*8)]; e != " " {
				out.WriteString(ansi.Foreground(c) + ansi.Background(ansi.Edge) + e + ansi.Reset)
				continue
			}
		}
		out.WriteString(ansi.Foreground(ansi.Edge) + "█")
	}
	return out.String() + ansi.Reset
}

func shimmer(width int, g config.Gradient, tick int) string {
	var out strings.Builder
	centre := kit.FloatMod(float64(tick)*0.9, float64(width+16)) - 8
	for i := range width {
		glow := max(0.0, 1-abs(float64(i)-centre)/7)
		c := ansi.Lerp(ansi.Edge, ansi.Lerp(g[0], g[1], float64(i)/float64(max(1, width-1))), 0.25+0.75*glow)
		if glow > 0.15 {
			out.WriteString(ansi.Foreground(c) + "█")
		} else {
			out.WriteString(ansi.Foreground(c) + "▬")
		}
	}
	return out.String() + ansi.Reset
}

func abs(x float64) float64 { return max(x, -x) }

// thousands is a number of tokens, short.
func thousands(n int) string {
	switch {
	case n < 1000:
		return fmt.Sprint(n)
	case n < 999_500:
		return fmt.Sprintf("%dk", kit.Round(float64(n)/1000))
	}
	return fmt.Sprintf("%.1fM", float64(n)/1e6)
}

const nearlyFull = 0.8 // of the context, then it turns amber

// contextOf tells how full his context is, as elaborately as fits, and whether that is nearly full.
func contextOf(a *transcript.Agent, fits func(string) bool) (text string, full bool) {
	if a.Context == 0 {
		return "", false
	}
	texts := []string{"context " + thousands(a.Context)}
	if a.Window > 0 {
		part := float64(a.Context) / float64(a.Window)
		percent := fmt.Sprintf("%d%%", kit.Round(part*100))
		texts, full = []string{texts[0] + " (" + percent + ")", "context " + percent, percent}, part >= nearlyFull
	}
	for _, t := range texts {
		if fits(t) {
			return t, full
		}
	}
	return "", full
}

// lineCard is a whole agent in one line.
func lineCard(a *transcript.Agent, width int, now float64, tick int, opts *Settings) []string {
	colours, _ := opts.typeLook(a.Kind())
	st, sign, colour := a.Status(now), "◌", ansi.Amber
	switch st {
	case "running":
		sign, colour = spin[tick%len(spin)], colours[0]
	case "done":
		sign, colour = "✓", ansi.Green
	}
	if st == "running" && a.Stuck != 0 {
		sign, colour = "✗", ansi.Amber
	}
	if opts.Selected == a.ID {
		sign, colour = "▶", ansi.Ink
	}
	since, action := "", ""
	if a.LastSeen != 0 {
		since = ansi.Ago(now - a.LastSeen)
	}
	title := ansi.Trunc(a.Title(), max(8, min(28, width/2)))
	left := width - ansi.Length(title) - ansi.Length(since) - 6
	if left > 3 {
		action = a.Action()
		if st == "waiting" {
			action = names.WaitingForYou
		}
		action = ansi.Trunc(action, left)
	}
	return []string{ansi.Clip(ansi.Foreground(colour)+sign+" "+ansi.Bold+ansi.Foreground(ansi.Ink)+title+ansi.Reset+"  "+ansi.Foreground(ansi.Muted)+action+
		ansi.Spaces(max(1, left-ansi.Length(action)+2))+ansi.Foreground(ansi.Faint)+since+ansi.Reset, width)}
}

var signOnly = regexp.MustCompile(`\A(?:\x1b\[[0-9;]*m)*.`)

func card(a *transcript.Agent, width int, now float64, tick int, opts *Settings, level int) []string {
	if level == 4 {
		return lineCard(a, width, now, tick, opts)
	}
	colours, label := opts.typeLook(a.Kind())
	accent, st, inner := colours[0], a.Status(now), width-4
	var lines []string
	add := func(l string) { lines = append(lines, l) }
	// header
	badge := ansi.Foreground(ansi.Amber) + "◌ idle" + ansi.Reset
	switch st {
	case "running":
		badge = ansi.Foreground(accent) + spin[tick%len(spin)] + " running" + ansi.Reset
	case "done":
		badge = ansi.Foreground(ansi.Green) + "✓ done" + ansi.Reset
	case "waiting":
		badge = ansi.Foreground(ansi.Amber) + "◌ " + names.WaitingForYou + ansi.Reset
	}
	space := max(14, ansi.VisibleLen(badge)+2)
	if st == "running" && a.Stuck != 0 {
		badge = ansi.Foreground(ansi.Amber) + "✗ stuck" + ansi.Reset
	}
	if inner < 34 { // only its sign
		badge = signOnly.FindString(badge) + ansi.Reset
		space = 3
	}
	title := ansi.Bold + ansi.Foreground(ansi.Ink) + ansi.Trunc(a.Title(), inner-space) + ansi.Reset
	add(title + ansi.Spaces(max(1, inner-ansi.VisibleLen(title)-ansi.VisibleLen(badge))) + badge)
	tier, rare := "", ""
	if opts.Clawd {
		tier = opts.tier(a)
	}
	if tier != "" {
		rare = " ✦ " + tier
	}
	kind, elapsed := ansi.Trunc(label, inner-ansi.Length(rare)), "–"
	if a.Started != 0 {
		until := now
		if st != "running" {
			until = a.LastSeen
		}
		elapsed = ansi.Ago(until - a.Started)
	}
	const dot = "  ·  "
	fits := func(limit int, parts ...string) bool {
		return ansi.Length(kind+rare+dot+strings.Join(parts, dot)) <= limit
	}
	context, full := contextOf(a, func(text string) bool { return fits(inner, elapsed, text) })
	model := strings.ReplaceAll(a.Model, "claude-", "")
	if beside := model + dot + elapsed; model != "" && context != "" && !fits(inner-1, beside, context) {
		if short, _ := contextOf(a, func(text string) bool { return fits(inner-1, beside, text) }); short != "" {
			context = short
		}
	}
	if model != "" && (context == "" && fits(inner-1, model, elapsed) || context != "" && fits(inner-1, model, elapsed, context)) { // on a narrow card, the time matters more than the model
		elapsed = model + dot + elapsed
	}
	sub := ansi.Foreground(accent) + kind
	if tier != "" {
		sub += clawd.Paint(rare, tier, 0, 0, tick)
	}
	sub += ansi.Reset
	if fits(inner, elapsed) {
		sub += ansi.Foreground(ansi.Muted) + dot + elapsed
		if context != "" {
			sub += dot
			if full {
				sub += ansi.Foreground(ansi.Amber)
			}
			sub += context + ansi.Foreground(ansi.Muted)
			elapsed += dot + context
		}
		if calls := fmt.Sprintf("%d tool calls", a.Tools); fits(inner, elapsed, calls) {
			sub += dot + calls
			elapsed += dot + calls
		}
		if written := thousands(a.Written) + " written"; a.Written > 0 && fits(inner, elapsed, written) {
			sub += dot + written
		}
		sub += ansi.Reset
	}
	add(sub)
	if goal := a.Goal(); goal != "" && level < 2 {
		for _, l := range ansi.Wrap(goal, inner, 2-level) {
			add(ansi.Ital + ansi.Foreground(ansi.Muted) + l + ansi.Reset)
		}
	}
	var does *act
	if level < 3 {
		does = opts.act(a, now)
	}
	if level < 2 || level == 2 && opts.Clawd { // a tall image reaches into this line
		add("")
	}
	if level < 3 && (does != nil || opts.Clawd && (st == "running" || st == "waiting")) {
		lines = append(lines, mascot(a, inner, tick, accent, opts, does, now)...)
	}
	if level < 2 {
		// progress
		switch {
		case st == "done":
			add(bar(inner-12, 1, config.Gradient{ansi.Green, ansi.Green}) + ansi.Foreground(ansi.Green) + "  100%" + ansi.Reset)
		case len(a.Todos) > 0:
			part := float64(a.Completed()) / float64(len(a.Todos))
			add(bar(inner-12, part, colours) + ansi.Foreground(ansi.Ink) + fmt.Sprintf("  %3d%%", kit.Round(part*100)) +
				ansi.Foreground(ansi.Muted) + fmt.Sprintf(" %d/%d", a.Completed(), len(a.Todos)) + ansi.Reset)
		case st != "waiting":
			phase := a.Phase(opts.ExtraTests)
			if opts.drawsPixels() {
				phase = a.Scene(opts.ExtraTests)
			}
			add(shimmer(min(inner-12, inner-2-ansi.Length(phase)), colours, tick) + ansi.Foreground(ansi.Muted) + "  " + phase + ansi.Reset)
		}
		// current work
		if cur := a.Current(); cur != "" && st != "done" {
			add(ansi.Foreground(ansi.Ink) + "▸ " + ansi.Trunc(cur, inner-2) + ansi.Reset)
		}
	}
	action, since := a.Action(), ""
	if a.LastSeen != 0 {
		since = ansi.Ago(now-a.LastSeen) + " ago"
	}
	room := inner - 4 - ansi.Length(since)
	add(ansi.Foreground(ansi.Muted) + "  " + ansi.Trunc(action, room) + ansi.Reset +
		ansi.Spaces(max(1, inner-2-min(ansi.Length(action), room)-ansi.Length(since))) + ansi.Foreground(ansi.Faint) + since + ansi.Reset)
	if a.Tests != "" && level < 2 {
		add(ansi.Foreground(ansi.Faint) + "  last tests  " + ansi.Reset + ansi.Foreground(ansi.Muted) + a.Tests + ansi.Reset)
	}
	// to-do list (compact)
	if st != "done" && level == 0 {
		shown, open := 0, len(a.Todos)-a.Completed()
		for _, t := range a.Todos {
			if t.Status == "completed" {
				continue
			}
			sign, colour := ansi.Foreground(ansi.Faint)+"○", ansi.Muted
			if t.Status == "in_progress" {
				sign, colour = ansi.Foreground(accent)+"◉", ansi.Ink
			}
			add("  " + sign + ansi.Reset + " " + ansi.Foreground(colour) + ansi.Trunc(t.Content, inner-6) + ansi.Reset)
			if shown++; shown == 4 {
				if open > shown {
					add(ansi.Foreground(ansi.Faint) + fmt.Sprintf("    +%d more", open-shown) + ansi.Reset)
				}
				break
			}
		}
	}
	// frame
	edge := ansi.Foreground(ansi.Edge)
	if st == "running" {
		edge = ansi.Foreground(accent)
	}
	rule, side, corners := "─", "│", []string{"╭", "╮", "╰", "╯"}
	if opts.Selected == a.ID && !opts.Opened {
		edge, rule, side, corners = ansi.Foreground(ansi.Ink), "━", "┃", []string{"┏", "┓", "┗", "┛"}
	}
	rule = strings.Repeat(rule, max(0, width-2))
	out := []string{edge + corners[0] + rule + corners[1] + ansi.Reset}
	for _, l := range lines {
		l = ansi.Clip(l, inner)
		out = append(out, edge+side+ansi.Reset+" "+l+ansi.Spaces(inner-ansi.VisibleLen(l))+" "+edge+side+ansi.Reset)
	}
	return append(out, edge+corners[2]+rule+corners[3]+ansi.Reset)
}
