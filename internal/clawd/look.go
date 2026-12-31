package clawd

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/RenTheProgrammer/shellevision/internal/ansi"
	"github.com/RenTheProgrammer/shellevision/internal/kit"
)

type namedColour struct {
	Name string
	ansi.RGB
}

// Colours are the names a colour can be given by.
var Colours = []namedColour{
	{"orange", ansi.Orange}, {"coral", ansi.RGB{255, 127, 107}}, {"pink", ansi.RGB{244, 143, 177}}, {"purple", ansi.RGB{183, 148, 246}},
	{"blue", ansi.RGB{108, 176, 255}}, {"teal", ansi.RGB{79, 209, 197}}, {"green", ansi.RGB{125, 216, 125}}, {"yellow", ansi.RGB{242, 204, 96}},
	{"white", ansi.RGB{240, 238, 230}},
}

// Look is what a Clawd looks like. It follows from his agent's type and id, so it never changes.
type Look struct {
	Species                 string
	eyes, arms, legs, Extra int
	Hat, Glasses            string // "": none
}

type bySize struct{ small, large string }

// Get is the text for a size, small or large.
func (b bySize) Get(size string) string {
	if size == "large" {
		return b.large
	}
	return b.small
}

type named[T any] struct {
	name string
	is   T
}

// Find gives what a list has under a name.
func Find[T any](list []named[T], name string) (zero T) {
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

// Hats are a row above the head, as wide as the head.
var Hats = []named[bySize]{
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
	Extras    = []string{"", "▪", "╿", "⚑"} // carried beside him: nothing, a bag, a cane, a flag
)

func lookOf(kind, id string) Look {
	some := func(what string, n uint64) uint64 { // one agent in three gets one
		d := kit.Digest(what, id)
		if d%3 != 0 {
			return n
		}
		return d / 3 % n
	}
	at := func(what string, n int) int { return int(kit.Digest(what, id) % uint64(n)) }
	l := Look{ // species76: a salt that gives the common agent types a species each
		Species: kit.Pick(heads, "species76", kind).name,
		eyes:    at("eyes", len(eyesSmall)), arms: at("arms", len(arms)), legs: at("legs", len(legsSmall)), Extra: at("extra", len(Extras)),
	}
	if n := some("hat", uint64(len(Hats))); n < uint64(len(Hats)) {
		l.Hat = Hats[n].name
	}
	if n := some("glasses", uint64(len(glasses))); n < uint64(len(glasses)) {
		l.Glasses = glasses[n].name
	}
	return l
}

var looks = kit.NewCache[[2]string, Look](4096)

// LookFor is a variable so that tests can dress him.
var LookFor = func(kind, id string) Look {
	return looks.Get([2]string{kind, id}, func() Look { return lookOf(kind, id) })
}

// TextSprite is his head, blinking head, the row between head and feet when large, and two leg frames.
func TextSprite(his Look, size string) (hd, blink string, middle []string, legs [2]string) {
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
	if his.Glasses != "" { // they stay on when he blinks
		g := Find(glasses, his.Glasses)
		eyes, closed = [2]string{g[0], g[0]}, g[1]
	}
	shape := Find(heads, his.Species).Get(size)
	fill := func(l, r string) string { return strings.Replace(strings.Replace(shape, "{}", l, 1), "{}", r, 1) }
	return fill(eyes[0], eyes[1]), fill(closed, closed), middle, legs
}

// ---------- rare ones ----------

// Tiers are the rare kinds.
var Tiers = []string{"shiny", "cosmic", "ghost"}

// Rarity is the agent's rare tier, or "".
var Rarity = func(id string, rate float64) string {
	if float64(kit.Digest("rare", id))/(1<<64) >= rate {
		return ""
	}
	switch roll := kit.Digest("tier", id) % 10; {
	case roll == 0:
		return "ghost"
	case roll <= 2:
		return "cosmic"
	}
	return "shiny"
}

func rareColour(tier string, col, row, tick int) ansi.RGB {
	t := float64(tick)
	switch tier {
	case "shiny": // gold, with a gleam that sweeps across
		gleam := math.Max(0, 1-math.Abs(float64(col+row)-kit.FloatMod(t*0.4+4, 24))/4)
		return ansi.Lerp(ansi.Lerp(ansi.RGB{196, 138, 30}, ansi.RGB{240, 196, 84}, float64(col)/10), ansi.RGB{255, 250, 220}, gleam)
	case "cosmic":
		return ansi.Hsl(float64(col*16+row*24+tick*3), 0.85, 0.7)
	}
	strength := 0.55 + 0.25*math.Sin(t/9) // ghost
	if tick%70 > 62 {                     // almost gone for a moment
		strength = 0.12
	}
	return ansi.Lerp(ansi.RGB{38, 40, 46}, ansi.RGB{170, 184, 204}, strength)
}

// Paint writes a text in a rare tier's colours; col is its place in the sprite, so that the colours walk along.
func Paint(text, tier string, col, row, tick int) string {
	var out strings.Builder
	i := 0
	for _, c := range text {
		if c != ' ' {
			out.WriteString(ansi.Foreground(rareColour(tier, col+i, row, tick)))
		}
		out.WriteRune(c)
		i++
	}
	return out.String()
}

// Sparkle is what twinkles at an empty place around a cosmic Clawd, mostly nothing.
func Sparkle(col, row, tick int) string {
	n := int(kit.Digest("sparkle", strconv.Itoa(col), strconv.Itoa(row), strconv.Itoa(tick/6)) % 48)
	if n >= 3 {
		return " "
	}
	return ansi.Foreground(ansi.Hsl(float64(n*97+tick*3), 0.6, 0.85)) + []string{"✦", "✧", "·"}[n]
}

// ---------- moments and seasons ----------

const (
	TiredAfter  = 3600 // seconds of work
	FastAfter   = 30   // seconds of one test run, then the treadmill runs twice as fast
	UrgentAfter = 60   // seconds without the answer he needs, then he waves harder
	momentEvery = 24   // loops, on average: about 90 seconds
)

var moments = []string{"hop", "sneeze", "glance"}

// Moment is something small that happens to him now and then, for one loop.
var Moment = func(id string, loop int) string {
	n := kit.Digest("moment", id, strconv.Itoa(loop))
	if n%momentEvery != 0 {
		return ""
	}
	return moments[n/momentEvery%uint64(len(moments))]
}

// SeasonHat is what those with a hat wear instead at this time of the year, or "".
func SeasonHat(now float64) string {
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

// Wardrobe lists what a look can be made of, the hats of the seasons included. Nothing ("") comes first.
func Wardrobe() (species, hatNames, glassNames []string) {
	hatNames, glassNames = []string{""}, []string{""}
	for _, h := range heads {
		species = append(species, h.name)
	}
	for _, h := range Hats {
		hatNames = append(hatNames, h.name)
	}
	for _, g := range glasses {
		glassNames = append(glassNames, g.name)
	}
	return species, append(hatNames, "witch", "santa"), glassNames
}

// Moods lists what can show besides his work.
func Moods() []string { return append([]string{"", "tired"}, moments...) }

// NewLook puts a look together by hand.
func NewLook(species string, eyes, arms, legs int, hat, glasses string) Look {
	return Look{Species: species, eyes: eyes, arms: arms, legs: legs, Hat: hat, Glasses: glasses}
}
