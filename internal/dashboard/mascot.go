package dashboard

import (
	"cmp"
	"math"
	"strings"

	"github.com/RenTheProgrammer/shellevision/internal/ansi"
	"github.com/RenTheProgrammer/shellevision/internal/clawd"
	"github.com/RenTheProgrammer/shellevision/internal/kit"
	names "github.com/RenTheProgrammer/shellevision/internal/phase"
	"github.com/RenTheProgrammer/shellevision/internal/transcript"
)

var (
	snippets = map[string]string{"writing code": "return sweep(dust)", "writing tests": "assert it_works()"}
	thoughts = []string{"·", "· ∘", "· ∘ ○", ""}
)

// mascot is Clawd, the Claude Code mascot, acting out the agent's phase: two lines, or three when large, and one more
// with a hat. does: what an image shows instead of the phase, from Sprites.act.
func mascot(a *transcript.Agent, width, tick int, accent ansi.RGB, opts *Settings, does *act, now float64) []string {
	var sprites *Sprites
	if opts.drawsPixels() {
		sprites = opts.Sprites
	}
	step, phase, tier, mood, k := tick/3, a.Phase(opts.ExtraTests), opts.tier(a), "", -1
	if sprites != nil {
		phase = a.Scene(opts.ExtraTests)
		if does != nil {
			phase, k = does.scene, does.k
		} else {
			pace := 1.0
			if phase == "running tests" && a.LastSeen != 0 && now-a.LastSeen > clawd.FastAfter {
				pace = 2
			}
			if phase == names.NeedsAnswer && a.LastSeen != 0 && now-a.LastSeen > clawd.UrgentAfter {
				phase = names.StillNeedsAnswer
			}
			mood, k = sprites.mood(a, now, pace)
			if phase == "working" && sprites.otherJob(a) {
				phase = "plumbing"
			}
		}
	}
	his := clawd.LookFor(a.Kind(), a.ID)
	if !opts.Accessories {
		his.Hat, his.Glasses = "", ""
	} else if sprites != nil && his.Hat != "" {
		his.Hat = cmp.Or(clawd.SeasonHat(now), his.Hat)
	}
	open, blink, middle, legs := clawd.TextSprite(his, opts.ClawdSize)
	if sprites != nil { // text only leaves room for the image
		open = ansi.Spaces(sprites.room(opts.ClawdSize, phase))
	}
	x, right, between := 0, true, 0.0
	if clawd.Walks(phase) || phase == "working" && sprites == nil {
		track := max(1, min(width-ansi.Length(open)-3, 24))
		if sprites != nil { // by the pixel, so between two columns too
			p := kit.FloatMod(sprites.Clock/3, float64(2*track))
			right = p < float64(track)
			if !right {
				p = float64(2*track) - p
			}
			x, between = int(math.Floor(p)), p-math.Floor(p)
		} else {
			x = step % (2 * track)
			right = x < track
			if !right {
				x = 2*track - x
			}
		}
	}
	still := kit.Among(phase, "running tests", "checking", names.WaitingForYou, names.WaitingForAgents)
	parts := append([]string{open}, middle...)
	if step%20 == 19 {
		parts[0] = blink
	}
	parts = append(parts, legs[kit.Btoi(!still && step%2 == 1)])
	if sprites != nil {
		for i := range parts {
			parts[i] = open
		}
	}
	rows := len(parts)
	left, side := make([]string, rows), make([]string, rows) // column 0 is kept free for a prop on his left
	for i := range left {
		left[i] = " "
	}
	switch {
	case sprites != nil: // the image shows it all
	case phase == "reading":
		if right {
			side[0] = ansi.Foreground(accent) + "⌕"
		} else {
			left[0] = ansi.Foreground(accent) + "⌕"
		}
	case snippets[phase] != "":
		text, cursor := snippets[phase], " "
		if step%2 == 0 {
			cursor = "▌"
		}
		side[1] = " " + ansi.Foreground(accent) + ansi.Head(text, step%(len(text)+8)) + cursor
	case phase == "running tests":
		for row := range rows { // each mark rises one row per step, then stays away for one
			var marks [3]string
			for i := range marks {
				marks[i] = " "
				if (step+i)%(rows+1) == rows-1-row {
					marks[i] = "✓"
				}
			}
			side[row] = "  " + ansi.Foreground(ansi.Green) + strings.Join(marks[:], " ")
		}
	case kit.Among(phase, "checking", names.WaitingForYou, names.WaitingForAgents):
		side[0] = " " + ansi.Foreground(ansi.Muted) + thoughts[step%len(thoughts)]
	}
	if extra := clawd.Extras[his.Extra]; extra != "" && sprites == nil && width >= ansi.Length(open)+23 { // room for it next to the longest snippet
		for row := range rows {
			switch {
			case row == 1 && tier != "":
				side[row] = clawd.Paint(extra, tier, ansi.Length(open), row, tick) + side[row]
			case row == 1:
				side[row] = ansi.Foreground(accent) + extra + side[row]
			case side[row] != "":
				side[row] = " " + side[row]
			}
		}
	}
	body := accent
	if opts.ClawdColor != nil {
		body = *opts.ClawdColor
	}
	drawn := make([]string, rows)
	for row, part := range parts {
		if tier != "" {
			drawn[row] = clawd.Paint(part, tier, 0, row, tick)
		} else {
			drawn[row] = ansi.Foreground(body) + part
		}
	}
	top := 0
	if his.Hat != "" { // row -1, so that the rows below look the same as without it
		top = -1
		hat := open
		if sprites == nil {
			hat = clawd.Find(clawd.Hats, his.Hat).Get(opts.ClawdSize)
		}
		painted := ansi.Foreground(accent) + hat
		if tier != "" {
			painted = clawd.Paint(hat, tier, 0, top, tick)
		}
		parts, drawn = append([]string{hat}, parts...), append([]string{painted}, drawn...)
		left, side = append([]string{" "}, left...), append([]string{""}, side...)
	}
	if sprites != nil {
		drawn[0] = sprites.place(a.ID, clawd.Pose{His: his, Tier: tier, K: k, Mode: phase, Body: body, Accent: accent, Mood: mood}, right, between, len(parts), opts.ClawdSize) + drawn[0]
	} else if tier == "cosmic" { // only empty places twinkle, so nothing moves
		for i, part := range parts {
			row := top + i
			if part[0] == ' ' {
				drawn[i] = clawd.Sparkle(0, row, tick) + drawn[i][1:]
			}
			if part[len(part)-1] == ' ' {
				drawn[i] = drawn[i][:len(drawn[i])-1] + clawd.Sparkle(ansi.Length(part), row, tick)
			}
			if left[i] == " " {
				left[i] = clawd.Sparkle(-1, row, tick)
			}
			if side[i] == "" {
				side[i] = clawd.Sparkle(ansi.Length(part)+1, row, tick)
			}
		}
	}
	for i := range drawn {
		drawn[i] = ansi.Clip(ansi.Spaces(x)+left[i]+drawn[i]+side[i]+ansi.Reset, width)
	}
	return drawn
}
