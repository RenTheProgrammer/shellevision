package main

import (
	"cmp"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

var (
	spin        = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	eighths     = []string{" ", "▏", "▎", "▍", "▌", "▋", "▊", "▉"}
	typeColours = map[string]gradient{ // start, end; other types get theirs from their name
		"backend-developer":  {{52, 211, 190}, {59, 130, 246}},
		"frontend-developer": {{192, 132, 252}, {244, 114, 182}},
		"agent":              {{148, 163, 184}, {203, 213, 225}},
	}
)

func nameGradient(kind string) gradient {
	n := digest("colour2773", kind) // a salt that keeps the common agent types apart
	hue, saturation, lightness := float64(n%360), 0.65+float64(n/360%4)*0.07, 0.66+float64(n/1440%3)*0.04
	return gradient{hsl(hue, saturation, lightness), hsl(hue+35, saturation, lightness)}
}

// typeLook is an agent type's gradient and display name.
func (o *Options) typeLook(kind string) (gradient, string) {
	conf := o.types[kind]
	colours, ok := typeColours[kind]
	if conf.colors != nil {
		colours = *conf.colors
	} else if !ok {
		colours = nameGradient(kind)
	}
	return colours, or(conf.label, kind)
}

func bar(width int, part float64, g gradient) string {
	var out strings.Builder
	full := part * float64(width)
	for i := range width {
		c := lerp(g[0], g[1], float64(i)/float64(max(1, width-1)))
		if i < int(full) {
			out.WriteString(fg(c) + "█")
			continue
		}
		if i == int(full) && part < 1 {
			if e := eighths[int((full-float64(int(full)))*8)]; e != " " {
				out.WriteString(fg(c) + bg(edgeC) + e + reset)
				continue
			}
		}
		out.WriteString(fg(edgeC) + "█")
	}
	return out.String() + reset
}

func shimmer(width int, g gradient, tick int) string {
	var out strings.Builder
	centre := pmod(float64(tick)*0.9, float64(width+16)) - 8
	for i := range width {
		glow := max(0.0, 1-abs(float64(i)-centre)/7)
		c := lerp(edgeC, lerp(g[0], g[1], float64(i)/float64(max(1, width-1))), 0.25+0.75*glow)
		if glow > 0.15 {
			out.WriteString(fg(c) + "█")
		} else {
			out.WriteString(fg(c) + "▬")
		}
	}
	return out.String() + reset
}

func abs(x float64) float64 { return max(x, -x) }

// How much a card tells, by level: when not all cards fit in the pane, all of them get shorter.
// 0: everything; 1: one line of the goal, no to-do list; 2: only who, Clawd and the current action; 3: without Clawd;
// 4: one line without a frame. layouts are tried in this order: the level, and the fewest columns for a card when
// several stand side by side.
var layouts = [][2]int{{0, 54}, {0, 44}, {1, 54}, {1, 44}, {2, 44}, {2, 36}, {3, 36}, {4, 60}}

// lineCard is a whole agent in one line.
func lineCard(a *Agent, width int, now float64, tick int, opts *Options) []string {
	colours, _ := opts.typeLook(a.kind())
	st, sign, colour := a.status(now), "◌", amber
	switch st {
	case "running":
		sign, colour = spin[tick%len(spin)], colours[0]
	case "done":
		sign, colour = "✓", green
	}
	since, action := "", ""
	if a.lastTS != 0 {
		since = ago(now - a.lastTS)
	}
	title := trunc(a.title(), max(8, min(28, width/2)))
	left := width - length(title) - length(since) - 6
	if left > 3 {
		action = a.action()
		if st == "waiting" {
			action = waitingForYou
		}
		action = trunc(action, left)
	}
	return []string{clip(fg(colour)+sign+" "+bold+fg(ink)+title+reset+"  "+fg(muted)+action+
		spaces(max(1, left-length(action)+2))+fg(faint)+since+reset, width)}
}

var signOnly = regexp.MustCompile(`\A(?:\x1b\[[0-9;]*m)*.`)

func card(a *Agent, width int, now float64, tick int, opts *Options, level int) []string {
	if level == 4 {
		return lineCard(a, width, now, tick, opts)
	}
	colours, label := opts.typeLook(a.kind())
	accent, st, inner := colours[0], a.status(now), width-4
	var lines []string
	add := func(l string) { lines = append(lines, l) }
	// header
	badge := fg(amber) + "◌ idle" + reset
	switch st {
	case "running":
		badge = fg(accent) + spin[tick%len(spin)] + " running" + reset
	case "done":
		badge = fg(green) + "✓ done" + reset
	case "waiting":
		badge = fg(amber) + "◌ " + waitingForYou + reset
	}
	space := max(14, visLen(badge)+2)
	if inner < 34 { // only its sign
		badge = signOnly.FindString(badge) + reset
		space = 3
	}
	title := bold + fg(ink) + trunc(a.title(), inner-space) + reset
	add(title + spaces(max(1, inner-visLen(title)-visLen(badge))) + badge)
	tier, rare := "", ""
	if opts.clawd {
		tier = opts.tier(a)
	}
	if tier != "" {
		rare = " ✦ " + tier
	}
	kind, elapsed := trunc(label, inner-length(rare)), "–"
	if a.started != 0 {
		until := now
		if st != "running" {
			until = a.lastTS
		}
		elapsed = ago(until - a.started)
	}
	const dot = "  ·  "
	fits := func(limit int, parts ...string) bool { return length(kind+rare+dot+strings.Join(parts, dot)) <= limit }
	model := strings.ReplaceAll(a.model, "claude-", "")
	if model != "" && fits(inner-1, model, elapsed) { // on a narrow card, the time matters more than the model
		elapsed = model + dot + elapsed
	}
	sub := fg(accent) + kind
	if tier != "" {
		sub += paint(rare, tier, 0, 0, tick)
	}
	sub += reset
	if fits(inner, elapsed) {
		sub += fg(muted) + dot + elapsed
		if calls := fmt.Sprintf("%d tool calls", a.tools); fits(inner, elapsed, calls) {
			sub += dot + calls
		}
		sub += reset
	}
	add(sub)
	if goal := a.goal(); goal != "" && level < 2 {
		for _, l := range wrap(goal, inner, 2-level) {
			add(ital + fg(muted) + l + reset)
		}
	}
	var does *act
	if level < 3 {
		does = opts.act(a, now)
	}
	if level < 2 || level == 2 && opts.clawd { // a tall image reaches into this line
		add("")
	}
	if level < 3 && (does != nil || opts.clawd && (st == "running" || st == "waiting")) {
		lines = append(lines, clawd(a, inner, tick, accent, opts, does, now)...)
	}
	if level < 2 {
		// progress
		switch {
		case st == "done":
			add(bar(inner-12, 1, gradient{green, green}) + fg(green) + "  100%" + reset)
		case len(a.todos) > 0:
			part := float64(a.completed()) / float64(len(a.todos))
			add(bar(inner-12, part, colours) + fg(ink) + fmt.Sprintf("  %3d%%", round(part*100)) +
				fg(muted) + fmt.Sprintf(" %d/%d", a.completed(), len(a.todos)) + reset)
		case st != "waiting":
			phase := a.phase(opts.extraTests)
			if opts.drawsPixels() {
				phase = a.scene(opts.extraTests)
			}
			add(shimmer(min(inner-12, inner-2-length(phase)), colours, tick) + fg(muted) + "  " + phase + reset)
		}
		// current work
		if cur := a.current(); cur != "" && st != "done" {
			add(fg(ink) + "▸ " + trunc(cur, inner-2) + reset)
		}
	}
	action, since := a.action(), ""
	if a.lastTS != 0 {
		since = ago(now-a.lastTS) + " ago"
	}
	room := inner - 4 - length(since)
	add(fg(muted) + "  " + trunc(action, room) + reset +
		spaces(max(1, inner-2-min(length(action), room)-length(since))) + fg(faint) + since + reset)
	if a.tests != "" && level < 2 {
		add(fg(faint) + "  last tests  " + reset + fg(muted) + a.tests + reset)
	}
	// to-do list (compact)
	if st != "done" && level == 0 {
		shown, open := 0, len(a.todos)-a.completed()
		for _, t := range a.todos {
			if t.status == "completed" {
				continue
			}
			sign, colour := fg(faint)+"○", muted
			if t.status == "in_progress" {
				sign, colour = fg(accent)+"◉", ink
			}
			add("  " + sign + reset + " " + fg(colour) + trunc(t.content, inner-6) + reset)
			if shown++; shown == 4 {
				if open > shown {
					add(fg(faint) + fmt.Sprintf("    +%d more", open-shown) + reset)
				}
				break
			}
		}
	}
	// frame
	edge := fg(edgeC)
	if st == "running" {
		edge = fg(accent)
	}
	rule := strings.Repeat("─", max(0, width-2))
	out := []string{edge + "╭" + rule + "╮" + reset}
	for _, l := range lines {
		l = clip(l, inner)
		out = append(out, edge+"│"+reset+" "+l+spaces(inner-visLen(l))+" "+edge+"│"+reset)
	}
	return append(out, edge+"╰"+rule+"╯"+reset)
}

// longest is the first text that fits, or "".
func longest(room int, texts ...string) string {
	for _, t := range texts {
		if length(t) <= room {
			return t
		}
	}
	return ""
}

// header: short: one line, for a low pane.
func header(width int, agents []*Agent, now float64, big bool, opts *Options, project string, short bool) []string {
	const title = "Agents"
	running := 0
	for _, a := range agents {
		running += b2i(a.status(now) == "running")
	}
	counted := fmt.Sprintf("%d running · %d hidden", running, len(agents)-running)
	keys := "a: show all  ·  q to quit"
	if opts.showAll {
		counted = fmt.Sprintf("%d running · %d shown", running, len(agents))
		keys = "a: running only  ·  q to quit"
	}
	full := counted
	if project != "" {
		full = filepath.Base(project) + " · " + counted
	}
	clock := time.UnixMicro(int64(now * 1e6)).Format("15:04:05")
	big = big && !short && 1+2*len(title)+3+length(counted) <= width
	stats := longest(width-1-len(title)*(1+b2i(big))-3, full, counted, fmt.Sprintf("%d running", running))
	line := " " + bold + fg(ink) + title + reset + fg(muted) + "   " + stats + reset
	if short {
		left := width - 1 - len(title) - 3 - length(stats) - 3
		if left > 0 {
			line += "   "
		}
		return []string{line + fg(faint) + longest(left, clock+"  ·  "+keys, keys, clock) + reset}
	}
	lines := []string{line}
	if big { // kitty text sizing protocol (OSC 66): double-size text spanning two rows
		lines = []string{" \x1b]66;s=2;" + title + "\x07" + fg(muted) + "   " + stats + reset, ""}
	}
	bottom := longest(width-1, clock+"  ·  "+keys, keys, clock)
	if note := opts.newer + " is out"; opts.newer != "" && length(bottom)+5+length(note) < width {
		bottom += "  ·  " + fg(amber) + note
	}
	return append(lines, " "+fg(faint)+bottom+reset, "")
}

// layout puts the cards side by side where the pane is wide, and as long as fits: the first level at which all are visible.
func layout(cards []*Agent, width, height int, now float64, tick int, opts *Options) []string {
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
		if fits = tall-b2i(level < 2) <= height; fits {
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
			line.WriteString(" " + cell + spaces(wide-visLen(cell)))
		}
		if empty {
			out = append(out, "")
		} else {
			out = append(out, line.String())
		}
	}
	if hidden > 0 {
		out = append(out, fg(faint)+clip(fmt.Sprintf("  … %d more (make the pane larger)", hidden), width)+reset)
	}
	return out
}

// view is what the pane shows.
type view struct {
	agents, sessions []*Agent // the main sessions go on top
	project          string
	note             string // shown instead of any agent, e.g. when the followed window has no Claude session
	big              bool
	opts             *Options
}

func (v view) frame(width, height, tick int) []string {
	now, opts := now(), v.opts
	agents, sessions := v.agents, slices.Clone(v.sessions)
	if v.note != "" {
		agents, sessions = nil, nil
	}
	for _, s := range sessions {
		s.helpers = slices.ContainsFunc(agents, func(a *Agent) bool {
			return a.status(now) == "running" && strings.Contains(a.path, "/"+s.id+"/")
		})
	}
	slices.SortStableFunc(sessions, func(a, b *Agent) int {
		return cmp.Or(cmp.Compare(b2i(a.status(now) != "running"), b2i(b.status(now) != "running")), cmp.Compare(b.lastTS, a.lastTS))
	})
	type place struct {
		*Agent
		group int
		by    float64
	}
	var visible []place
	for _, a := range agents {
		st := a.status(now)
		p := place{a, map[string]int{"running": 0, "idle": 1, "done": 2}[st], -a.lastTS}
		if st == "running" { // those at work keep their places, and new ones join at the end
			if p.by = a.started; a.started == 0 {
				p.by = now
			}
		}
		waves := st == "done" && opts.act(a, now) != nil // who has just finished stays until he has waved
		if waves {
			p.group = 0
		}
		if opts.showAll || st == "running" || waves {
			visible = append(visible, p)
		}
	}
	slices.SortStableFunc(visible, func(a, b place) int {
		return cmp.Or(cmp.Compare(a.group, b.group), cmp.Compare(a.by, b.by), cmp.Compare(a.id, b.id))
	})
	cards := sessions
	for _, p := range visible {
		cards = append(cards, p.Agent)
	}
	if opts.drawsPixels() {
		opts.sprites.meet(cards, now)
	}
	out := header(width, agents, now, v.big, opts, v.project, height < 24)
	var below []string
	if len(visible) == 0 {
		text := v.note
		if text == "" && opts.showAll {
			text = "No subagents in this project recently."
		} else if text == "" {
			how := "press a"
			if opts.once {
				how = "use --done"
			}
			text = fmt.Sprintf("No agents running · %s to see the last %.6g h", how, opts.hours)
		}
		for _, l := range wrap(text, width-2, 2) {
			below = append(below, fg(muted)+"  "+l+reset)
		}
	}
	out = append(out, layout(cards, width, height-len(out)-len(below), now, tick, opts)...)
	out = append(out, below...)
	return out[:min(len(out), height)]
}
