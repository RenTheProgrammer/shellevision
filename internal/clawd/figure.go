package clawd

import (
	"github.com/RenTheProgrammer/shellevision/internal/ansi"
	"github.com/RenTheProgrammer/shellevision/internal/kit"
)

// cell is a place on him: in the colour of his body or hat, which the rare tiers paint, or in one of its own.
type cell struct {
	layer  int // ownColour, bodyColour or hatColour
	colour ansi.RGB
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
func (f figure) own(x, y, w, h int, colour ansi.RGB) { f.rect(x, y, w, h, cell{colour: colour}) }

// both draws the same on his left and right.
func (f figure) both(x, y, w, h int, shade float64) {
	f.body(x, y, w, h, shade)
	f.body(artW-x-w, y, w, h, shade)
}

// face looks a little towards where he walks.
func (f figure) face(p Pose, y int, happy, asleep bool, things picture) {
	his, k, mood := p.His, p.K, p.Mood
	drop := func(x, yy int, colour ansi.RGB) { things[point{x, yy}] = RGBA{colour[0], colour[1], colour[2], 255} }
	yawns, sneezes := mood == "tired" && 24 <= k && k < 36, mood == "sneeze" && 4 <= k && k < 18
	closed := asleep || 42 <= k && k < 45 || yawns || sneezes || p.Mode == "stuck" && k%12 >= 4 && k%12 < 8
	aside := kit.Btoi(mood == "glance" && 4 <= k && k < 42) // he looks at you, and winks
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
	f.glasses(his.Glasses, y, k)
	if yawns {
		f.own(12, y+7, 3, 2, eyeC)
	} else if aside > 0 && k >= 10 { // a smile
		f.own(12, y+8, 2, 1, eyeC)
		f.own(11, y+7, 1, 1, eyeC)
		f.own(14, y+7, 1, 1, eyeC)
	}
	if mood == "tired" && k%24 < 14 { // a drop runs down
		for _, p := range []point{{0, 0}, {0, 1}, {-1, 1}} {
			drop(4+p.x, y+k%24/2+p.y, ansi.RGB{140, 205, 250})
		}
	}
	if mood == "sneeze" && 12 <= k && k < 20 {
		for n := range 5 {
			drop(21+min(4, (k-12)*(n%3+1)/2), y+5+kit.FloorDiv((n-2)*(k-10), 4), ansi.RGB{214, 234, 246})
		}
	}
}

func (f figure) glasses(which string, y, k int) {
	if which == "" {
		return
	}
	rim := ansi.RGB{250, 246, 236}
	if which == "shades" {
		rim = ansi.RGB{30, 32, 44}
	}
	for _, x := range []int{7, 14} {
		if which == "shades" {
			f.own(x, y+3, 6, 4, rim)
			f.own(x+1, y+7, 4, 1, rim)
			glint := k/2 - 4 // runs across both lenses once per loop
			for j := range 4 {
				if x <= glint-j && glint-j < x+6 {
					f.own(glint-j, y+3+j, 1, 1, ansi.RGB{150, 170, 205})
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
		f.own(x+1, y+3, 4, 4, ansi.RGB{168, 208, 226})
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
		f.own(8, y-1, 10, 1, ansi.RGB{196, 138, 30})
		for _, x := range []int{9, 12, 15} {
			f.hat(x, y-2, 2, 1, 0)
		}
	case "santa":
		for j, r := range [][2]int{{13, 6}, {11, 8}, {10, 8}, {9, 9}, {8, 10}} {
			f.own(r[0], y-7+j, r[1], 1, redCloth)
			f.own(r[0]+r[1]-2, y-7+j, 2, 1, ansi.RGB{166, 30, 38})
		}
		f.own(19, y-7, 1, 2, redCloth)
		f.own(19, y-5, 3, 3, white)
		f.own(6, y-2, 14, 2, white)
		f.own(6, y-1, 14, 1, ansi.RGB{222, 226, 234})
	case "witch":
		for j, r := range [][2]int{{14, 4}, {12, 4}, {11, 5}, {10, 6}, {9, 8}} {
			f.own(r[0], y-7+j, r[1], 1, witchC)
			f.own(r[0], y-7+j, 1, 1, ansi.RGB{120, 94, 166})
		}
		f.own(9, y-2, 8, 1, ansi.RGB{240, 132, 40})
		f.own(12, y-2, 2, 1, gold)
		f.own(4, y-1, 18, 1, witchC)
	}
	return f
}

func inside(p point) bool { return 0 <= p.x && p.x < sceneW && ArtTop <= p.y && p.y < ArtH }
