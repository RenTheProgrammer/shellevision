package clawd

import (
	"math"

	"github.com/RenTheProgrammer/shellevision/internal/ansi"
	"github.com/RenTheProgrammer/shellevision/internal/kit"
)

// Scenes for certain tools and certain kinds of agents.

var (
	cardboard     = ansi.RGB{204, 158, 102}
	darkCardboard = ansi.RGB{166, 122, 74}
	inkGreen      = ansi.RGB{36, 150, 92}
)

// pen is a line from his hand to the point where he writes.
func (c *canvas) pen(x, y int, colour ansi.RGB) {
	c.reach(max(8, min(16, y+2)))
	for i := 24; i < x; i++ {
		c.dot(i, c.hand+kit.Round(float64((y-c.hand)*(i-23))/float64(x-23)), colour)
	}
	c.dot(x, y, eyeC)
}

// parcel is a commit: the files go in, the box is closed and taped, and it gets a label.
func (c *canvas) parcel(k int) {
	const left, top, wide = 25, 13, 10
	if k < 18 { // three files, one after the other
		n, since := k/6, k%6
		y := 4 + since*2
		c.rect(28, y, 5, 6, []ansi.RGB{paper, blue, pink}[n])
		c.rect(29, y+1, 3, 1, steel)
		c.rect(29, y+3, 2, 1, steel)
		c.reach(max(8, min(16, y+2)))
		c.rect(24, c.hand, 4, 1, bright)
	}
	c.rect(left, top, wide, 9, cardboard)
	c.rect(left, top+8, wide, 1, darkCardboard)
	c.rect(left+wide-1, top, 1, 9, darkCardboard)
	switch {
	case k < 18: // open flaps
		for i := range 2 {
			c.dot(left-1-i, top-1+i, darkCardboard)
			c.dot(min(35, left+wide+i), top-1+i, darkCardboard)
		}
	case k < 22:
		c.rect(left, top-2, 1, 2, darkCardboard)
		c.rect(left+wide-1, top-2, 1, 2, darkCardboard)
		c.reach(10)
	default:
		c.rect(left, top, wide, 1, darkCardboard)
		taped := min(wide, k-21)
		c.rect(left, top+3, taped, 2, ansi.RGB{240, 222, 170})
		if taped < wide {
			c.reach(15)
			c.rect(24, 16, taped+1, 1, steel)
			c.rect(left+taped-1, top+2, 2, 4, redCloth)
		}
	}
	if k >= 34 { // the label
		c.rect(left+2, top+1, 6, 6, paper)
		for _, p := range []point{{28, 16}, {29, 17}, {30, 16}, {31, 15}} {
			c.rect(p.x, p.y, 1, 2, inkGreen)
		}
	}
}

// rocket is a push: smoke, and up it goes.
func (c *canvas) rocket(k int) {
	c.rect(25, 21, 11, 1, steel)
	up := 0
	if k >= 14 {
		up = (k - 14) * (k - 14) / 12
	}
	shake := kit.Btoi(8 <= k && k < 18 && k%2 == 1)
	x, y := 28+shake, 4-up
	if up < 26 {
		for i, half := range []int{0, 1, 1} { // the nose
			c.rect(x+2-half, y+i, 1+2*half, 1, redCloth)
		}
		c.rect(x, y+3, 5, 11, silver)
		c.rect(x, y+3, 1, 11, white)
		c.rect(x+4, y+3, 1, 11, bright)
		c.rect(x+1, y+5, 3, 3, steel)
		c.dot(x+2, y+6, blue)
		c.rect(x+1, y+9, 3, 3, cardboard) // the parcel
		c.dot(x+2, y+10, darkCardboard)
		for _, side := range []int{x - 1, x + 5} {
			c.rect(side, y+11, 1, 4, redCloth)
		}
		c.rect(x+1, y+14, 3, 1, steel)
		if k >= 8 { // fire
			long := 2 + k%3
			if up > 0 {
				long += 2
			}
			for i := range long {
				if at := y + 15 + i; at < 21 {
					c.rect(x+1+kit.Btoi(i > 2), at, 3-2*kit.Btoi(i > 2), 1, []ansi.RGB{pale, gold, ansi.Orange, ansi.Red}[min(3, (i+k)%2+i/2)])
				}
			}
		}
	}
	if 6 <= k && k < 34 { // smoke spreads over the ground, and thins out
		for n := range 6 {
			age := (k + n*3) % 12
			far, opacity := age/2+1, 230-age*12-max(0, k-24)*9
			if opacity <= 0 {
				continue
			}
			at := 30 + far
			if n%2 == 0 {
				at = 29 - far
			}
			for i := range 2 {
				for j := range 2 {
					c.glass(at+i, 19-age/5+j, ansi.RGB{206, 206, 212}, opacity)
				}
			}
		}
	}
	switch {
	case k < 14: // the button
		c.rect(24, 17, 1, 4, steel)
		c.reach(14 + kit.Btoi(k >= 6))
		c.rect(24, 16, 1, 1, ansi.Red)
	case k >= 32: // it is a star by now
		size := kit.Btoi(k%8 < 4)
		c.dot(31, 2, pale)
		for _, p := range []point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			c.dot(31+p.x*(1+size), 2+p.y*(1+size), gold)
		}
	}
}

// phone is a call to an MCP server: it is dialled, asked something, and answers. y: the top of his head.
func (c *canvas) phone(k, y int) {
	c.rect(26, 17, 10, 1, wood)
	c.rect(27, 18, 1, 4, darkWood)
	c.rect(34, 18, 1, 4, darkWood)
	c.rect(28, 14, 7, 3, redCloth)
	c.rect(29, 13, 5, 1, redCloth)
	c.rect(30, 14, 3, 2, paper)
	dial := []point{{30, 14}, {31, 14}, {32, 14}, {32, 15}, {31, 15}, {30, 15}}[min(k, 10)/2%6]
	c.dot(dial.x, dial.y, eyeC)
	if k < 10 { // he dials
		c.rect(28, 11, 7, 1, redCloth)
		c.rect(27, 11, 2, 2, redCloth)
		c.rect(34, 11, 2, 2, redCloth)
		c.reach(14 + k/2%2)
		c.rect(24, c.hand, 5, 1, ansi.RGB{204, 104, 74})
		return
	}
	c.reach(y + 3)
	for i := range 5 { // the cord
		c.dot(24+i, y+8+(15-y-8)*i/4+i%2, bright)
	}
	c.rect(23, y+1, 2, 7, redCloth)
	c.rect(21, y+1, 2, 2, redCloth)
	c.rect(21, y+6, 2, 2, redCloth)
	bubble := paper
	if k >= 30 {
		bubble = ansi.RGB{186, 230, 196}
	}
	c.rect(26, 1, 10, 8, bubble)
	for _, corner := range []point{{26, 1}, {35, 1}, {26, 8}, {35, 8}} {
		delete(c.things, corner)
	}
	if k < 30 { // he asks
		c.dot(26, 9, bubble)
		c.dot(25, 9, bubble)
		c.rect(28, 3, min(6, (k-9)/2+1), 1, steel)
		c.rect(28, 5, max(0, min(4, (k-19)/2)), 1, steel)
		return
	}
	c.rect(31, 9, 2, 1, bubble) // and it answers
	for _, p := range []point{{28, 4}, {29, 5}, {30, 6}, {31, 5}, {32, 4}, {33, 3}}[:min(6, (k-30)/2+1)] {
		c.rect(p.x, p.y-kit.Btoi(p.y == 6), 1, 2, inkGreen)
	}
}

// whiteboard is where someone who plans draws boxes and arrows.
func (c *canvas) whiteboard(k int) {
	c.rect(26, 18, 1, 4, steel)
	c.rect(33, 18, 1, 4, steel)
	c.rect(24, 1, 12, 17, bright)
	c.rect(25, 2, 10, 15, ansi.RGB{246, 248, 250})
	type stroke struct {
		point
		colour ansi.RGB
	}
	var plan []stroke
	box := func(x, y, w int, colour ansi.RGB) {
		for i := range w {
			plan = append(plan, stroke{point{x + i, y}, colour})
		}
		plan = append(plan, stroke{point{x + w - 1, y + 1}, colour}, stroke{point{x + w - 1, y + 2}, colour})
		for i := range w - 1 {
			plan = append(plan, stroke{point{x + w - 2 - i, y + 2}, colour})
		}
		plan = append(plan, stroke{point{x, y + 1}, colour})
	}
	line := func(points ...point) {
		for _, p := range points {
			plan = append(plan, stroke{p, ansi.RGB{84, 90, 110}})
		}
	}
	box(26, 3, 4, ansi.RGB{52, 120, 220})
	line(point{31, 4}, point{32, 4}, point{32, 5}, point{32, 6})
	box(30, 8, 4, ansi.RGB{214, 72, 120})
	line(point{29, 9}, point{28, 9}, point{27, 9}, point{27, 10}, point{27, 11})
	box(26, 13, 4, inkGreen)
	drawn := min(len(plan), (k+1)*len(plan)/40)
	for _, s := range plan[:drawn] {
		c.dot(s.x, s.y, s.colour)
	}
	if drawn < len(plan) {
		at := plan[max(0, drawn-1)]
		c.pen(at.x, at.y, at.colour)
		return
	}
	c.reach(12)
	if k%6 < 4 { // that's it
		for _, p := range []point{{32, 13}, {31, 14}, {32, 14}, {33, 14}, {32, 15}} {
			c.dot(p.x, p.y, gold)
		}
	}
}

// footprints are what a detective follows, with a magnifying glass. The ground moves by under him.
func (c *canvas) footprints(k int) {
	x, y := 30, 13+[]int{0, 0, 1, 1}[k/6%4]
	c.reach(y + 1)
	for i := range 3 { // the handle
		c.dot(24+i, y+2+kit.Btoi(i == 0), wood)
	}
	for i := -4; i <= 4; i++ {
		for j := -4; j <= 4; j++ {
			switch far := i*i + j*j; {
			case far <= 10:
				c.glass(x+i, y+j, ansi.RGB{196, 228, 242}, 235)
			case far <= 18:
				c.dot(x+i, y+j, gold)
			}
		}
	}
	soil := ansi.RGB{176, 150, 116}
	for n := range 8 {
		at := n*6 - k/2 + 6
		row := 19 + n%2*2
		for i := range 2 {
			if at+i >= 23 && at+i < 36 {
				c.dot(at+i, row, soil)
			}
		}
		if near := at - x; near >= -4 && near <= 4 { // under the glass it is large
			for _, p := range []point{{-1, 1}, {0, 1}, {1, 1}, {-1, 2}, {0, 2}, {1, 2}, {-2, -1}, {0, -2}, {2, -1}} {
				if i, j := p.x+near*3/2, p.y; i*i+j*j <= 10 {
					c.dot(x+i, y+j, ansi.RGB{104, 78, 52})
				}
			}
		}
	}
	c.dot(x-2, y-2, white)
	if age := k - 30; age >= 0 && age < 14 { // a clue
		up := kit.Round(math.Max(0, 2-float64(age)))
		c.rect(29, 1+up, 2, 4, ansi.Amber)
		c.rect(29, 6+up, 2, 1, ansi.Amber)
	}
}

// television shows the checks of a pull request, which pass one by one, while he has popcorn. y: the top of his head.
func (c *canvas) television(k, y int) {
	c.dot(28, -2, bright) // the antenna
	c.dot(29, -1, bright)
	c.dot(33, -2, bright)
	c.dot(32, -1, bright)
	c.rect(26, 0, 10, 13, wood)
	c.rect(27, 1, 8, 11, ansi.RGB{22, 26, 36})
	c.rect(30, 13, 2, 7, steel)
	c.rect(28, 20, 6, 2, steel)
	for n := range 3 {
		top, passed := 2+n*3, k >= 12*(n+1)
		length := []int{3, 2, 3}[n]
		if passed {
			c.dot(27, top+1, ansi.Green)
			c.dot(28, top+2, ansi.Green)
			c.dot(29, top+1, ansi.Green)
			c.dot(30, top, ansi.Green)
			c.rect(32, top+1, length, 1, ansi.Green)
			continue
		}
		c.rect(32, top+1, length, 1, bright)
		if at := k/2 + n; k >= 12*n { // this one runs
			for i, p := range []point{{28, 0}, {29, 0}, {29, 1}, {28, 1}} {
				if i != at%4 {
					c.dot(p.x, top+p.y, ansi.Amber)
				}
			}
		} else {
			c.dot(28, top+1, steel)
		}
	}
	c.reach(y + 6)
	for x := 21; x < 26; x++ { // the bucket
		c.rect(x, y+4, 1, 6, []ansi.RGB{redCloth, paper}[x%2])
	}
	for i, x := range []int{21, 22, 23, 24, 25} {
		c.dot(x, y+3-i%2, []ansi.RGB{pale, gold}[i/2%2])
	}
	if age := k % 12; k < 38 && age < 6 { // one flies to his mouth
		c.dot(22-age, y+1+[]int{0, -1, -1, 1, 3, 5}[age], pale)
	}
}

// cloud is a deployment: he hoists two containers up into it.
func (c *canvas) cloud(k int) {
	trip, since := k/18, k%18
	c.reach(12)
	if k < 36 {
		c.reach(9 + []int{0, 1, 2, 3, 4, 2}[k%6]) // he pulls, hand over hand
		y := 17 - max(0, since-2)
		colour := []ansi.RGB{{52, 120, 220}, {226, 110, 50}}[trip]
		for yy := 6; yy < y; yy++ {
			c.dot(31, yy, bright)
		}
		c.rect(27, y, 9, 5, colour)
		for x := 28; x < 36; x += 2 { // corrugated
			c.rect(x, y+1, 1, 3, ansi.Lerp(colour, ansi.Black, 0.3))
		}
		for i := range c.hand - 5 { // his end of the rope
			c.dot(24+kit.Btoi(i < 2), 5+i, bright)
		}
	}
	for y, r := range [][2]int{{29, 3}, {27, 7}, {26, 8}, {24, 11}, {24, 12}, {24, 12}, {25, 10}} {
		colour := ansi.RGB{236, 242, 250}
		if y > 4 {
			colour = ansi.RGB{188, 204, 226}
		}
		c.rect(r[0], y-1, r[1], 1, colour)
	}
	if k >= 36 { // it is live
		for _, p := range []point{{27, 2}, {28, 3}, {29, 4}, {30, 3}, {31, 2}, {32, 1}} {
			c.rect(p.x, p.y-1, 1, 2, inkGreen)
		}
		for n, p := range []point{{26, 8}, {30, 9}, {34, 8}} {
			if (k/2+n)%3 != 0 {
				c.rect(p.x, p.y, 1, 2, gold)
			}
		}
	}
}

// circuit is a device that gets its program over a cable, and comes to life.
func (c *canvas) circuit(k int) {
	c.rect(26, 17, 10, 1, wood)
	c.rect(27, 18, 1, 4, darkWood)
	c.rect(34, 18, 1, 4, darkWood)
	c.rect(28, 4, 8, 13, ansi.RGB{30, 120, 84})
	c.rect(28, 4, 8, 1, ansi.RGB{70, 170, 124})
	c.rect(29, 16, 6, 1, gold)
	for y := 7; y < 12; y += 2 { // the chip's pins
		c.dot(29, y, silver)
		c.dot(35, y, silver)
	}
	c.rect(30, 6, 5, 7, ansi.RGB{26, 28, 36})
	c.rect(29, 14, 6, 1, ansi.RGB{18, 70, 50})
	c.reach(12)
	plugged := min(2, k/3)
	c.rect(24+plugged, 12, 2, 2, silver)
	c.rect(24, 12, plugged, 2, steel)
	for y := 14; y < 22; y++ { // the cable
		c.dot(24, y, bright)
	}
	c.rect(25, 21, 1, 1, bright)
	if k < 8 {
		return
	}
	if k < 38 {
		for n := range 3 { // the program runs up it
			if at := (k + n*4) % 12; at < 8 {
				c.dot(24, 21-at, ansi.Green)
			}
		}
		c.rect(29, 14, min(6, (k-8)/5+1), 1, ansi.Green)
		if k%4 < 2 {
			c.dot(29, 5, ansi.Amber)
		}
		return
	}
	c.rect(29, 14, 6, 1, ansi.Green)
	c.dot(29, 5, ansi.Green)
	if k%8 != 7 { // it opens its eyes, and smiles
		c.rect(31, 7, 1, 2, ansi.Green)
		c.rect(33, 7, 1, 2, ansi.Green)
	}
	for _, p := range []point{{30, 10}, {31, 11}, {32, 11}, {33, 11}, {34, 10}} {
		c.dot(p.x, p.y, ansi.Green)
	}
	for i := range 3 { // and says hello
		if (k/2+i)%3 != 0 {
			c.dot(29+i*3, 2-i%2, gold)
		}
	}
}

// typewriter is for documentation: four lines, a bell after each, and the page is done.
func (c *canvas) typewriter(k int) {
	const lineFrames = 9
	body, ink := ansi.RGB{58, 112, 128}, ansi.RGB{120, 118, 126}
	lengths := []int{4, 5, 5, 3}
	page := func(x, top, high, lines, typed int) { // the last of its lines has so many letters
		c.rect(x, top, 7, high, paper)
		for n := range lines {
			long, colour := lengths[n], ink
			if n == lines-1 {
				long = min(long, typed)
			}
			if n == 0 { // the title
				colour = ansi.RGB{52, 120, 220}
			}
			c.rect(x+1, top+1+2*n, long, 1, colour)
		}
	}
	c.rect(25, 17, 11, 1, wood)
	c.rect(26, 18, 1, 4, darkWood)
	c.rect(34, 18, 1, 4, darkWood)
	line, moment := k/lineFrames, k%lineFrames
	shift := 1 - moment*3/lineFrames // the carriage goes left, and back for the next line
	if line >= len(lengths) {
		shift = 0
	} else {
		page(27+shift, 8-2*line, 3+2*line, line+1, moment+1)
		if moment == lineFrames-1 { // ding
			c.dot(35, 8, gold)
			c.dot(34, 7, gold)
			c.dot(35, 6, gold)
		}
	}
	c.rect(25+shift, 11, 10, 1, bright)
	c.rect(26, 12, 9, 5, body)
	c.rect(26, 12, 9, 1, ansi.Lerp(body, white, 0.3))
	for row := range 2 {
		for i := range 4 {
			key := pale
			if line < len(lengths) && (k*3+1)%8 == row*4+i { // pressed
				key = ansi.Lerp(body, ansi.Black, 0.4)
			}
			c.dot(27+2*i, 14+row, key)
		}
	}
	if line < len(lengths) {
		c.reach(14 - k%2)
		c.rect(24, c.hand+1, 2, 1, ansi.RGB{186, 98, 70})
		return
	}
	c.reach(8) // he holds it up
	page(25, 0, 10, 4, 9)
	if k%6 < 4 {
		for _, p := range []point{{33, 1}, {34, 4}, {33, 8}} {
			c.dot(p.x, p.y, gold)
		}
	}
}

// easel is where a designer paints a page: a bar, a picture, text and a button, whose colour he changes in the end.
func (c *canvas) easel(k int) {
	for i := range 6 { // its legs
		c.dot(27-i/3, 16+i, wood)
		c.dot(33+i/3, 16+i, wood)
	}
	c.rect(30, 16, 1, 4, darkWood)
	c.rect(25, 0, 11, 15, bright)
	c.rect(26, 1, 9, 13, paper)
	c.rect(24, 15, 12, 1, wood)
	violet, sky, text, magenta := ansi.RGB{128, 90, 213}, ansi.RGB{150, 206, 240}, ansi.RGB{150, 148, 156}, ansi.RGB{240, 60, 140}
	for _, b := range []struct {
		x, y, w, h, from, to int
		colour               ansi.RGB
	}{{26, 1, 9, 2, 0, 7, violet}, {27, 4, 7, 4, 7, 16, sky}, {27, 9, 6, 1, 16, 20, text}, {27, 10, 4, 1, 20, 23, text}, {28, 12, 5, 2, 23, 29, inkGreen}, {28, 12, 5, 2, 31, 37, magenta}} {
		if k < b.from {
			continue
		}
		wide := min(b.w, (k-b.from+1)*b.w/(b.to-b.from))
		c.rect(b.x, b.y, wide, b.h, b.colour)
		if k < b.to { // the brush is here
			x, y := b.x+max(0, wide-1), b.y+k%b.h
			c.pen(x, y, wood)
			c.dot(x, y, ansi.Lerp(b.colour, ansi.Black, 0.25))
		}
	}
	if k >= 16 { // the picture has a sun and a hill
		c.dot(32, 5, gold)
		c.rect(28, 7, 4, 1, inkGreen)
		c.rect(29, 6, 2, 1, inkGreen)
	}
	if k < 37 {
		return
	}
	c.reach(12)
	pressed := k >= 41 && k < 44
	if pressed {
		c.rect(28, 12, 5, 2, ansi.Lerp(magenta, ansi.Black, 0.3))
	}
	for i, wide := range []int{1, 2, 3, 2} { // the pointer
		c.rect(32, 13+i+max(0, 40-k), wide, 1, eyeC)
	}
	if k >= 41 {
		for _, p := range []point{{26, 11}, {34, 11}, {30, 10}} {
			c.dot(p.x, p.y-(k-41)/3, gold)
		}
	}
}
