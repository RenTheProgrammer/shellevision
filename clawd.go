package main

import (
	"math"
	"strings"
)

var (
	snippets = map[string]string{"writing code": "return sweep(dust)", "writing tests": "assert it_works()"}
	thoughts = []string{"·", "· ∘", "· ∘ ○", ""}
)

// clawd is Clawd, the Claude Code mascot, acting out the agent's phase: two lines, or three when large, and one more
// with a hat. does: what an image shows instead of the phase, from Sprites.act.
func clawd(a *Agent, width, tick int, accent RGB, opts *Options, does *act, now float64) []string {
	var sprites *Sprites
	if opts.drawsPixels() {
		sprites = opts.sprites
	}
	step, phase, tier, mood, k := tick/3, a.phase(opts.extraTests), opts.tier(a), "", -1
	if sprites != nil {
		phase = a.scene(opts.extraTests)
		if does != nil {
			phase, k = does.scene, does.k
		} else {
			pace := 1.0
			if phase == "running tests" && a.lastTS != 0 && now-a.lastTS > fastAfter {
				pace = 2
			}
			mood, k = sprites.mood(a, now, pace)
			if phase == "working" && sprites.otherJob(a) {
				phase = "plumbing"
			}
		}
	}
	his := look(a.kind(), a.id)
	if !opts.accessories {
		his.hat, his.glasses = "", ""
	} else if sprites != nil && his.hat != "" {
		his.hat = or(seasonHat(now), his.hat)
	}
	open, blink, middle, legs := textSprite(his, opts.clawdSize)
	if sprites != nil { // text only leaves room for the image
		open = spaces(sprites.room(opts.clawdSize, phase))
	}
	x, right, between := 0, true, 0.0
	if walks(phase) || phase == "working" && sprites == nil {
		track := max(1, min(width-length(open)-3, 24))
		if sprites != nil { // by the pixel, so between two columns too
			p := pmod(sprites.clock/3, float64(2*track))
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
	still := among(phase, "running tests", "checking", waitingForYou, waitingForAgents)
	parts := append([]string{open}, middle...)
	if step%20 == 19 {
		parts[0] = blink
	}
	parts = append(parts, legs[b2i(!still && step%2 == 1)])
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
			side[0] = fg(accent) + "⌕"
		} else {
			left[0] = fg(accent) + "⌕"
		}
	case snippets[phase] != "":
		text, cursor := snippets[phase], " "
		if step%2 == 0 {
			cursor = "▌"
		}
		side[1] = " " + fg(accent) + head(text, step%(len(text)+8)) + cursor
	case phase == "running tests":
		for row := range rows { // each mark rises one row per step, then stays away for one
			var marks [3]string
			for i := range marks {
				marks[i] = " "
				if (step+i)%(rows+1) == rows-1-row {
					marks[i] = "✓"
				}
			}
			side[row] = "  " + fg(green) + strings.Join(marks[:], " ")
		}
	case among(phase, "checking", waitingForYou, waitingForAgents):
		side[0] = " " + fg(muted) + thoughts[step%len(thoughts)]
	}
	if extra := extras[his.extra]; extra != "" && sprites == nil && width >= length(open)+23 { // room for it next to the longest snippet
		for row := range rows {
			switch {
			case row == 1 && tier != "":
				side[row] = paint(extra, tier, length(open), row, tick) + side[row]
			case row == 1:
				side[row] = fg(accent) + extra + side[row]
			case side[row] != "":
				side[row] = " " + side[row]
			}
		}
	}
	body := accent
	if opts.clawdColor != nil {
		body = *opts.clawdColor
	}
	drawn := make([]string, rows)
	for row, part := range parts {
		if tier != "" {
			drawn[row] = paint(part, tier, 0, row, tick)
		} else {
			drawn[row] = fg(body) + part
		}
	}
	top := 0
	if his.hat != "" { // row -1, so that the rows below look the same as without it
		top = -1
		hat := open
		if sprites == nil {
			hat = find(hats, his.hat).get(opts.clawdSize)
		}
		painted := fg(accent) + hat
		if tier != "" {
			painted = paint(hat, tier, 0, top, tick)
		}
		parts, drawn = append([]string{hat}, parts...), append([]string{painted}, drawn...)
		left, side = append([]string{" "}, left...), append([]string{""}, side...)
	}
	if sprites != nil {
		drawn[0] = sprites.place(a.id, pose{his, tier, k, phase, body, accent, mood}, right, between, len(parts), opts.clawdSize) + drawn[0]
	} else if tier == "cosmic" { // only empty places twinkle, so nothing moves
		for i, part := range parts {
			row := top + i
			if part[0] == ' ' {
				drawn[i] = sparkle(0, row, tick) + drawn[i][1:]
			}
			if part[len(part)-1] == ' ' {
				drawn[i] = drawn[i][:len(drawn[i])-1] + sparkle(length(part), row, tick)
			}
			if left[i] == " " {
				left[i] = sparkle(-1, row, tick)
			}
			if side[i] == "" {
				side[i] = sparkle(length(part)+1, row, tick)
			}
		}
	}
	for i := range drawn {
		drawn[i] = clip(spaces(x)+left[i]+drawn[i]+side[i]+reset, width)
	}
	return drawn
}
