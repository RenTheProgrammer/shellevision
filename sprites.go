package main

import (
	"bytes"
	"cmp"
	"compress/zlib"
	"encoding/base64"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
)

const maxImages = 1500 // then they are all deleted and sent again when needed

type window struct{ rows, cols, width, height int }

type imageKey struct {
	pose
	scale int
	right bool
	top   int
}

type shownImage struct{ image, placement int }

type event struct {
	scene string
	at    float64
}

type act struct {
	scene string
	k     int // the art frame, or -1 for a scene that goes on
}

// Sprites are the images in the terminal. clawd() marks their places in its lines; flush turns the marks into graphics.
type Sprites struct {
	cellW, cellH int // a character's size in screen pixels; 0: unknown, so draw text
	window       window
	clock        float64 // the tick, with fractions
	known        map[imageKey]int
	live         map[shownImage]bool // on the screen now
	agents       map[string]int      // agent id -> its placement number
	acts         map[string]struct { // agent id -> the last thing he reacted to, and when that began
		what  event
		begun float64
	}
	summoned map[string]string // agent id -> the id of the main session whose card is shown too
	casting  map[string]int    // session id -> the art frame of his spell
	greeter  string            // the id of who waves back at one who leaves, and his art frame
	greets   int
	pending  []string
	packer   *zlib.Writer // kept, because setting one up is most of the work
}

func newSprites() *Sprites {
	s := &Sprites{packer: zlib.NewWriter(nil), known: map[imageKey]int{}, live: map[shownImage]bool{}, agents: map[string]int{}}
	s.acts = map[string]struct {
		what  event
		begun float64
	}{}
	return s
}

// act is what he does instead of his work, or nil. A reaction starts when it is first seen here and plays once, to its
// end unless he is done. Old news gets none.
func (s *Sprites) act(a *Agent, now float64) *act {
	if k, casts := s.casting[a.id]; casts {
		return &act{"casting", k}
	}
	status := a.status(now)
	if status == "idle" {
		return &act{"sleeping", -1}
	}
	var newest event
	add := func(e event) {
		if newest.scene == "" || e.at > newest.at {
			newest = e
		}
	}
	if status == "done" {
		add(event{"waving", a.lastTS})
	} else {
		if a.started != 0 && !a.main { // a session's next turn is no arrival
			entrance := []string{"dropping in", "hatching"}[digest("arrival", a.id)%2]
			if s.summoned[a.id] != "" {
				entrance = "appearing"
			}
			add(event{entrance, a.started})
		}
		if a.ticked != 0 {
			add(event{"ticking", a.ticked})
		}
		if a.verdict != nil {
			scene := "falling"
			if a.verdict.passed {
				scene = "cheering"
			}
			add(event{scene, a.verdict.at})
		}
	}
	did := s.acts[a.id]
	if newest.scene != "" && newest != did.what && (status == "done" || now-did.begun >= loop/12.0) {
		did.what, did.begun = newest, 0
		if now-newest.at < 15 {
			did.begun = now
		}
		s.acts[a.id] = did
	}
	if k := int((now - did.begun) * 12); did.what.scene != "" && k < loop {
		return &act{did.what.scene, k}
	}
	if s.greeter == a.id && status == "running" {
		return &act{"greeting", s.greets}
	}
	if status == "waiting" && a.lastTS != 0 && now-a.lastTS > 600 { // nobody answers
		return &act{"sleeping", -1}
	}
	return nil
}

// meet lets agents react to each other. While someone waves goodbye, the nearest running agent below him waves back.
// And a main session casts the spell that its new agents appear by.
func (s *Sprites) meet(shown []*Agent, now float64) {
	s.greeter, s.casting, s.summoned = "", map[string]int{}, map[string]string{}
	for _, main := range shown {
		for _, a := range shown {
			if main.main && strings.Contains(a.path, "/"+main.id+"/") {
				s.summoned[a.id] = main.id
			}
		}
	}
	for i, a := range shown {
		does := s.act(a, now)
		if does == nil {
			continue
		}
		if does.scene == "waving" && does.k < 24 {
			s.greeter = ""
			for _, below := range shown[i+1:] {
				if below.status(now) == "running" {
					s.greeter, s.greets = below.id, does.k
					break
				}
			}
		}
		if does.scene == "appearing" { // of several, the newest counts
			owner := s.summoned[a.id]
			if k, casts := s.casting[owner]; !casts || does.k < k {
				s.casting[owner] = does.k
			}
		}
	}
}

// otherJob: work without a scene of its own alternates between two jobs, three loops (12 seconds) each.
func (s *Sprites) otherJob(a *Agent) bool {
	return (digest("job", a.id)+uint64(int(s.clock*1.5)/loop/3))%2 == 1
}

// mood is what shows besides his work, and the art frame.
func (s *Sprites) mood(a *Agent, now, pace float64) (string, int) {
	beat := int(s.clock * 1.5 * pace)
	mood := moment(a.id, beat/loop)
	if mood == "" && a.status(now) == "running" && a.started != 0 && now-a.started > tiredAfter {
		mood = "tired"
	}
	return mood, beat % loop
}

// measure looks at the window. After a change of size everything is drawn again.
func (s *Sprites) measure(w window) {
	if w == s.window && len(s.known) <= maxImages {
		return
	}
	s.forget()
	s.window, s.cellW, s.cellH = w, 0, 0
	if w.rows > 0 && w.cols > 0 && w.width >= w.cols && w.height >= w.rows {
		s.cellW, s.cellH = w.width/w.cols, w.height/w.rows
	}
}

// scale is the screen pixels per art pixel: with a hat he is about as tall as the text version with one.
func (s *Sprites) scale(size string) int {
	rows := 3
	if size == "large" {
		rows = 4
	}
	return max(1, round(float64(rows*s.cellH)/artH))
}

// room is how many columns he takes, with what he works at.
func (s *Sprites) room(size, scene string) int {
	return int(math.Ceil(float64(artWidth(scene)*s.scale(size)) / float64(s.cellW)))
}

// place gives the mark for one Clawd who stands on the last of his rows; between: how far he is into the next column.
func (s *Sprites) place(id string, p pose, right bool, between float64, rows int, size string) string {
	scale := s.scale(size)
	if p.k < 0 {
		p.k = int(s.clock*1.5) % loop
	}
	p.his.extra = 0
	top := max(artTop, artH-(rows+1)*s.cellH/scale) // at most into the blank line above him
	key := imageKey{p, scale, right, top}
	number, known := s.known[key]
	if !known {
		number = len(s.known) + 1
		s.known[key] = number
		width := artWidth(p.mode)
		var packed bytes.Buffer
		z := s.packer
		z.Reset(&packed)
		_, _ = z.Write(p.draw().scaled(width, scale, !right, top))
		_ = z.Close()
		data := base64.StdEncoding.EncodeToString(packed.Bytes())
		about := fmt.Sprintf("a=t,f=32,o=z,s=%d,v=%d,i=%d,", width*scale, (artH-top)*scale, number)
		for len(data) > 0 {
			n := min(4096, len(data))
			s.pending = append(s.pending, fmt.Sprintf("\x1b_G%sq=2,m=%d;%s\x1b\\", about, b2i(n < len(data)), data[:n]))
			data, about = data[n:], ""
		}
	}
	if s.agents[id] == 0 {
		s.agents[id] = len(s.agents) + 1
	}
	above := rows*s.cellH - (artH-top)*scale
	return fmt.Sprintf("\x1b_G%d,%d,%d,%d,%d\x1b\\", number, s.agents[id], int(between*float64(s.cellW)), above, rows)
}

var (
	mark    = regexp.MustCompile(`\x1b_G(\d+),(\d+),(\d+),(-?\d+),(\d+)\x1b\\`)
	anyMark = regexp.MustCompile(`\x1b_G[^\x1b]*\x1b\\`)
)

// flush gives the lines without marks, and what to write after them to show the images there and remove the others.
func (s *Sprites) flush(lines []string, height int) ([]string, string) {
	clean, live := make([]string, 0, len(lines)), map[shownImage]bool{}
	graphics := s.pending
	for row, line := range lines {
		if !strings.Contains(line, "\x1b_G") {
			clean = append(clean, line)
			continue
		}
		for _, m := range mark.FindAllStringSubmatchIndex(line, -1) {
			n := func(i int) int { return atoi(line[m[2*i]:m[2*i+1]]) }
			image, x, above, rows := shownImage{n(1), n(2)}, n(3), n(4), n(5)
			at := row*s.cellH + above
			down, y := fdiv(at, s.cellH), mod(at, s.cellH)
			if down < 0 || row+rows > height {
				continue
			}
			live[image] = true
			graphics = append(graphics, fmt.Sprintf("\x1b[%d;%dH\x1b_Ga=p,i=%d,p=%d,X=%d,Y=%d,C=1,z=1,q=2\x1b\\",
				down+1, visLen(line[:m[0]])+1, image.image, image.placement, x, y))
		}
		clean = append(clean, anyMark.ReplaceAllString(line, ""))
	}
	var gone []shownImage
	for image := range s.live {
		if !live[image] {
			gone = append(gone, image)
		}
	}
	slices.SortFunc(gone, func(a, b shownImage) int {
		return cmp.Or(cmp.Compare(a.image, b.image), cmp.Compare(a.placement, b.placement))
	})
	for _, image := range gone {
		graphics = append(graphics, fmt.Sprintf("\x1b_Ga=d,d=i,i=%d,p=%d,q=2\x1b\\", image.image, image.placement))
	}
	s.pending, s.live = nil, live
	return clean, strings.Join(graphics, "")
}

// forget deletes every image, with the next flush.
func (s *Sprites) forget() {
	s.pending = nil
	for number := 1; number <= len(s.known); number++ {
		s.pending = append(s.pending, fmt.Sprintf("\x1b_Ga=d,d=I,i=%d,q=2\x1b\\", number))
	}
	clear(s.known)
	clear(s.live)
}

func (o *Options) drawsPixels() bool { return o.clawd && o.sprites != nil && o.sprites.cellW > 0 }

func (o *Options) act(a *Agent, now float64) *act {
	if !o.drawsPixels() {
		return nil
	}
	return o.sprites.act(a, now)
}
