package clawd

import (
	"math"

	"github.com/RenTheProgrammer/shellevision/internal/ansi"
	"github.com/RenTheProgrammer/shellevision/internal/kit"
	names "github.com/RenTheProgrammer/shellevision/internal/phase"
)

// canvas is what he uses in a scene.
type canvas struct {
	things picture
	hand   int // the height of his front hand
	busy   bool
}

func (c *canvas) dot(x, y int, colour ansi.RGB) {
	c.things[point{x, y}] = RGBA{colour[0], colour[1], colour[2], 255}
}
func (c *canvas) glass(x, y int, colour ansi.RGB, opacity int) {
	c.things[point{x, y}] = RGBA{colour[0], colour[1], colour[2], opacity}
}
func (c *canvas) rect(x, y, w, h int, colour ansi.RGB) {
	for i := x; i < x+w; i++ {
		for j := y; j < y+h; j++ {
			c.dot(i, j, colour)
		}
	}
}
func (c *canvas) reach(height int) { c.hand, c.busy = height, true }

func (c *canvas) toolbox(x, y, w int) {
	c.rect(x+1, y-1, w-2, 1, bright)
	c.rect(x, y, w, 4, ansi.RGB{204, 62, 54})
	c.rect(x, y+1, w, 1, ansi.RGB{142, 40, 36})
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
		rect(1, 20, 29, 1, ansi.RGB{74, 77, 88})
		for x := 2; x < 28; x++ {
			if (x+2*k)%6 < 2 { // the belt runs towards his back
				dot(x, 20, bright)
			}
		}
		rect(1, 21, 29, 1, ansi.RGB{44, 46, 54})
		rect(29, 9, 2, 12, steel)
		rect(25, 12, 4, 1, bright)
		rect(26, 5, 8, 5, ansi.RGB{54, 57, 68})
		rect(27, 6, 6, 3, ansi.RGB{18, 32, 28})
		if phase == "falling" { // its screen says no
			rect(26, 5, 8, 5, ansi.Red)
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
			dot(27+x, []int{7, 7, 6, 8, 7, 7}[(x+k/2)%6], ansi.Green)
		}
		for n := range 2 { // sweat flies off behind him
			if age := (k + n*4) % 8; age < 5 {
				dot(3-age/2, y-1+n*3+age/2, ansi.RGB{140, 205, 250})
			}
		}
	case "cheering": // a big check mark, and confetti
		for i := range min(4, k/2) {
			if i < 3 {
				rect(26+i, 12+i, 2, 2, ansi.Green)
			}
			rect(28+i, 14-i*2, 2, 3, ansi.Green)
		}
		for n := range 16 {
			down := t*0.6 + float64(n*7%22) - 20
			if 0 <= down && down < 22 {
				dot(kit.Mod(n*11+kit.Round(1.4*math.Sin(t/4+float64(n))), 36), int(down), Colours[n%9].RGB)
			}
		}
	case "ticking": // a big box, and he ticks it
		rect(25, 6, 11, 11, ansi.RGB{150, 154, 168})
		rect(26, 7, 9, 9, paper)
		stroke := []point{{27, 11}, {28, 12}, {29, 13}, {30, 12}, {31, 11}, {32, 10}, {33, 9}, {34, 8}, {35, 7}}
		drawn := max(0, min(len(stroke), kit.FloorDiv(k-4, 2)))
		for _, p := range stroke[:drawn] {
			rect(p.x, p.y, 1, 2, inkGreen)
		}
		if drawn < len(stroke) {
			c.reach(min(16, stroke[drawn].y+2))
			rect(24, c.hand, 2, 1, ansi.Amber)
		} else if k%8 < 5 { // it shines
			for _, p := range []point{{24, 4}, {30, 3}, {35, 4}, {24, 18}, {35, 18}} {
				dot(p.x, p.y-k%8/2, gold)
			}
		}
	case "casting":
		c.casting(k)
	case "appearing":
		c.appearing(k)
	case "handing over":
		c.handingOver(k)
	case "receiving":
		c.receiving(k)
	case "stuck":
		c.wall(k)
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
					ground := ansi.RGB{66, 134, 224}
					if land[j+5][kit.Mod(i-k/3, 16)] == '#' {
						ground = ansi.RGB{86, 186, 108}
					}
					dot(30+i, 9+j, ansi.Lerp(ground, ansi.Black, float64(max(0, i+j))/24))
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
		rect(27, 3, 9, 19, ansi.RGB{70, 80, 100})
		for n := range 3 {
			pulled, top := 0, 4+6*n
			if n == []int{0, 1, 2, 1}[turn] {
				pulled = []int{0, 1, 2, 3, 3, 3, 3, 3, 3, 2, 1, 0}[since]
			}
			if pulled == 0 {
				rect(28, top, 7, 5, ansi.RGB{118, 130, 154})
			} else {
				for i := range pulled + 1 { // the files in it
					rect(27-pulled+i, top-1-(i+since/2)%2, 1, 3, []ansi.RGB{{250, 246, 236}, ansi.Amber, blue, pink}[(i+n)%4])
				}
				c.reach(min(16, top+1))
				rect(28-pulled, top+1, 7+pulled, 4, ansi.RGB{150, 162, 186})
			}
			rect(30-pulled, top+2, 3, 1, ansi.RGB{44, 50, 64})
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
				rect(b[0], b[1]-1, min(b[2]+1, 36-b[0]), 3, ansi.RGB{176, 170, 160})
			}
			rect(b[0], b[1]-fall, b[2], 2, []ansi.RGB{{196, 92, 66}, {178, 78, 56}, {208, 108, 78}}[n*5%3])
		}
		c.reach(min(16, bricks[min(laid, 14)][1]-1-k%3/2))
	case names.WaitingForYou: // a speech bubble: dots, then a question mark
		rect(25, 2, 11, 9, paper)
		for _, corner := range []point{{25, 2}, {35, 2}, {25, 10}, {35, 10}} {
			delete(c.things, corner)
		}
		rect(26, 11, 2, 1, paper)
		dot(25, 12, paper)
		if k < 30 {
			for n := range min(3, k/6+1) {
				rect(27+3*n, 6-kit.Btoi(k%6 < 3 && n == k/6), 2, 2, ansi.RGB{84, 90, 110})
			}
		} else {
			for _, p := range []point{{29, 4}, {30, 3}, {31, 3}, {32, 4}, {32, 5}, {31, 6}, {30, 7}, {30, 9}} {
				up := kit.Btoi(k%8 < 4 && p.y > 8)
				dot(p.x, p.y-up, ansi.Orange)
				dot(p.x+1, p.y-up, ansi.Orange)
			}
		}
	case names.NeedsAnswer:
		c.flag(k, y, 12, ansi.Amber)
	case names.StillNeedsAnswer:
		c.flag(k, y, 8, ansi.Red)
	case "waiting", names.WaitingForAgents:
		c.hourglass(k)
	case "sleeping": // z's float up
		for n := range 2 {
			age := kit.FloatMod(t/Loop+float64(n)/2, 1)
			size, x, top := 3+int(age*3), 22+int(age*7), 9-int(age*10)
			grey := ansi.RGB{150, 164, 196}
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
		rect(23, 16, 5, 1, ansi.RGB{176, 180, 194}) // the keyboard
		rect(31, 15, 2, 1, steel)
		rect(29, 16, 6, 1, steel)
		rect(25, 5, 11, 10, steel)
		rect(26, 6, 9, 8, ansi.RGB{22, 26, 36})
		typed := k * 22 / Loop // pixels of code so far
		for row, l := range []struct {
			indent, length int
			colour         ansi.RGB
		}{{0, 6, ansi.RGB{192, 132, 252}}, {1, 6, blue}, {1, 4, ansi.Green}, {0, 5, ansi.Amber}} {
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
			rect(29, line, 4, 1, ansi.RGB{176, 172, 162})
			if n < row || n == row && moment > 6 {
				for _, p := range []point{{26, line - 1}, {27, line}, {28, line - 1}} {
					dot(p.x, p.y, inkGreen)
				}
			} else {
				rect(26, line-1, 2, 2, ansi.RGB{200, 196, 186})
			}
		}
		line := 7 + 3*row + moment/3%2
		c.reach(min(15, line+2))
		dot(27, line, eyeC) // the pencil, its tip at the box
		for i := 1; i < 4; i++ {
			dot(27-i, line+i, ansi.Amber)
		}
	case "checking": // a page under a magnifying glass
		rect(25, 4, 11, 16, paper)
		for n := range 6 {
			rect(27, 6+2*n+n/3, []int{7, 5, 6}[n%3], 1, ansi.RGB{176, 172, 162})
		}
		down := kit.Round(4 + 4*math.Sin(t/Loop*(2*math.Pi)))
		rect(25, 5+down, 7, 7, ansi.RGB{62, 66, 80})
		for _, corner := range []point{{25, 5}, {31, 5}, {25, 11}, {31, 11}} {
			dot(corner.x, corner.y+down, paper)
		}
		rect(26, 6+down, 5, 5, ansi.RGB{178, 220, 240})
		rect(27, 8+down, 3, 1, ansi.RGB{84, 110, 140}) // a line, larger
		dot(27, 6+down, white)
		dot(26, 7+down, white)
		for i := range 3 {
			rect(24-i, 11+down+i, 2, 1, wood)
		}
		c.reach(min(16, 12+down))
	case "writing docs":
		c.typewriter(k)
	case "designing":
		c.easel(k)
	case "deploying":
		c.cloud(k)
	case "flashing a device":
		c.circuit(k)
	case "watching checks":
		c.television(k, y)
	case "committing":
		c.parcel(k)
	case "pushing":
		c.rocket(k)
	case "calling":
		c.phone(k, y)
	case "planning":
		c.whiteboard(k)
	case "investigating":
		c.footprints(k)
	case "reviewing":
		c.review(k)
	case "reading": // an open book
		top := y + 7
		rect(12, top, 12, 4, ansi.RGB{72, 104, 190})
		rect(13, top-1, 5, 4, ansi.RGB{250, 246, 236})
		rect(18, top-1, 5, 4, ansi.RGB{232, 227, 214})
		for _, line := range []int{0, 2} {
			rect(14, top+line, 3, 1, ansi.RGB{170, 166, 156})
			rect(19, top+line, 3, 1, ansi.RGB{170, 166, 156})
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

var silverBlue = ansi.RGB{190, 220, 250}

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
	tip, lights := c.hand-5, []ansi.RGB{gold, pale, {190, 160, 255}, {120, 225, 215}}
	for i := range 5 { // the wand
		c.dot(24+i, c.hand-i, darkWood)
	}
	c.dot(28, c.hand-4, paper)
	if k < 8 { // light gathers at its tip
		for n := range 6 {
			angle, far := float64(n)*(2*math.Pi)/6+float64(k)*0.4, float64(8-k)
			c.dot(29+kit.Round(far*math.Cos(angle)), tip+kit.Round(far*math.Sin(angle)), lights[n%4])
		}
	} else if k < 40 { // and streams away, down to the others
		for n := range 12 {
			if age := (k - 8 + n*7) % 20; age <= k-8 {
				c.dot(29+kit.Round(float64(age)*0.3+2*math.Sin(float64(age)/2+float64(n))), tip+age, lights[n%4])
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

// scroll draws a rolled-up report, its middle at (x, y).
func (c *canvas) scroll(x, y int) {
	c.rect(x-3, y-1, 7, 3, paper)
	c.rect(x-4, y-1, 1, 3, wood)
	c.rect(x+4, y-1, 1, 3, wood)
	c.rect(x, y-1, 1, 3, redCloth)
}

// handingOver is how an agent ends when its main session is there: he sends up his report, waves and leaves.
func (c *canvas) handingOver(k int) {
	switch {
	case k < 8: // he shows it
		c.reach(9 - k/3)
		c.scroll(28, c.hand-1)
	case k < 18: // off it goes
		c.reach(5)
		y := 5 - (k-8)*(k-8)/6
		c.scroll(28, y)
		for i := range 4 {
			c.dot(27+i*7%4, y+3+(i*3+k)%6, []ansi.RGB{gold, pale}[i%2])
		}
	}
}

// receiving is the main session's side of it: the report comes down, and he reads it.
func (c *canvas) receiving(k int) {
	switch {
	case k < 12: // he sees it coming
		c.reach(11 - k/4)
	case k < 20:
		c.reach(9)
		c.scroll(29, min(9, -3+(k-12)*2))
	default: // it opens
		c.reach(9)
		open := min(12, (k-20)*2)
		c.rect(25, 6, 10, open+2, paper)
		c.rect(24, 5, 12, 1, wood)
		c.rect(24, 7+open, 12, 1, wood)
		for n := range min(4, open/3) { // his eyes follow the lines
			c.rect(27, 8+n*3, []int{6, 5, 6, 4}[n], 1, ansi.RGB{176, 172, 162})
		}
		if k >= 38 { // well done
			for _, p := range []point{{29, 13}, {30, 14}, {31, 13}, {32, 12}, {33, 11}} {
				c.rect(p.x, p.y, 1, 2, inkGreen)
			}
		}
	}
}

// butting is when his head is where, against the wall: a swing back, and forward.
var butting = []int{0, -1, -2, -2, 0, 4, 4, 3, 1, 0, 0, 0}

// wall is what he runs into when he is stuck. It gets a crack, but it holds.
func (c *canvas) wall(k int) {
	c.rect(27, ArtTop, 8, ArtH-ArtTop, ansi.RGB{176, 170, 160})
	for row := range 8 {
		for x := 27 - row%2*2; x < 35; x += 4 {
			for i := max(27, x); i < min(35, x+3); i++ {
				c.rect(i, ArtTop+row*3, 1, 2, []ansi.RGB{{196, 92, 66}, {178, 78, 56}, {208, 108, 78}}[(row*2+x)%3])
			}
		}
	}
	for n, p := range []point{{27, 11}, {28, 12}, {28, 13}, {29, 10}, {29, 14}, {30, 15}, {30, 9}, {31, 16}} {
		if n < k/12*2+kit.Btoi(k%12 >= 5)*2 {
			c.dot(p.x, p.y, ansi.RGB{70, 40, 34})
		}
	}
	if since := k%12 - 5; since >= 0 && since < 4 { // stars
		for _, p := range []point{{-1, -2}, {-2, 0}, {-1, 2}, {0, -3}} {
			c.dot(25+p.x*(since+1)/2, 9+p.y*(since+1)/2, gold)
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
			for y := ArtTop; y < ArtH-1; y++ {
				c.glass(x, y, ansi.RGB{255, 246, 205}, kit.Round(strength))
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
			colour := ansi.Lerp(ansi.RGB{244, 236, 214}, ansi.RGB{176, 160, 130}, math.Max(0, across)*0.7)
			if (x*7+y*5)%23 == 0 {
				colour = ansi.RGB{150, 190, 170}
			}
			switch {
			case k < 26:
				if y == rim(x) && float64(x-3) < float64(k-6)*1.1 {
					colour = ansi.RGB{120, 104, 84}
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
	dot := func(x, y int, colour ansi.RGB) {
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
		colour ansi.RGB
	}{{28, 18, blue}, {28, 11, blue}, {33, 10, pink}, {28, 3, ansi.Green}} {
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
		c.dot(28, 3, ansi.Green)
	}
	c.reach(max(y+2, min(16, tip)))
}

// review goes through a diff with a red pen, line by line: a remark on one of them, ticks for the rest, and a stamp.
func (c *canvas) review(k int) {
	added, removed, green := ansi.RGB{176, 226, 184}, ansi.RGB{246, 186, 182}, inkGreen
	c.rect(25, 1, 11, 20, bright)
	c.rect(26, 2, 9, 18, paper)
	const remark = 2 // the line that he has something to say about
	at, moment := k/7, k%7
	for n, l := range []struct {
		back   ansi.RGB
		length int
	}{{removed, 4}, {added, 5}, {added, 3}, {paper, 4}, {added, 5}} {
		y := 3 + 3*n
		c.rect(26, y, 9, 2, l.back)
		c.rect(27, y, l.length, 1, ansi.Lerp(l.back, ansi.Black, 0.5))
		if n > at || n == at && moment < 5 {
			continue
		}
		if n == remark { // underlined
			c.rect(27, y+1, 5, 1, redCloth)
			c.rect(33, y, 1, 1, redCloth)
			continue
		}
		c.dot(32, y, green)
		c.dot(33, y+1, green)
		c.dot(34, y, green)
	}
	if at < 5 { // the pen goes along the line
		y := 4 + 3*at
		c.pen(27+min(5, moment), y, redCloth)
		return
	}
	switch { // the stamp comes down, and goes up again
	case k < 38:
		c.reach(8)
		c.rect(27, 4, 7, 2, wood)
		c.rect(29, 1, 3, 3, darkWood)
		for i := range 3 {
			c.dot(24+i, 7-i, darkWood)
		}
	case k < 40:
		c.reach(9)
		c.rect(27, 9, 7, 2, wood)
		c.rect(29, 6, 3, 3, darkWood)
		c.rect(24, 9, 3, 1, darkWood)
	default:
		c.reach(12)
		c.rect(26, 6, 9, 9, green)
		c.rect(27, 7, 7, 7, paper)
		for _, p := range []point{{28, 10}, {29, 11}, {30, 12}, {31, 11}, {32, 10}, {33, 9}} {
			c.rect(p.x, p.y-1, 1, 2, green)
		}
	}
}

// flag is waved to get your attention; one wave takes so many frames.
func (c *canvas) flag(k, y, wave int, cloth ansi.RGB) {
	turn := float64(k%wave) / float64(wave) * (2 * math.Pi)
	c.reach(y + 2 - kit.Round(math.Sin(turn)))
	top, bottom := y-8, c.hand+3
	lean := 0.5 + 2.5*math.Sin(turn)
	pole := func(yy int) int { // it turns in his hand
		return 24 + kit.Round(lean*float64(max(0, c.hand-yy))/float64(c.hand-top))
	}
	for yy := top; yy <= bottom; yy++ {
		c.dot(pole(yy), yy, wood)
	}
	c.dot(pole(top), top-1, gold)
	ripple := func(i int) float64 { return math.Sin(float64(i)*0.8 - turn) } // runs along the cloth
	down := func(i int) int { return kit.Round(ripple(i) * float64(i) / 6) } // more at its loose end
	for i := range 8 {
		for j := range 7 {
			c.dot(pole(top+j)+1+i, top+j+down(i), ansi.Lerp(cloth, ansi.Black, 0.12-0.12*ripple(i)))
		}
	}
	for _, j := range []int{1, 2, 3, 5} { // an exclamation mark, which stays upright
		c.rect(pole(top+3)+4, top+j+down(4), 2, 1, eyeC)
	}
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
			colour := ansi.RGB{206, 226, 238}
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
	c.rect(24, 15, 12, 2, ansi.RGB{176, 124, 78})
	c.rect(24, 16, 12, 1, wood)
	c.rect(24, 17, 2, 5, darkWood)
	c.rect(34, 17, 2, 5, darkWood)
	second, blow, swing := k/24, k%24/8, k%8
	hits := swing == 5 || swing == 6
	nail, top := []int{29, 32}[second], 15-[]int{5, 4, 2, 1}[blow+kit.Btoi(hits || swing == 7)]
	if second > 0 {
		c.dot(29, 14, silver)
	}
	c.rect(nail, top, 1, 15-top, silver)
	handle := ansi.RGB{204, 160, 100}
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
	pipe, light, dark := ansi.RGB{128, 142, 158}, ansi.RGB{176, 190, 204}, ansi.RGB{92, 104, 120}
	c.rect(30, ArtTop, 4, ArtH-ArtTop, pipe)
	c.rect(30, ArtTop, 1, ArtH-ArtTop, light)
	c.rect(33, ArtTop, 1, ArtH-ArtTop, dark)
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
		c.rect(x, kit.Round(float64(c.hand)+float64((10-c.hand)*(x-23))/5), 1, 2, ansi.RGB{214, 72, 60})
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
