// Package clawd draws Clawd: what he looks like, as text and as pixel art, and the scenes he acts in.
package clawd

import (
	"math"

	"github.com/RenTheProgrammer/shellevision/internal/ansi"
	"github.com/RenTheProgrammer/shellevision/internal/kit"
	names "github.com/RenTheProgrammer/shellevision/internal/phase"
)

// The pixel style's drawings. Every picture is worked out from its frame number k, from 0 to loop.

const (
	artW, ArtH = 26, 22 // the drawing, in art pixels; the feet stand on the last row
	ArtTop     = -2     // the first row: on the treadmill he stands higher
	sceneW     = 36     // with room in front of him for what he works at
	Loop       = 48     // art frames before everything repeats, so the terminal gets each one only once
)

// RGBA is a colour with its opacity.
type RGBA [4]int

type point struct{ x, y int }

type picture map[point]RGBA

var (
	eyeC     = ansi.RGB{38, 30, 30}
	white    = ansi.RGB{255, 255, 255}
	gold     = ansi.RGB{244, 196, 72}
	redCloth = ansi.RGB{206, 44, 48}
	witchC   = ansi.RGB{84, 62, 124}
	wood     = ansi.RGB{150, 104, 66}
	darkWood = ansi.RGB{112, 76, 48}
	steel    = ansi.RGB{104, 108, 122}
	bright   = ansi.RGB{142, 147, 162}
	paper    = ansi.RGB{244, 240, 228}
	pale     = ansi.RGB{255, 250, 225}
	dust     = ansi.RGB{120, 118, 112}
	blue     = ansi.RGB{108, 176, 255}
	pink     = ansi.RGB{244, 143, 177}
	silver   = ansi.RGB{190, 196, 210}
)

// Walks tells whether he walks to and fro in a scene.
func Walks(phase string) bool { return phase == "reading" || phase == "starting" }

// ArtWidth is how wide a scene is, in art pixels.
func ArtWidth(phase string) int {
	if Walks(phase) {
		return artW
	}
	return sceneW
}

type move func(x, y int) (int, int)

// motion is how he moves as a whole: from a place on him to a place in the drawing, for him and for his hat.
func motion(phase string, k, y int) (him, hat move) {
	same := func(m move) (move, move) { return m, m }
	switch {
	case phase == "stuck":
		return same(func(x, yy int) (int, int) { return x + butting[k%len(butting)], yy })
	case kit.Among(phase, "waving", "handing over") && k >= 24: // turns round and leaves
		return same(func(x, yy int) (int, int) { return 25 - x - (k-24)*24/22, yy })
	case phase == "dropping in" && k < 16:
		up := 0
		if k < 10 {
			up = kit.Round(20 * (1 - math.Pow(float64(k)/10, 2)))
		} else {
			up = []int{0, 2, 3, 3, 2, 0}[k-10]
		}
		return same(func(x, yy int) (int, int) { return x, yy - up })
	case phase == "hatching" && k < 26: // still in the egg
		return same(func(x, yy int) (int, int) { return x, -99 })
	case phase == "falling" && k < 6: // loses his balance
		return same(func(x, yy int) (int, int) { return x - k/2 - kit.FloorDiv((20-yy)*k, 24), yy })
	case phase == "falling" && k < 31: // the belt carries him off, upside down
		slid, drop := 4+max(0, k-8)*3/2, min(20-y, (k-6)*(k-6)/6-3)
		return func(x, yy int) (int, int) { return x - slid, 26 - yy - max(0, 9-k) },
			func(x, yy int) (int, int) { return x - slid - (k-6)/2, yy + drop }
	case phase == "falling": // climbs on again
		return same(func(x, yy int) (int, int) { return x - max(0, 42-k)*2, yy })
	}
	return same(func(x, yy int) (int, int) { return x, yy })
}

// Pose is everything one picture depends on, besides its size.
type Pose struct {
	His          Look
	Tier         string
	K            int
	Mode         string // what the agent does
	Body, Accent ansi.RGB
	Mood         string // "tired", one of moments or ""
}

// Draw is one art frame, facing right.
func (p Pose) Draw() picture {
	his, k, mode, mood := p.His, p.K, p.Mode, p.Mood
	him := figure{}
	ghost, runs := p.Tier == "ghost", kit.Among(mode, "running tests", "falling")
	walk := 0
	switch {
	case runs:
		walk = k % 4
	case Walks(mode) || mode == "investigating" || kit.Among(mode, "waving", "handing over") && k >= 24:
		walk = k / 3 % 4
	}
	happy := kit.Among(mode, "cheering", "waving", "greeting", "handing over") || kit.Among(mode, "ticking", "hatching", "dropping in") && k >= 24 ||
		kit.Among(mode, "casting", "appearing", "receiving") && k >= 40 || mode == "plumbing" && k >= 34 || kit.Among(mode, "reviewing", "committing", "planning") && k >= 40 || mode == "pushing" && k >= 28 || kit.Among(mode, "watching checks", "flashing a device") && k >= 38 || kit.Among(mode, "deploying", "writing docs") && k >= 36 || kit.Among(mode, "calling", "designing") && k >= 40
	asleep, sits, cheers := mode == "sleeping", mode == names.WaitingForYou || mode == "watching checks", mode == "cheering"
	// he breathes and taps a foot
	waits := kit.Among(mode, names.NeedsAnswer, "receiving", "working", "plumbing", "checking", "reviewing", "writing docs", "designing", "committing", "pushing", "deploying", "flashing a device", "calling", "planning", "waiting", names.WaitingForAgents, "git", "searching code", "searching the web", "building")
	lift := kit.Btoi(walk%2 != 0 || (ghost || waits) && k%24 < 12) // he bobs as he walks; a ghost floats
	if cheers {                                                    // he jumps
		lift = 0
		if k%12 < 8 {
			lift = []int{0, 1, 3, 4, 4, 3, 1, 0}[k%12]
		}
	}
	hops := mood == "hop" && k < 16 || mode == names.StillNeedsAnswer && k%24 < 16 || mode == "ticking" && 24 <= k && k < 40
	if hops {
		lift = []int{0, 1, 3, 3, 3, 2, 1, 0}[k%8]
	}
	floor := 19 // where his legs begin
	switch {
	case runs:
		floor = 17
	case asleep: // lying down, breathing slowly
		floor, lift = 22, kit.Btoi(k < 24)
	case sits:
		floor, lift = 21, 0
	}
	y := floor - 10 - lift
	switch {
	case asleep:
	case ghost: // a ragged hem
		for i := 5; i < 21; i++ {
			him.body(i, floor-lift, 1, 1+(i*(his.legs+1)+k/4)%4/2+i%2, -0.1)
		}
	default: // legs take turns
		for n, x := range [][]int{{6, 10, 14, 18}, {6, 18}, {6, 12, 18}}[his.legs] {
			shade := -0.14
			if n%2 != 0 {
				shade = -0.28
			}
			if sits { // his feet stick out, and one taps
				him.body(x, floor-kit.Btoi(n == 0 && k%24 >= 12 && k%6 < 3), 3, 1, shade)
				continue
			}
			up := kit.Btoi(walk%2 != 0 && n%2 == walk/2)
			if waits && x == 18 && k%24 >= 12 && k%6 < 3 {
				up = 1
			}
			if runs { // long strides
				stride := (k + 2*n) % 4
				x, up = x+[]int{2, 0, -2, 0}[stride], kit.Btoi(stride == 3)
			}
			long := 3 - up
			if !cheers && !hops {
				long += lift
			}
			him.body(x+up, floor-lift, 2, long, shade)
		}
	}
	if his.Species == "bot" {
		him.body(12, y-2, 2, 2, -0.3) // an antenna
		him.body(12, y-3, 2, 1, 0.5)
		him.both(4, y+1, 1, 8, -0.2)
	}
	swing := []int{0, 1, 0, -1}[walk]
	hands := [][2]int{{4, 4}, {6, 6}, {3, 6}}[his.arms]
	if cheers { // both arms up
		him.body(3, y-1, 2, 5, -0.14)
		him.body(21, y-1, 2, 5, -0.14)
	} else {
		him.body(3, y+hands[0]+swing, 2, 3, -0.14)
	}
	scene := scenery(mode, k, y)
	switch {
	case cheers:
	case mode == "greeting" || mode == "waving" && k < 24 || mode == "handing over" && 18 <= k && k < 24:
		him.body(21, y+2, 2, 3, -0.14)
		him.body(22+k/3%2*2, y-2, 2, 4, -0.05)
		him.body(22, y+1, 3, 2, -0.1)
	case scene.busy: // his hand is at work
		him.body(21, scene.hand, 3, 2, -0.14)
	default:
		him.body(21, y+hands[1]-swing, 2, 3, -0.14)
	}
	him.body(5, y, 16, 10, 0)
	him.body(5, y, 16, 1, 0.28)
	him.body(5, y+1, 1, 8, 0.14)
	him.body(20, y+1, 1, 9, -0.14)
	him.body(5, y+9, 16, 1, -0.22)
	switch his.Species {
	case "cat": // pointed ears
		for i := range 3 {
			him.both(5, y-3+i, i+1, 1, 0.14)
		}
	case "bean": // a round head
		for _, spot := range []point{{5, y}, {6, y}, {5, y + 1}, {19, y}, {20, y}, {20, y + 1}} {
			delete(him, spot)
		}
	case "imp": // horns
		him.both(4, y-3, 1, 2, 0.5)
		him.both(5, y-2, 1, 2, 0.35)
	case "pup": // floppy ears
		him.both(3, y, 3, 1, -0.2)
		him.both(3, y+1, 2, 4, -0.35)
	}
	him.face(p, y, happy, asleep, scene.things)

	moveHim, moveHat := motion(mode, k, y)
	whole := make(figure, len(him)+64)
	for spot, c := range him {
		x, yy := moveHim(spot.x, spot.y)
		whole[point{x, yy}] = c
	}
	for spot, c := range hatOf(his.Hat, y) {
		x, yy := moveHat(spot.x, spot.y)
		whole[point{x, yy}] = c
	}
	return p.colour(whole, scene.things)
}

// colour gives him his colours, those of his rare tier included, and puts the things in front of him.
func (p Pose) colour(whole figure, things picture) picture {
	out, phase, ghost := make(picture, len(whole)+len(things)), float64(p.K)/Loop, p.Tier == "ghost"
	appears, glow := p.Mode == "appearing", 0.0
	if appears { // he starts as pure light
		glow = math.Max(0, math.Min(1, float64(40-p.K)/14))
	}
	for spot, c := range whole {
		if !inside(spot) || appears && spot.y < 22-(p.K-18)*3 { // from his feet up
			continue
		}
		x, y := float64(spot.x), float64(spot.y)
		rgb, opacity, painted := c.colour, 255, c.layer != ownColour
		if painted {
			switch {
			case p.Tier == "shiny":
				rgb = ansi.Lerp(ansi.RGB{206, 146, 34}, ansi.RGB{246, 204, 92}, x/artW)
			case p.Tier == "cosmic":
				rgb = ansi.Hsl(360*((x*1.3+y*2)/60-phase), 0.85, 0.68)
			case ghost:
				rgb = ansi.RGB{176, 192, 216}
			case c.layer == hatColour:
				rgb = p.Accent
			default:
				rgb = p.Body
			}
			if c.shade > 0 {
				rgb = ansi.Lerp(rgb, white, c.shade)
			} else {
				rgb = ansi.Lerp(rgb, ansi.Black, -c.shade)
			}
		}
		if p.Tier == "shiny" && (painted || c.colour == gold) { // a gleam sweeps across him
			rgb = ansi.Lerp(rgb, ansi.RGB{255, 252, 230}, 0.85*math.Max(0, 1-math.Abs(x+y-phase*90+8)/4))
		}
		if ghost {
			more := 1.25
			if painted {
				more = 1
			}
			opacity = kit.Round(255 * (0.55 + 0.2*math.Sin(phase*(2*math.Pi))) * more)
		}
		if glow > 0 {
			rgb = ansi.Lerp(rgb, ansi.RGB{255, 252, 235}, glow)
		}
		out[spot] = RGBA{rgb[0], rgb[1], rgb[2], min(255, opacity)}
	}
	if p.Tier == "cosmic" { // stars at empty places
		for n, spot := range []point{{2, 5}, {23, 8}, {1, 17}, {24, 17}, {4, 2}, {21, 2}} {
			glow := math.Sin((phase*2 + float64(n)/6) * (2 * math.Pi))
			if _, taken := out[spot]; glow > 0.3 && !taken {
				c := ansi.Hsl(360*(float64(n)/6+phase), 0.7, 0.85)
				out[spot] = RGBA{c[0], c[1], c[2], kit.Round(255 * glow)}
			}
		}
	}
	for spot, c := range things {
		_, taken := out[spot]
		if inside(spot) && !(appears && taken) {
			out[spot] = c
		}
	}
	return out
}

// Scaled turns art into RGBA bytes, from row top. Scaled here, because the terminal would blur the edges.
func (art picture) Scaled(width, scale int, mirror bool, top int) []byte {
	out := make([]byte, 0, width*scale*(ArtH-top)*scale*4)
	for y := top; y < ArtH; y++ {
		start := len(out)
		for x := range width {
			at := x
			if mirror {
				at = width - 1 - x
			}
			c := art[point{at, y}]
			for range scale {
				out = append(out, byte(c[0]), byte(c[1]), byte(c[2]), byte(c[3]))
			}
		}
		row := out[start:]
		for range scale - 1 {
			out = append(out, row...)
		}
	}
	return out
}
