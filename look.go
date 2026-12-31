package main

import (
	"math"
	"strconv"
	"strings"
	"time"
)

// Look is what a Clawd looks like. It follows from his agent's type and id, so it never changes.
type Look struct {
	species                 string
	eyes, arms, legs, extra int
	hat, glasses            string // "": none
}

type bySize struct{ small, large string }

func (b bySize) get(size string) string {
	if size == "large" {
		return b.large
	}
	return b.small
}

type named[T any] struct {
	name string
	is   T
}

func find[T any](list []named[T], name string) (zero T) {
	for _, x := range list {
		if x.name == name {
			return x.is
		}
	}
	return zero
}

// heads, by species: around the two eyes ({}); a closed eye is a full block.
var heads = []named[bySize]{
	{"classic", bySize{" █{}█{}█ ", " ▐{}███{}▌ "}},
	{"cat", bySize{" █{}▄{}█ ", " ▐{}▄▄▄{}▌ "}},  // pointed ears
	{"bean", bySize{" ▟{}█{}▙ ", " ▗{}███{}▖ "}}, // a round head
	{"imp", bySize{"▝█{}█{}█▘", "▝█{}███{}█▘"}},  // horns
	{"pup", bySize{"▗█{}█{}█▖", "▗█{}███{}█▖"}},  // floppy ears
	{"bot", bySize{"▐█{}█{}█▌", "▐█{}███{}█▌"}},  // a wide, boxy head
}

// hats are a row above the head, as wide as the head.
var hats = []named[bySize]{
	{"top hat", bySize{"  ▄█▄  ", "  ▄███▄  "}},
	{"bowler", bySize{"  ▟█▙  ", "  ▗▟█▙▖  "}},
	{"cap", bySize{"  ▟█▙▄ ", "  ▟███▙▄ "}},
	{"party", bySize{"   ▲   ", "    ▲    "}},
	{"crown", bySize{"  ▙█▟  ", "  ▙▟█▙▟  "}},
}

// glasses: a lens, and one with the eye closed.
var glasses = []named[[2]string]{{"round", [2]string{"○", "⊖"}}, {"square", [2]string{"□", "⊟"}}, {"shades", [2]string{"▁", "▁"}}}

var (
	eyesSmall = [][2]string{{"▜", "▛"}, {"▛", "▜"}, {"▀", "▀"}, {"▜", "▜"}} // the first is the original Clawd's
	eyesLarge = [][2]string{{"▛", "▜"}, {"▜", "▛"}, {"▀", "▀"}, {"▜", "▜"}}
	arms      = [][2]string{{"▝", "▘"}, {"▗", "▖"}, {"▝", "▖"}}               // up, down, waving
	shoulders = map[string]string{"▝": "▝▜", "▗": "▗▟", "▘": "▛▘", "▖": "▙▖"} // an arm and its shoulder, when large
	legsSmall = [][2]string{{"▛▛▀▜▜", "▜▜▀▛▛"}, {"▛▀▀▀▜", "▜▀▀▀▛"}, {"▛▀▛▀▜", "▜▀▜▀▛"}}
	legsLarge = [][2]string{{"  ▘▘ ▝▝  ", "  ▝▘ ▘▝  "}, {"  ▘   ▝  ", "  ▝   ▘  "}, {"  ▘ ▘ ▝  ", "  ▝ ▝ ▘  "}}
	extras    = []string{"", "▪", "╿", "⚑"} // carried beside him: nothing, a bag, a cane, a flag
)

func lookOf(kind, id string) Look {
	some := func(what string, n uint64) uint64 { // one agent in three gets one
		d := digest(what, id)
		if d%3 != 0 {
			return n
		}
		return d / 3 % n
	}
	at := func(what string, n int) int { return int(digest(what, id) % uint64(n)) }
	l := Look{ // species76: a salt that gives the common agent types a species each
		species: pick(heads, "species76", kind).name,
		eyes:    at("eyes", len(eyesSmall)), arms: at("arms", len(arms)), legs: at("legs", len(legsSmall)), extra: at("extra", len(extras)),
	}
	if n := some("hat", uint64(len(hats))); n < uint64(len(hats)) {
		l.hat = hats[n].name
	}
	if n := some("glasses", uint64(len(glasses))); n < uint64(len(glasses)) {
		l.glasses = glasses[n].name
	}
	return l
}

var looks = newCache[[2]string, Look](4096)

// look is a variable so that tests can dress him.
var look = func(kind, id string) Look {
	return looks.get([2]string{kind, id}, func() Look { return lookOf(kind, id) })
}

// textSprite is his head, blinking head, the row between head and feet when large, and two leg frames.
func textSprite(his Look, size string) (hd, blink string, middle []string, legs [2]string) {
	left, right := arms[his.arms][0], arms[his.arms][1]
	eyes := eyesSmall[his.eyes]
	if size == "large" {
		middle, legs, eyes = []string{shoulders[left] + "█████" + shoulders[right]}, legsLarge[his.legs], eyesLarge[his.eyes]
	} else { // no middle row: the arms are beside the legs
		for i, l := range legsSmall[his.legs] {
			legs[i] = left + l + right
		}
	}
	closed := "█"
	if his.glasses != "" { // they stay on when he blinks
		g := find(glasses, his.glasses)
		eyes, closed = [2]string{g[0], g[0]}, g[1]
	}
	shape := find(heads, his.species).get(size)
	fill := func(l, r string) string { return strings.Replace(strings.Replace(shape, "{}", l, 1), "{}", r, 1) }
	return fill(eyes[0], eyes[1]), fill(closed, closed), middle, legs
}

// ---------- rare ones ----------

var tiers = []string{"shiny", "cosmic", "ghost"}

// rarity is the agent's rare tier, or "".
var rarity = func(id string, rate float64) string {
	if float64(digest("rare", id))/(1<<64) >= rate {
		return ""
	}
	switch roll := digest("tier", id) % 10; {
	case roll == 0:
		return "ghost"
	case roll <= 2:
		return "cosmic"
	}
	return "shiny"
}

func (o *Options) tier(a *Agent) string { return or(o.forceRare, rarity(a.id, o.rareRate)) }

func rareColour(tier string, col, row, tick int) RGB {
	t := float64(tick)
	switch tier {
	case "shiny": // gold, with a gleam that sweeps across
		gleam := math.Max(0, 1-math.Abs(float64(col+row)-pmod(t*0.4+4, 24))/4)
		return lerp(lerp(RGB{196, 138, 30}, RGB{240, 196, 84}, float64(col)/10), RGB{255, 250, 220}, gleam)
	case "cosmic":
		return hsl(float64(col*16+row*24+tick*3), 0.85, 0.7)
	}
	strength := 0.55 + 0.25*math.Sin(t/9) // ghost
	if tick%70 > 62 {                     // almost gone for a moment
		strength = 0.12
	}
	return lerp(RGB{38, 40, 46}, RGB{170, 184, 204}, strength)
}

// paint writes a text in a rare tier's colours; col is its place in the sprite, so that the colours walk along.
func paint(text, tier string, col, row, tick int) string {
	var out strings.Builder
	i := 0
	for _, c := range text {
		if c != ' ' {
			out.WriteString(fg(rareColour(tier, col+i, row, tick)))
		}
		out.WriteRune(c)
		i++
	}
	return out.String()
}

// sparkle is what twinkles at an empty place around a cosmic Clawd, mostly nothing.
func sparkle(col, row, tick int) string {
	n := int(digest("sparkle", strconv.Itoa(col), strconv.Itoa(row), strconv.Itoa(tick/6)) % 48)
	if n >= 3 {
		return " "
	}
	return fg(hsl(float64(n*97+tick*3), 0.6, 0.85)) + []string{"✦", "✧", "·"}[n]
}

// ---------- moments and seasons ----------

const (
	tiredAfter  = 3600 // seconds of work
	fastAfter   = 30   // seconds of one test run, then the treadmill runs twice as fast
	momentEvery = 24   // loops, on average: about 90 seconds
)

var moments = []string{"hop", "sneeze", "glance"}

// moment is something small that happens to him now and then, for one loop.
var moment = func(id string, loop int) string {
	n := digest("moment", id, strconv.Itoa(loop))
	if n%momentEvery != 0 {
		return ""
	}
	return moments[n/momentEvery%uint64(len(moments))]
}

// seasonHat is what those with a hat wear instead at this time of the year, or "".
func seasonHat(now float64) string {
	_, month, day := time.UnixMicro(int64(now * 1e6)).Date()
	switch {
	case month == time.October && day >= 24:
		return "witch"
	case month == time.December && day <= 26:
		return "santa"
	case month == time.December && day == 31, month == time.January && day == 1:
		return "party"
	}
	return ""
}
