package dashboard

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

	"github.com/RenTheProgrammer/shellevision/internal/ansi"
	"github.com/RenTheProgrammer/shellevision/internal/clawd"
	"github.com/RenTheProgrammer/shellevision/internal/kit"
	"github.com/RenTheProgrammer/shellevision/internal/terminal"
	"github.com/RenTheProgrammer/shellevision/internal/transcript"
)

const maxImages = 1500 // then they are all deleted and sent again when needed

type imageKey struct {
	clawd.Pose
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
	window       terminal.Window
	Clock        float64 // the tick, with fractions
	known        map[imageKey]int
	Live         map[shownImage]bool // on the screen now
	agents       map[string]int      // agent id -> its placement number
	acts         map[string]struct { // agent id -> the last thing he reacted to, and when that began
		what  event
		begun float64
	}
	summoned  map[string]string // agent id -> the id of the main session whose card is shown too
	casting   map[string]int    // session id -> the art frame of his spell
	receiving map[string]int    // the same, of the report he gets
	greeter   string            // the id of who waves back at one who leaves, and his art frame
	greets    int
	pending   []string
	packer    *zlib.Writer // kept, because setting one up is most of the work
}

// NewSprites starts with an empty screen.
func NewSprites() *Sprites {
	s := &Sprites{packer: zlib.NewWriter(nil), known: map[imageKey]int{}, Live: map[shownImage]bool{}, agents: map[string]int{}}
	s.acts = map[string]struct {
		what  event
		begun float64
	}{}
	return s
}

// act is what he does instead of his work, or nil. A reaction starts when it is first seen here and plays once, to its
// end unless he is done. Old news gets none.
func (s *Sprites) act(a *transcript.Agent, now float64) *act {
	if k, casts := s.casting[a.ID]; casts {
		return &act{"casting", k}
	}
	if k, gets := s.receiving[a.ID]; gets {
		return &act{"receiving", k}
	}
	status := a.Status(now)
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
		goodbye := "waving"
		if s.summoned[a.ID] != "" {
			goodbye = "handing over"
		}
		add(event{goodbye, a.LastSeen})
	} else {
		if a.Started != 0 && !a.Main { // a session's next turn is no arrival
			entrance := []string{"dropping in", "hatching"}[kit.Digest("arrival", a.ID)%2]
			if s.summoned[a.ID] != "" {
				entrance = "appearing"
			}
			add(event{entrance, a.Started})
		}
		if a.Ticked != 0 {
			add(event{"ticking", a.Ticked})
		}
		if a.Stuck != 0 { // before a failed test, which may be the reason
			add(event{"stuck", a.Stuck})
		}
		if a.Verdict != nil {
			scene := "falling"
			if a.Verdict.Passed {
				scene = "cheering"
			}
			add(event{scene, a.Verdict.At})
		}
	}
	did := s.acts[a.ID]
	if newest.scene != "" && newest != did.what && (status == "done" || now-did.begun >= clawd.Loop/12.0) {
		did.what, did.begun = newest, 0
		if now-newest.at < 15 {
			did.begun = now
		}
		s.acts[a.ID] = did
	}
	if k := int((now - did.begun) * 12); did.what.scene != "" && k < clawd.Loop {
		return &act{did.what.scene, k}
	}
	if s.greeter == a.ID && status == "running" {
		return &act{"greeting", s.greets}
	}
	if status == "waiting" && !a.NeedsAnswer() && a.LastSeen != 0 && now-a.LastSeen > 600 { // nobody answers
		return &act{"sleeping", -1}
	}
	return nil
}

// relate finds out which agents belong to a main session that has a card, also of those that are not shown any more.
func (s *Sprites) relate(sessions, agents []*transcript.Agent) {
	s.summoned = map[string]string{}
	for _, main := range sessions {
		for _, a := range agents {
			if strings.Contains(a.Path, "/"+main.ID+"/") {
				s.summoned[a.ID] = main.ID
			}
		}
	}
}

// meet lets agents react to each other. While someone waves goodbye, the nearest running agent below him waves back.
// And a main session casts the spell that its new agents appear by, and gets the reports of those that are done.
func (s *Sprites) meet(shown []*transcript.Agent, now float64) {
	s.greeter, s.casting, s.receiving = "", map[string]int{}, map[string]int{}
	newest := func(of map[string]int, a *transcript.Agent, k int) { // of several, the newest counts
		owner := s.summoned[a.ID]
		if was, busy := of[owner]; !busy || k < was {
			of[owner] = k
		}
	}
	for i, a := range shown {
		does := s.act(a, now)
		if does == nil {
			continue
		}
		if kit.Among(does.scene, "waving", "handing over") && does.k < 24 {
			s.greeter = ""
			for _, below := range shown[i+1:] {
				if below.Status(now) == "running" {
					s.greeter, s.greets = below.ID, does.k
					break
				}
			}
		}
		switch does.scene {
		case "appearing":
			newest(s.casting, a, does.k)
		case "handing over":
			newest(s.receiving, a, does.k)
		}
	}
}

// otherJob: work without a scene of its own alternates between two jobs, three loops (12 seconds) each.
func (s *Sprites) otherJob(a *transcript.Agent) bool {
	return (kit.Digest("job", a.ID)+uint64(int(s.Clock*1.5)/clawd.Loop/3))%2 == 1
}

// mood is what shows besides his work, and the art frame.
func (s *Sprites) mood(a *transcript.Agent, now, pace float64) (string, int) {
	beat := int(s.Clock * 1.5 * pace)
	mood := clawd.Moment(a.ID, beat/clawd.Loop)
	if mood == "" && a.Status(now) == "running" && a.Started != 0 && now-a.Started > clawd.TiredAfter {
		mood = "tired"
	}
	return mood, beat % clawd.Loop
}

// Measure looks at the window. After a change of size everything is drawn again.
func (s *Sprites) Measure(w terminal.Window) {
	if w == s.window && len(s.known) <= maxImages {
		return
	}
	s.Forget()
	s.window, s.cellW, s.cellH = w, 0, 0
	if w.Rows > 0 && w.Cols > 0 && w.Width >= w.Cols && w.Height >= w.Rows {
		s.cellW, s.cellH = w.Width/w.Cols, w.Height/w.Rows
	}
}

// scale is the screen pixels per art pixel: with a hat he is about as tall as the text version with one.
func (s *Sprites) scale(size string) int {
	rows := 3
	if size == "large" {
		rows = 4
	}
	return max(1, kit.Round(float64(rows*s.cellH)/clawd.ArtH))
}

// room is how many columns he takes, with what he works at.
func (s *Sprites) room(size, scene string) int {
	return int(math.Ceil(float64(clawd.ArtWidth(scene)*s.scale(size)) / float64(s.cellW)))
}

// place gives the mark for one Clawd who stands on the last of his rows; between: how far he is into the next column.
func (s *Sprites) place(id string, p clawd.Pose, right bool, between float64, rows int, size string) string {
	scale := s.scale(size)
	if p.K < 0 {
		p.K = int(s.Clock*1.5) % clawd.Loop
	}
	p.His.Extra = 0
	top := max(clawd.ArtTop, clawd.ArtH-(rows+1)*s.cellH/scale) // at most into the blank line above him
	key := imageKey{p, scale, right, top}
	number, known := s.known[key]
	if !known {
		number = len(s.known) + 1
		s.known[key] = number
		width := clawd.ArtWidth(p.Mode)
		var packed bytes.Buffer
		z := s.packer
		z.Reset(&packed)
		_, _ = z.Write(p.Draw().Scaled(width, scale, !right, top))
		_ = z.Close()
		data := base64.StdEncoding.EncodeToString(packed.Bytes())
		about := fmt.Sprintf("a=t,f=32,o=z,s=%d,v=%d,i=%d,", width*scale, (clawd.ArtH-top)*scale, number)
		for len(data) > 0 {
			n := min(4096, len(data))
			s.pending = append(s.pending, fmt.Sprintf("\x1b_G%sq=2,m=%d;%s\x1b\\", about, kit.Btoi(n < len(data)), data[:n]))
			data, about = data[n:], ""
		}
	}
	if s.agents[id] == 0 {
		s.agents[id] = len(s.agents) + 1
	}
	above := rows*s.cellH - (clawd.ArtH-top)*scale
	return fmt.Sprintf("\x1b_G%d,%d,%d,%d,%d\x1b\\", number, s.agents[id], int(between*float64(s.cellW)), above, rows)
}

var (
	mark    = regexp.MustCompile(`\x1b_G(\d+),(\d+),(\d+),(-?\d+),(\d+)\x1b\\`)
	anyMark = regexp.MustCompile(`\x1b_G[^\x1b]*\x1b\\`)
)

// Flush gives the lines without marks, and what to write after them to show the images there and remove the others.
func (s *Sprites) Flush(lines []string, height int) ([]string, string) {
	clean, live := make([]string, 0, len(lines)), map[shownImage]bool{}
	graphics := s.pending
	for row, line := range lines {
		if !strings.Contains(line, "\x1b_G") {
			clean = append(clean, line)
			continue
		}
		for _, m := range mark.FindAllStringSubmatchIndex(line, -1) {
			n := func(i int) int { return kit.Atoi(line[m[2*i]:m[2*i+1]]) }
			image, x, above, rows := shownImage{n(1), n(2)}, n(3), n(4), n(5)
			at := row*s.cellH + above
			down, y := kit.FloorDiv(at, s.cellH), kit.Mod(at, s.cellH)
			if down < 0 || row+rows > height {
				continue
			}
			live[image] = true
			graphics = append(graphics, fmt.Sprintf("\x1b[%d;%dH\x1b_Ga=p,i=%d,p=%d,X=%d,Y=%d,C=1,z=1,q=2\x1b\\",
				down+1, ansi.VisibleLen(line[:m[0]])+1, image.image, image.placement, x, y))
		}
		clean = append(clean, anyMark.ReplaceAllString(line, ""))
	}
	var gone []shownImage
	for image := range s.Live {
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
	s.pending, s.Live = nil, live
	return clean, strings.Join(graphics, "")
}

// Forget deletes every image, with the next flush.
func (s *Sprites) Forget() {
	s.pending = nil
	for number := 1; number <= len(s.known); number++ {
		s.pending = append(s.pending, fmt.Sprintf("\x1b_Ga=d,d=I,i=%d,q=2\x1b\\", number))
	}
	clear(s.known)
	clear(s.Live)
}
