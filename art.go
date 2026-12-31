package main

import (
	"math"
	"slices"
)

// The pixel style's drawings. Every picture is worked out from its frame number k, from 0 to loop.

const (
	artW, artH = 26, 22 // the drawing, in art pixels; the feet stand on the last row
	artTop     = -2     // the first row: on the treadmill he stands higher
	sceneW     = 36     // with room in front of him for what he works at
	loop       = 48     // art frames before everything repeats, so the terminal gets each one only once
)

// RGBA is a colour with its opacity.
type RGBA [4]int

type point struct{ x, y int }

type picture map[point]RGBA

var (
	eyeC     = RGB{38, 30, 30}
	white    = RGB{255, 255, 255}
	gold     = RGB{244, 196, 72}
	redCloth = RGB{206, 44, 48}
	witchC   = RGB{84, 62, 124}
	wood     = RGB{150, 104, 66}
	darkWood = RGB{112, 76, 48}
	steel    = RGB{104, 108, 122}
	bright   = RGB{142, 147, 162}
	paper    = RGB{244, 240, 228}
	pale     = RGB{255, 250, 225}
	dust     = RGB{120, 118, 112}
	blue     = RGB{108, 176, 255}
	pink     = RGB{244, 143, 177}
	silver   = RGB{190, 196, 210}
)

func walks(phase string) bool { return phase == "reading" || phase == "starting" }

func artWidth(phase string) int {
	if walks(phase) {
		return artW
	}
	return sceneW
}

type move func(x, y int) (int, int)

// motion is how he moves as a whole: from a place on him to a place in the drawing, for him and for his hat.
func motion(phase string, k, y int) (him, hat move) {
	same := func(m move) (move, move) { return m, m }
	switch {
	case phase == "waving" && k >= 24: // turns round and leaves
		return same(func(x, yy int) (int, int) { return 25 - x - (k-24)*24/22, yy })
	case phase == "dropping in" && k < 16:
		up := 0
		if k < 10 {
			up = round(20 * (1 - math.Pow(float64(k)/10, 2)))
		} else {
			up = []int{0, 2, 3, 3, 2, 0}[k-10]
		}
		return same(func(x, yy int) (int, int) { return x, yy - up })
	case phase == "hatching" && k < 26: // still in the egg
		return same(func(x, yy int) (int, int) { return x, -99 })
	case phase == "falling" && k < 6: // loses his balance
		return same(func(x, yy int) (int, int) { return x - k/2 - fdiv((20-yy)*k, 24), yy })
	case phase == "falling" && k < 31: // the belt carries him off, upside down
		slid, drop := 4+max(0, k-8)*3/2, min(20-y, (k-6)*(k-6)/6-3)
		return func(x, yy int) (int, int) { return x - slid, 26 - yy - max(0, 9-k) },
			func(x, yy int) (int, int) { return x - slid - (k-6)/2, yy + drop }
	case phase == "falling": // climbs on again
		return same(func(x, yy int) (int, int) { return x - max(0, 42-k)*2, yy })
	}
	return same(func(x, yy int) (int, int) { return x, yy })
}

// canvas is what he uses in a scene.
type canvas struct {
	things picture
	hand   int // the height of his front hand
	busy   bool
}

func (c *canvas) dot(x, y int, colour RGB) {
	c.things[point{x, y}] = RGBA{colour[0], colour[1], colour[2], 255}
}
func (c *canvas) glass(x, y int, colour RGB, opacity int) {
	c.things[point{x, y}] = RGBA{colour[0], colour[1], colour[2], opacity}
}
func (c *canvas) rect(x, y, w, h int, colour RGB) {
	for i := x; i < x+w; i++ {
		for j := y; j < y+h; j++ {
			c.dot(i, j, colour)
		}
	}
}
func (c *canvas) reach(height int) { c.hand, c.busy = height, true }

func (c *canvas) toolbox(x, y, w int) {
	c.rect(x+1, y-1, w-2, 1, bright)
	c.rect(x, y, w, 4, RGB{204, 62, 54})
	c.rect(x, y+1, w, 1, RGB{142, 40, 36})
	c.rect(x+w/2-1, y+1, 2, 1, gold)
}

func pow2(x float64) float64 { return x * x }

// scenery draws what he uses in this phase. y: the top of his head.
func scenery(phase string, k, y int) *canvas {
	c := &canvas{things: picture{}}
	dot, rect := c.dot, c.rect
	t := float64(k)
	switch phase {
	case "running tests", "falling": // a treadmill
		rect(1, 20, 29, 1, RGB{74, 77, 88})
		for x := 2; x < 28; x++ {
			if (x+2*k)%6 < 2 { // the belt runs towards his back
				dot(x, 20, bright)
			}
		}
		rect(1, 21, 29, 1, RGB{44, 46, 54})
		rect(29, 9, 2, 12, steel)
		rect(25, 12, 4, 1, bright)
		rect(26, 5, 8, 5, RGB{54, 57, 68})
		rect(27, 6, 6, 3, RGB{18, 32, 28})
		if phase == "falling" { // its screen says no
			rect(26, 5, 8, 5, red)
			for i := range 5 {
				for _, x := range []int{27 + i, 28 + i, 31 - i, 32 - i} {
					dot(x, 5+i, white)
				}
			}
			if 18 <= k && k < 28 { // dust where he landed
				puff := (k - 18) / 3
				for _, p := range []point{{0, 0}, {1 + puff, 1}, {2 + puff, 0}, {puff, 2 + puff}} {
					rect(p.x, 18-p.y, 2, 2, dust)
				}
			}
			return c
		}
		for x := range 6 { // the pulse on its screen
			dot(27+x, []int{7, 7, 6, 8, 7, 7}[(x+k/2)%6], green)
		}
		for n := range 2 { // sweat flies off behind him
			if age := (k + n*4) % 8; age < 5 {
				dot(3-age/2, y-1+n*3+age/2, RGB{140, 205, 250})
			}
		}
	case "cheering": // a big check mark, and confetti
		for i := range min(4, k/2) {
			if i < 3 {
				rect(26+i, 12+i, 2, 2, green)
			}
			rect(28+i, 14-i*2, 2, 3, green)
		}
		for n := range 16 {
			down := t*0.6 + float64(n*7%22) - 20
			if 0 <= down && down < 22 {
				dot(mod(n*11+round(1.4*math.Sin(t/4+float64(n))), 36), int(down), clawdColours[n%9].RGB)
			}
		}
	case "ticking": // a big box, and he ticks it
		rect(25, 6, 11, 11, RGB{150, 154, 168})
		rect(26, 7, 9, 9, paper)
		stroke := []point{{27, 11}, {28, 12}, {29, 13}, {30, 12}, {31, 11}, {32, 10}, {33, 9}, {34, 8}, {35, 7}}
		drawn := max(0, min(len(stroke), fdiv(k-4, 2)))
		for _, p := range stroke[:drawn] {
			rect(p.x, p.y, 1, 2, RGB{36, 150, 92})
		}
		if drawn < len(stroke) {
			c.reach(min(16, stroke[drawn].y+2))
			rect(24, c.hand, 2, 1, amber)
		} else if k%8 < 5 { // it shines
			for _, p := range []point{{24, 4}, {30, 3}, {35, 4}, {24, 18}, {35, 18}} {
				dot(p.x, p.y-k%8/2, gold)
			}
		}
	case "casting":
		c.casting(k)
	case "appearing":
		c.appearing(k)
	case "dropping in": // dust where he lands
		if 10 <= k && k < 20 {
			puff := (k - 10) / 2
			for _, p := range []point{{3 - puff/2, 0}, {1, puff / 2}, {21 + puff, 0}, {23 + puff/2, puff / 2}} {
				rect(max(0, p.x), 20-p.y, 2, 2, dust)
			}
		}
	case "hatching":
		c.egg(k)
	case "searching the web": // a globe
		land := []string{"..##......##....", "..###....#####..", ".#####..#######.", "..####..######..", "...##...####.##.", "...##....###..#.",
			"....##...###....", "....###..##...#.", "....##...##..##.", "....#.........#.", "...###....####.."}
		for i := -5; i <= 5; i++ {
			for j := -5; j <= 5; j++ {
				if i*i+j*j <= 29 {
					ground := RGB{66, 134, 224}
					if land[j+5][mod(i-k/3, 16)] == '#' {
						ground = RGB{86, 186, 108}
					}
					dot(30+i, 9+j, lerp(ground, black, float64(max(0, i+j))/24))
				}
			}
		}
		dot(28, 6, silverBlue)
		dot(27, 7, silverBlue)
		rect(30, 15, 1, 5, wood)
		rect(28, 19, 5, 1, wood)
		rect(26, 20, 9, 2, darkWood)
		c.reach(8 + []int{0, 1, 2, 3, 2, 1}[k/2%6]) // he gives it a push
	case "searching code": // a filing cabinet
		turn, since := k/12, k%12
		rect(27, 3, 9, 19, RGB{70, 80, 100})
		for n := range 3 {
			pulled, top := 0, 4+6*n
			if n == []int{0, 1, 2, 1}[turn] {
				pulled = []int{0, 1, 2, 3, 3, 3, 3, 3, 3, 2, 1, 0}[since]
			}
			if pulled == 0 {
				rect(28, top, 7, 5, RGB{118, 130, 154})
			} else {
				for i := range pulled + 1 { // the files in it
					rect(27-pulled+i, top-1-(i+since/2)%2, 1, 3, []RGB{{250, 246, 236}, amber, blue, pink}[(i+n)%4])
				}
				c.reach(min(16, top+1))
				rect(28-pulled, top+1, 7+pulled, 4, RGB{150, 162, 186})
			}
			rect(30-pulled, top+2, 3, 1, RGB{44, 50, 64})
		}
	case "git":
		c.branch(k, y)
	case "building": // a brick wall
		var bricks [][3]int // x, y, width
		for row := range 5 {
			for _, b := range [][][2]int{{{25, 3}, {29, 3}, {33, 3}}, {{25, 1}, {27, 3}, {31, 5}}}[row%2] {
				bricks = append(bricks, [3]int{b[0], 20 - 3*row, b[1]})
			}
		}
		laid := k / 3
		for n, b := range bricks[:min(len(bricks), laid+1)] {
			fall := 0
			if n == laid {
				fall = 2 - k%3
			}
			if fall == 0 {
				rect(b[0], b[1]-1, min(b[2]+1, 36-b[0]), 3, RGB{176, 170, 160})
			}
			rect(b[0], b[1]-fall, b[2], 2, []RGB{{196, 92, 66}, {178, 78, 56}, {208, 108, 78}}[n*5%3])
		}
		c.reach(min(16, bricks[min(laid, 14)][1]-1-k%3/2))
	case waitingForYou: // a speech bubble: dots, then a question mark
		rect(25, 2, 11, 9, paper)
		for _, corner := range []point{{25, 2}, {35, 2}, {25, 10}, {35, 10}} {
			delete(c.things, corner)
		}
		rect(26, 11, 2, 1, paper)
		dot(25, 12, paper)
		if k < 30 {
			for n := range min(3, k/6+1) {
				rect(27+3*n, 6-b2i(k%6 < 3 && n == k/6), 2, 2, RGB{84, 90, 110})
			}
		} else {
			for _, p := range []point{{29, 4}, {30, 3}, {31, 3}, {32, 4}, {32, 5}, {31, 6}, {30, 7}, {30, 9}} {
				up := b2i(k%8 < 4 && p.y > 8)
				dot(p.x, p.y-up, orange)
				dot(p.x+1, p.y-up, orange)
			}
		}
	case "waiting", waitingForAgents:
		c.hourglass(k)
	case "sleeping": // z's float up
		for n := range 2 {
			age := pmod(t/loop+float64(n)/2, 1)
			size, x, top := 3+int(age*3), 22+int(age*7), 9-int(age*10)
			grey := RGB{150, 164, 196}
			rect(x, top, size, 1, grey)
			rect(x, top+size-1, size, 1, grey)
			for i := range size {
				dot(x+size-1-i, top+i, grey)
			}
		}
	case "writing code": // a desk with a screen
		c.reach(14 + k/2%2)
		rect(22, 17, 14, 1, wood)
		rect(33, 18, 2, 4, darkWood)
		rect(23, 18, 2, 4, darkWood)
		rect(23, 16, 5, 1, RGB{176, 180, 194}) // the keyboard
		rect(31, 15, 2, 1, steel)
		rect(29, 16, 6, 1, steel)
		rect(25, 5, 11, 10, steel)
		rect(26, 6, 9, 8, RGB{22, 26, 36})
		typed := k * 22 / loop // pixels of code so far
		for row, l := range []struct {
			indent, length int
			colour         RGB
		}{{0, 6, RGB{192, 132, 252}}, {1, 6, blue}, {1, 4, green}, {0, 5, amber}} {
			shown := max(0, min(l.length, typed))
			rect(26+l.indent, 6+2*row, shown, 1, l.colour)
			if 0 <= typed && typed < l.length && k%4 < 2 {
				dot(26+l.indent+shown, 6+2*row, white)
			}
			typed -= l.length
		}
	case "writing tests": // a checklist
		row, moment := k/12, k%12
		rect(24, 5, 11, 15, wood)
		rect(25, 6, 9, 13, paper)
		rect(27, 4, 5, 2, bright)
		for n := range 4 {
			line := 8 + 3*n
			rect(29, line, 4, 1, RGB{176, 172, 162})
			if n < row || n == row && moment > 6 {
				for _, p := range []point{{26, line - 1}, {27, line}, {28, line - 1}} {
					dot(p.x, p.y, RGB{36, 150, 92})
				}
			} else {
				rect(26, line-1, 2, 2, RGB{200, 196, 186})
			}
		}
		line := 7 + 3*row + moment/3%2
		c.reach(min(15, line+2))
		dot(27, line, eyeC) // the pencil, its tip at the box
		for i := 1; i < 4; i++ {
			dot(27-i, line+i, amber)
		}
	case "checking": // a page under a magnifying glass
		rect(25, 4, 11, 16, paper)
		for n := range 6 {
			rect(27, 6+2*n+n/3, []int{7, 5, 6}[n%3], 1, RGB{176, 172, 162})
		}
		down := round(4 + 4*math.Sin(t/loop*(2*math.Pi)))
		rect(25, 5+down, 7, 7, RGB{62, 66, 80})
		for _, corner := range []point{{25, 5}, {31, 5}, {25, 11}, {31, 11}} {
			dot(corner.x, corner.y+down, paper)
		}
		rect(26, 6+down, 5, 5, RGB{178, 220, 240})
		rect(27, 8+down, 3, 1, RGB{84, 110, 140}) // a line, larger
		dot(27, 6+down, white)
		dot(26, 7+down, white)
		for i := range 3 {
			rect(24-i, 11+down+i, 2, 1, wood)
		}
		c.reach(min(16, 12+down))
	case "reading": // an open book
		top := y + 7
		rect(12, top, 12, 4, RGB{72, 104, 190})
		rect(13, top-1, 5, 4, RGB{250, 246, 236})
		rect(18, top-1, 5, 4, RGB{232, 227, 214})
		for _, line := range []int{0, 2} {
			rect(14, top+line, 3, 1, RGB{170, 166, 156})
			rect(19, top+line, 3, 1, RGB{170, 166, 156})
		}
		if k%24 < 6 { // he turns a page
			rect([]int{21, 19, 17, 15}[k%24*4/6], top-3, 1, 5, white)
		}
	case "working":
		c.hammering(k)
	case "plumbing":
		c.plumbing(k)
	}
	return c
}

var silverBlue = RGB{190, 220, 250}

// casting is the main session's spell, in time with "appearing" on the new agent's card.
func (c *canvas) casting(k int) {
	switch {
	case k < 8:
		c.reach(10 - k/2)
	case k < 40:
		c.reach(6 + []int{0, 1, 2, 1}[k/3%4])
	default:
		c.reach(min(10, 6+(k-40)/2))
	}
	tip, lights := c.hand-5, []RGB{gold, pale, {190, 160, 255}, {120, 225, 215}}
	for i := range 5 { // the wand
		c.dot(24+i, c.hand-i, darkWood)
	}
	c.dot(28, c.hand-4, paper)
	if k < 8 { // light gathers at its tip
		for n := range 6 {
			angle, far := float64(n)*(2*math.Pi)/6+float64(k)*0.4, float64(8-k)
			c.dot(29+round(far*math.Cos(angle)), tip+round(far*math.Sin(angle)), lights[n%4])
		}
	} else if k < 40 { // and streams away, down to the others
		for n := range 12 {
			if age := (k - 8 + n*7) % 20; age <= k-8 {
				c.dot(29+round(float64(age)*0.3+2*math.Sin(float64(age)/2+float64(n))), tip+age, lights[n%4])
			}
		}
	}
	size := 0
	switch {
	case k < 8:
		size = 1
	case k < 11:
		size = 4
	case k < 40:
		size = 2
	}
	for i := -size; i <= size; i++ {
		colour := gold
		if -2 < i && i < 2 {
			colour = pale
		}
		c.dot(29+i, tip, colour)
		c.dot(29, tip+i, colour)
	}
	if 8 <= k && k < 11 { // the flash
		for _, i := range []int{-2, 2} {
			c.dot(29+i, tip+i, gold)
			c.dot(29+i, tip-i, gold)
		}
	}
}

// appearing is how an agent arrives by that spell: a star falls, and he comes out of the light.
func (c *canvas) appearing(k int) {
	ring := 48 - k
	if k < 38 {
		ring = min(10, 3+k)
	}
	for x := 13 - ring; x < 13+ring; x++ {
		if k >= 12 {
			c.dot(x, 21, gold)
		} else if (x+k/3)%3 != 0 {
			c.glass(x, 21, gold, 150)
		}
	}
	if 8 <= k && k < 13 {
		c.rect(12, (k-8)*5-3, 2, 4, pale)
	}
	beam := 9 - (k - 31)
	if k < 32 {
		beam = min(9, (k-11)*2)
	}
	if 12 <= k && k < 40 {
		for x := 13 - beam; x < 13+beam; x++ {
			strength := 210 - 150*math.Abs(float64(x)+0.5-13)/float64(beam) + 20*math.Sin(float64(k+x))
			for y := artTop; y < artH-1; y++ {
				c.glass(x, y, RGB{255, 246, 205}, round(strength))
			}
		}
	}
	if 14 <= k && k < 46 {
		for n := range 9 { // motes rise in it
			colour := white
			if n%3 == 0 {
				colour = gold
			}
			c.dot(3+n*7%20, 20-(k+n*5)%22, colour)
		}
	}
}

func (c *canvas) egg(k int) {
	shake := 0
	if 4 <= k && k < 26 && k%12 > 5 {
		shake = []int{0, 1, 0, -1}[k%4]
	}
	rim := func(x int) int { return 12 + []int{0, 1, 2, 1}[x%4] } // the zigzag where it breaks
	for x := 3; x < 23; x++ {
		for y := range 22 {
			wide, high := 8.6, 12.0
			if y > 11 {
				wide, high = 9.6, 10.5
			}
			across := (float64(x) - 12.5) / wide
			if pow2(across)+pow2(float64(y-12)/high) > 1 {
				continue
			}
			colour := lerp(RGB{244, 236, 214}, RGB{176, 160, 130}, math.Max(0, across)*0.7)
			if (x*7+y*5)%23 == 0 {
				colour = RGB{150, 190, 170}
			}
			switch {
			case k < 26:
				if y == rim(x) && float64(x-3) < float64(k-6)*1.1 {
					colour = RGB{120, 104, 84}
				}
				c.dot(x+shake, y, colour)
			case y >= rim(x): // the lower half sinks away
				c.dot(x, y+max(0, k-36), colour)
			case k < 38: // the upper half flies off
				c.dot(x+(k-26)*2, y-(k-26)*2+(k-26)*(k-26)/8, colour)
			}
		}
	}
}

// branch is a git branch that leaves and comes back.
func (c *canvas) branch(k, y int) {
	tip := max(1, 16-k*16/38)
	dot := func(x, y int, colour RGB) {
		if y >= tip {
			c.dot(x, y, colour)
		}
	}
	for yy := 1; yy < 22; yy++ {
		dot(28, yy, blue)
	}
	for i := 1; i < 6; i++ {
		dot(28+i, 17-i, pink)
	}
	for yy := 8; yy < 12; yy++ {
		dot(33, yy, pink)
	}
	for i := 1; i < 5; i++ {
		dot(33-i, 8-i, pink)
	}
	for _, commit := range []struct {
		x, y   int
		colour RGB
	}{{28, 18, blue}, {28, 11, blue}, {33, 10, pink}, {28, 3, green}} {
		if commit.y >= tip {
			size := 1
			if commit.y-tip < 2 && k < 38 { // a new commit is large for a moment
				size = 2
			}
			c.rect(commit.x-size, commit.y-size, 2*size+1, 2*size+1, commit.colour)
			c.dot(commit.x, commit.y, white)
		}
	}
	if tip == 1 && k%6 < 3 {
		c.dot(28, 3, green)
	}
	c.reach(max(y+2, min(16, tip)))
}

// hourglass is turned over when it is empty.
func (c *canvas) hourglass(k int) {
	left := math.Max(0, 1-float64(k)/40)
	for j := -6; j <= 6; j++ {
		far := max(j, -j)
		wide := max(0, far-1)
		if far > 4 {
			wide = 4
		}
		for i := -wide; i <= wide; i++ {
			colour := RGB{206, 226, 238}
			switch {
			case far == 6:
				colour = wood
			case j < 0:
				if float64(j) >= -5*left && left != 0 {
					colour = gold
				}
			case float64(j) > 5-5*(1-left) || i == 0 && 0 < k && k < 40 && (j+k)%3 != 0:
				colour = gold
			}
			switch {
			case 42 <= k && k < 46:
				c.dot(29-j, 15+i, colour)
			case k >= 46:
				c.dot(29+i, 15-j, colour)
			default:
				c.dot(29+i, 15+j, colour)
			}
		}
	}
	if k >= 40 {
		c.reach(14)
	}
}

// hammering drives nails into a plank, two per loop.
func (c *canvas) hammering(k int) {
	c.toolbox(27, 18, 6)
	c.rect(24, 15, 12, 2, RGB{176, 124, 78})
	c.rect(24, 16, 12, 1, wood)
	c.rect(24, 17, 2, 5, darkWood)
	c.rect(34, 17, 2, 5, darkWood)
	second, blow, swing := k/24, k%24/8, k%8
	hits := swing == 5 || swing == 6
	nail, top := []int{29, 32}[second], 15-[]int{5, 4, 2, 1}[blow+b2i(hits || swing == 7)]
	if second > 0 {
		c.dot(29, 14, silver)
	}
	c.rect(nail, top, 1, 15-top, silver)
	handle := RGB{204, 160, 100}
	if hits {
		c.reach(top - 3)
		c.rect(24, c.hand, nail-24, 1, handle)
		c.rect(nail-1, top-4, 3, 4, steel)
		if swing == 5 {
			for _, p := range []point{{-3, 1}, {3, 1}, {-2, 3}, {4, 3}} {
				c.dot(min(35, nail+p.x), top-p.y+1, gold)
			}
		}
		return
	}
	c.reach(6) // up again
	if swing == 4 || swing == 7 {
		c.reach(9)
	}
	for n := range 4 {
		c.dot(24+n, c.hand-1-n, handle)
	}
	c.rect(26, c.hand-6, 4, 3, steel)
	c.rect(26, c.hand-6, 4, 1, bright)
}

// plumbing tightens a leaking pipe until it is dry.
func (c *canvas) plumbing(k int) {
	pipe, light, dark := RGB{128, 142, 158}, RGB{176, 190, 204}, RGB{92, 104, 120}
	c.rect(30, artTop, 4, artH-artTop, pipe)
	c.rect(30, artTop, 1, artH-artTop, light)
	c.rect(33, artTop, 1, artH-artTop, dark)
	c.rect(29, 8, 6, 4, pipe)
	c.rect(29, 8, 6, 1, light)
	c.rect(29, 11, 6, 1, dark)
	c.toolbox(24, 18, 5)
	dry, drops := k >= 34, 2
	if k < 16 {
		drops = 6
	} else if k < 26 { // the leak gets smaller
		drops = 4
	}
	for n := range drops {
		if age := (k + n*3) % 9; !dry {
			c.rect([]int{29 - (age+1)/3, 35}[n%2], min(20, 11+age*age/7), 1, 2, blue)
		}
	}
	wet := max(0, 6-(k-40))
	if k < 40 {
		wet = min(6, 2+k/5)
	}
	c.rect(35-wet, 21, wet, 1, blue)
	c.reach(8)
	if !dry { // the wrench goes up and down
		c.reach(8 + []int{0, 1, 2, 3, 4, 3, 2, 1}[k/2%8])
	}
	for x := 24; x < 29; x++ {
		c.rect(x, round(float64(c.hand)+float64((10-c.hand)*(x-23))/5), 1, 2, RGB{214, 72, 60})
	}
	c.rect(27, 8, 2, 1, silver)
	c.rect(27, 11, 2, 1, silver)
	c.rect(28, 9, 1, 2, silver)
	if dry && k%6 < 4 { // it shines
		for _, p := range []point{{28, 5}, {35, 6}, {35, 13}, {28, 14}} {
			c.dot(p.x, p.y-k%6/2, gold)
		}
	}
}

// cell is a place on him: in the colour of his body or hat, which the rare tiers paint, or in one of its own.
type cell struct {
	layer  int // ownColour, bodyColour or hatColour
	colour RGB
	shade  float64 // from -1, black, to 1, white
}

const (
	ownColour = iota
	bodyColour
	hatColour
)

type figure map[point]cell

func (f figure) rect(x, y, w, h int, c cell) {
	for i := x; i < x+w; i++ {
		for j := y; j < y+h; j++ {
			f[point{i, j}] = c
		}
	}
}
func (f figure) body(x, y, w, h int, shade float64) {
	f.rect(x, y, w, h, cell{layer: bodyColour, shade: shade})
}
func (f figure) hat(x, y, w, h int, shade float64) {
	f.rect(x, y, w, h, cell{layer: hatColour, shade: shade})
}
func (f figure) own(x, y, w, h int, colour RGB) { f.rect(x, y, w, h, cell{colour: colour}) }

// both draws the same on his left and right.
func (f figure) both(x, y, w, h int, shade float64) {
	f.body(x, y, w, h, shade)
	f.body(artW-x-w, y, w, h, shade)
}

func among(s string, list ...string) bool { return slices.Contains(list, s) }

// pose is everything one picture depends on, besides its size.
type pose struct {
	his          Look
	tier         string
	k            int
	mode         string // what the agent does
	body, accent RGB
	mood         string // "tired", one of moments or ""
}

// draw is one art frame, facing right.
func (p pose) draw() picture {
	his, k, mode, mood := p.his, p.k, p.mode, p.mood
	him := figure{}
	ghost, runs := p.tier == "ghost", among(mode, "running tests", "falling")
	walk := 0
	switch {
	case runs:
		walk = k % 4
	case walks(mode) || mode == "waving" && k >= 24:
		walk = k / 3 % 4
	}
	happy := among(mode, "cheering", "waving", "greeting") || among(mode, "ticking", "hatching", "dropping in") && k >= 24 ||
		among(mode, "casting", "appearing") && k >= 40 || mode == "plumbing" && k >= 34
	asleep, sits, cheers := mode == "sleeping", mode == waitingForYou, mode == "cheering"
	// he breathes and taps a foot
	waits := among(mode, "working", "plumbing", "checking", "waiting", waitingForAgents, "git", "searching code", "searching the web", "building")
	lift := b2i(walk%2 != 0 || (ghost || waits) && k%24 < 12) // he bobs as he walks; a ghost floats
	if cheers {                                               // he jumps
		lift = 0
		if k%12 < 8 {
			lift = []int{0, 1, 3, 4, 4, 3, 1, 0}[k%12]
		}
	}
	hops := mood == "hop" && k < 16 || mode == "ticking" && 24 <= k && k < 40
	if hops {
		lift = []int{0, 1, 3, 3, 3, 2, 1, 0}[k%8]
	}
	floor := 19 // where his legs begin
	switch {
	case runs:
		floor = 17
	case asleep: // lying down, breathing slowly
		floor, lift = 22, b2i(k < 24)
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
				him.body(x, floor-b2i(n == 0 && k%24 >= 12 && k%6 < 3), 3, 1, shade)
				continue
			}
			up := b2i(walk%2 != 0 && n%2 == walk/2)
			if waits && x == 18 && k%24 >= 12 && k%6 < 3 {
				up = 1
			}
			if runs { // long strides
				stride := (k + 2*n) % 4
				x, up = x+[]int{2, 0, -2, 0}[stride], b2i(stride == 3)
			}
			long := 3 - up
			if !cheers && !hops {
				long += lift
			}
			him.body(x+up, floor-lift, 2, long, shade)
		}
	}
	if his.species == "bot" {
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
	case mode == "greeting" || mode == "waving" && k < 24:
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
	switch his.species {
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
	for spot, c := range hatOf(his.hat, y) {
		x, yy := moveHat(spot.x, spot.y)
		whole[point{x, yy}] = c
	}
	return p.colour(whole, scene.things)
}

// face looks a little towards where he walks.
func (f figure) face(p pose, y int, happy, asleep bool, things picture) {
	his, k, mood := p.his, p.k, p.mood
	drop := func(x, yy int, colour RGB) { things[point{x, yy}] = RGBA{colour[0], colour[1], colour[2], 255} }
	yawns, sneezes := mood == "tired" && 24 <= k && k < 36, mood == "sneeze" && 4 <= k && k < 18
	closed := asleep || 42 <= k && k < 45 || yawns || sneezes
	aside := b2i(mood == "glance" && 4 <= k && k < 42) // he looks at you, and winks
	for _, x := range []int{9 - aside, 16 - aside} {
		switch {
		case happy: // ^ ^
			f.own(x, y+4, 2, 1, eyeC)
			f.own(x-1, y+5, 1, 1, eyeC)
			f.own(x+2, y+5, 1, 1, eyeC)
		case closed || aside > 0 && x > 12 && 18 <= k && k < 26:
			f.own(x, y+5, 2, 1, eyeC)
		case his.eyes == 2: // small
			f.own(x, y+4, 2, 2, eyeC)
		default:
			f.own(x, y+3, 2, 4, eyeC)
			shine := point{x + 1, y + 3}
			if his.eyes == 1 { // half asleep
				f.body(x-1, y+3, 4, 1, -0.35)
				shine.y++
			}
			if his.eyes == 3 {
				f.own(x, y+3, 1, 2, white)
			} else {
				f.own(shine.x, shine.y, 1, 1, white)
			}
			if mood == "tired" { // heavy lids
				f.body(x, y+3, 2, 2, -0.2)
				f.body(x-1, y+4, 4, 1, -0.35)
			}
		}
	}
	f.glasses(his.glasses, y, k)
	if yawns {
		f.own(12, y+7, 3, 2, eyeC)
	} else if aside > 0 && k >= 10 { // a smile
		f.own(12, y+8, 2, 1, eyeC)
		f.own(11, y+7, 1, 1, eyeC)
		f.own(14, y+7, 1, 1, eyeC)
	}
	if mood == "tired" && k%24 < 14 { // a drop runs down
		for _, p := range []point{{0, 0}, {0, 1}, {-1, 1}} {
			drop(4+p.x, y+k%24/2+p.y, RGB{140, 205, 250})
		}
	}
	if mood == "sneeze" && 12 <= k && k < 20 {
		for n := range 5 {
			drop(21+min(4, (k-12)*(n%3+1)/2), y+5+fdiv((n-2)*(k-10), 4), RGB{214, 234, 246})
		}
	}
}

func (f figure) glasses(which string, y, k int) {
	if which == "" {
		return
	}
	rim := RGB{250, 246, 236}
	if which == "shades" {
		rim = RGB{30, 32, 44}
	}
	for _, x := range []int{7, 14} {
		if which == "shades" {
			f.own(x, y+3, 6, 4, rim)
			f.own(x+1, y+7, 4, 1, rim)
			glint := k/2 - 4 // runs across both lenses once per loop
			for j := range 4 {
				if x <= glint-j && glint-j < x+6 {
					f.own(glint-j, y+3+j, 1, 1, RGB{150, 170, 205})
				}
			}
			continue
		}
		var pupils []point
		for i := x + 1; i < x+5; i++ {
			for j := y + 3; j < y+7; j++ {
				if c := f[point{i, j}]; c.layer == ownColour && c.colour == eyeC {
					pupils = append(pupils, point{i, j})
				}
			}
		}
		f.own(x, y+2, 6, 6, rim)
		f.own(x+1, y+3, 4, 4, RGB{168, 208, 226})
		f.own(x+1, y+3, 1, 2, white)
		for _, p := range pupils {
			f.own(p.x, p.y, 1, 1, eyeC)
		}
		if which == "round" {
			for _, corner := range []point{{x, y + 2}, {x + 5, y + 2}, {x, y + 7}, {x + 5, y + 7}} {
				f.body(corner.x, corner.y, 1, 1, 0)
			}
		}
	}
	f.own(13, y+4, 1, 1, rim)
	f.own(5, y+4, 2, 1, rim)
}

// hatOf draws a hat; its lowest row rests on the head.
func hatOf(which string, y int) figure {
	f := figure{}
	switch which {
	case "top hat":
		f.hat(9, y-7, 8, 6, 0)
		f.hat(9, y-7, 2, 6, 0.25)
		f.hat(15, y-7, 2, 6, -0.2)
		f.hat(9, y-3, 8, 1, -0.6)
		f.hat(6, y-1, 14, 1, -0.1)
	case "bowler":
		f.hat(10, y-5, 6, 1, 0.25)
		f.hat(9, y-4, 8, 3, 0)
		f.hat(9, y-4, 2, 2, 0.25)
		f.hat(9, y-2, 8, 1, -0.6)
		f.hat(7, y-1, 12, 1, -0.1)
	case "cap":
		f.hat(9, y-4, 7, 1, 0.25)
		f.hat(7, y-3, 11, 2, 0)
		f.hat(12, y-5, 2, 1, 0.4)
		f.hat(7, y-1, 11, 1, -0.15)
		f.hat(18, y-1, 5, 1, -0.35)
	case "party":
		for j := range 6 {
			half, shade := 1+j*2/3, 0.0
			if j%3 == 0 {
				shade = 0.6
			}
			f.hat(13-half, y-6+j, 2*half, 1, shade)
		}
		f.own(12, y-7, 2, 1, white)
	case "crown":
		f.own(8, y-3, 10, 3, gold)
		for _, x := range []int{8, 12, 16} {
			f.own(x, y-5, 2, 2, gold)
		}
		f.own(8, y-1, 10, 1, RGB{196, 138, 30})
		for _, x := range []int{9, 12, 15} {
			f.hat(x, y-2, 2, 1, 0)
		}
	case "santa":
		for j, r := range [][2]int{{13, 6}, {11, 8}, {10, 8}, {9, 9}, {8, 10}} {
			f.own(r[0], y-7+j, r[1], 1, redCloth)
			f.own(r[0]+r[1]-2, y-7+j, 2, 1, RGB{166, 30, 38})
		}
		f.own(19, y-7, 1, 2, redCloth)
		f.own(19, y-5, 3, 3, white)
		f.own(6, y-2, 14, 2, white)
		f.own(6, y-1, 14, 1, RGB{222, 226, 234})
	case "witch":
		for j, r := range [][2]int{{14, 4}, {12, 4}, {11, 5}, {10, 6}, {9, 8}} {
			f.own(r[0], y-7+j, r[1], 1, witchC)
			f.own(r[0], y-7+j, 1, 1, RGB{120, 94, 166})
		}
		f.own(9, y-2, 8, 1, RGB{240, 132, 40})
		f.own(12, y-2, 2, 1, gold)
		f.own(4, y-1, 18, 1, witchC)
	}
	return f
}

func inside(p point) bool { return 0 <= p.x && p.x < sceneW && artTop <= p.y && p.y < artH }

// colour gives him his colours, those of his rare tier included, and puts the things in front of him.
func (p pose) colour(whole figure, things picture) picture {
	out, phase, ghost := make(picture, len(whole)+len(things)), float64(p.k)/loop, p.tier == "ghost"
	appears, glow := p.mode == "appearing", 0.0
	if appears { // he starts as pure light
		glow = math.Max(0, math.Min(1, float64(40-p.k)/14))
	}
	for spot, c := range whole {
		if !inside(spot) || appears && spot.y < 22-(p.k-18)*3 { // from his feet up
			continue
		}
		x, y := float64(spot.x), float64(spot.y)
		rgb, opacity, painted := c.colour, 255, c.layer != ownColour
		if painted {
			switch {
			case p.tier == "shiny":
				rgb = lerp(RGB{206, 146, 34}, RGB{246, 204, 92}, x/artW)
			case p.tier == "cosmic":
				rgb = hsl(360*((x*1.3+y*2)/60-phase), 0.85, 0.68)
			case ghost:
				rgb = RGB{176, 192, 216}
			case c.layer == hatColour:
				rgb = p.accent
			default:
				rgb = p.body
			}
			if c.shade > 0 {
				rgb = lerp(rgb, white, c.shade)
			} else {
				rgb = lerp(rgb, black, -c.shade)
			}
		}
		if p.tier == "shiny" && (painted || c.colour == gold) { // a gleam sweeps across him
			rgb = lerp(rgb, RGB{255, 252, 230}, 0.85*math.Max(0, 1-math.Abs(x+y-phase*90+8)/4))
		}
		if ghost {
			more := 1.25
			if painted {
				more = 1
			}
			opacity = round(255 * (0.55 + 0.2*math.Sin(phase*(2*math.Pi))) * more)
		}
		if glow > 0 {
			rgb = lerp(rgb, RGB{255, 252, 235}, glow)
		}
		out[spot] = RGBA{rgb[0], rgb[1], rgb[2], min(255, opacity)}
	}
	if p.tier == "cosmic" { // stars at empty places
		for n, spot := range []point{{2, 5}, {23, 8}, {1, 17}, {24, 17}, {4, 2}, {21, 2}} {
			glow := math.Sin((phase*2 + float64(n)/6) * (2 * math.Pi))
			if _, taken := out[spot]; glow > 0.3 && !taken {
				c := hsl(360*(float64(n)/6+phase), 0.7, 0.85)
				out[spot] = RGBA{c[0], c[1], c[2], round(255 * glow)}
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

// scaled turns art into RGBA bytes, from row top. Scaled here, because the terminal would blur the edges.
func (art picture) scaled(width, scale int, mirror bool, top int) []byte {
	out := make([]byte, 0, width*scale*(artH-top)*scale*4)
	for y := top; y < artH; y++ {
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
