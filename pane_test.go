package main

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func playing(a *act) string {
	if a == nil {
		return "-"
	}
	return fmt.Sprint(a.scene, " ", a.k)
}

func TestReactionsPlayOnce(t *testing.T) {
	for text, scene := range map[string]string{"== 3 passed in 0.1s ==": "cheering", "== 1 failed in 0.1s ==": "falling"} {
		s, a := pixels(), feed(worker("n", "running tests", 1), gave(testNow, text))
		for _, c := range []struct {
			at   float64
			want string
		}{{1, scene + " 0"}, {3.01, scene + " 24"}, {5.1, "-"}, {9, "-"}} {
			equal(t, fmt.Sprint(c.at), playing(s.act(a, testNow+c.at)), c.want)
		}
		feed(a, gave(testNow+20, text))
		equal(t, "the next run", playing(s.act(a, testNow+21)), scene+" 0")
	}
	equal(t, "old news", playing(pixels().act(feed(worker("n", "reading", 90), gave(testNow-60, "== 3 passed in 0.1s ==")), testNow)), "-")
	equal(t, "idle", playing(pixels().act(worker("n", "reading", 700), testNow)), "sleeping -1")
}

func TestReactionsTakeTurns(t *testing.T) {
	todos := func(states ...string) string {
		var list []any
		for _, s := range states {
			list = append(list, fields{"status": s})
		}
		return used(testNow, "TodoWrite", fields{"todos": list})
	}
	s, a := pixels(), feed(worker("n", "running tests", 5), gave(testNow-1, "== 3 passed in 0.1s =="))
	equal(t, "tests", playing(s.act(a, testNow)), "cheering 0")
	feed(a, todos("pending"), todos("completed"))
	equal(t, "to its end", playing(s.act(a, testNow+1)), "cheering 12")
	equal(t, "then the to-do", playing(s.act(a, testNow+4.1)), "ticking 0")
	feed(a, used(testNow+5, "SubagentHandback", nil))
	equal(t, "done wins", playing(s.act(a, testNow+5)), "waving 0")
}

func newcomer(name string, age float64) *Agent {
	a := worker(name, "reading", 0)
	a.started = testNow - age
	return a
}

func TestArrivals(t *testing.T) {
	seen := map[string]bool{}
	for i := range 20 {
		seen[playing(pixels().act(newcomer(fmt.Sprint("a", i), 1), testNow))] = true
	}
	equal(t, "entrances", fmt.Sprint(len(seen), seen["dropping in 0"], seen["hatching 0"]), "2 true true")
	equal(t, "an old one", playing(pixels().act(newcomer("n", 20), testNow)), "-")
}

func TestSpell(t *testing.T) {
	s, wizard, a, old := pixels(), mainSession("busy", typed(testNow-9, "x"), used(testNow-1, "Agent", nil)), newcomer("a", 1), newcomer("old", 99)
	stranger := newcomer("stranger", 99)
	stranger.path = "/x/projects/-p/zzz/subagents/agent-stranger.jsonl"
	scene := func(at float64, who ...*Agent) string {
		s.meet(who, testNow+at)
		var out []string
		for _, a := range who {
			out = append(out, playing(s.act(a, testNow+at)))
		}
		return strings.Join(out, ", ")
	}
	equal(t, "cast", scene(0, wizard, old, stranger, a), "casting 0, -, -, appearing 0")
	equal(t, "in time", scene(2, wizard, old, a), "casting 24, -, appearing 24")
	b := newcomer("b", -3)
	equal(t, "again", scene(3, wizard, a, b), "casting 0, appearing 36, appearing 0")
	equal(t, "over", scene(8, wizard, a, b), "-, -, -")
	lacks(t, scene(0, newcomer("alone", 1)), "appearing") // nobody there to cast it
}

func TestGoodbye(t *testing.T) {
	s := pixels()
	gone, near, far := feed(worker("gone", "reading", 1), used(testNow-1, "SubagentHandback", nil)), worker("near", "reading", 2), worker("far", "reading", 3)
	greets := func(a *Agent, at float64) string {
		s.meet([]*Agent{gone, near, far}, testNow+at)
		return playing(s.act(a, testNow+at))
	}
	equal(t, "near", greets(near, 0), "greeting 0")
	equal(t, "near", greets(near, 1), "greeting 12")
	equal(t, "far", greets(far, 1), "-")
	equal(t, "later", greets(near, 2.1), "-")
	v := view{agents: []*Agent{near, gone}, opts: testOptions(pixels())}
	for _, c := range []struct {
		at    float64
		there bool
	}{{0, true}, {3.9, true}, {4.1, false}} { // he stays until he has waved
		swap(t, &now, func() float64 { return testNow + c.at })
		equal(t, fmt.Sprint(c.at), strings.Contains(strip(v.frame(80, 999, 0)), "gone"), c.there)
	}
}

func TestMoods(t *testing.T) {
	swap(t, &moment, func(string, int) string { return "" })
	s := pixels()
	mood, _ := s.mood(newcomer("n", 3500), testNow, 1)
	equal(t, "fresh", mood, "")
	mood, _ = s.mood(newcomer("n", 3700), testNow, 1)
	equal(t, "tired", mood, "tired")
	waits := mainSession("idle", typed(testNow-9999, "x"), used(testNow-9000, "Read", nil))
	mood, _ = s.mood(waits, testNow, 1)
	equal(t, "a waiting session isn't tired", mood, "")
	equal(t, "but falls asleep", playing(s.act(waits, testNow)), "sleeping -1")
	at(t, testNow)
	for _, c := range []struct {
		phase string
		age   float64
		k     int
	}{{"running tests", 5, 15}, {"running tests", 40, 30}, {"checking", 40, 15}} { // a long test run is twice as fast
		s := pixels()
		s.clock = 10
		clawd(worker("n", c.phase, c.age), 60, 10, green, testOptions(s), nil, testNow)
		for key := range s.known {
			equal(t, c.phase, key.k, c.k)
		}
	}
}

func TestImagesAreSentOnce(t *testing.T) {
	at(t, testNow)
	swap(t, &moment, func(string, int) string { return "" })
	s, a, sent := pixels(), worker("n", "reading", 1), 0
	for i := range 900 {
		s.clock = float64(i) / 3
		_, g := s.flush(card(a, 60, testNow, i/3, testOptions(s), 0), 99)
		sent += strings.Count(g, "a=t,")
		equal(t, "on the screen", len(s.live), 1)
	}
	equal(t, "sent", sent, len(s.known))
	if sent > 2*loop {
		t.Error(sent)
	}
	_, g := s.flush([]string{"nothing"}, 99)
	contains(t, g, "a=d,d=i")
	s.measure(window{40, 100, 1000, 800})
	_, g = s.flush(nil, 0)
	equal(t, "deleted after a resize", strings.Count(g, "a=d,d=I"), sent)
	equal(t, "new cell", fmt.Sprint(s.cellW, s.cellH), "10 20")
	s.measure(window{40, 100, 0, 0})
	equal(t, "no pixels known", s.cellW, 0)
}

func TestDrawsImages(t *testing.T) {
	for answer, want := range map[string]bool{"\x1b_Gi=31;OK\x1b\\\x1b[?62;c": true, "\x1b[?1;2c": false} {
		r, w, _ := os.Pipe()
		_, _ = w.WriteString(answer)
		null, _ := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
		equal(t, fmt.Sprintf("%q", answer), drawsImages(int(r.Fd()), null), want)
	}
}

func TestEveryPictureFits(t *testing.T) {
	scenes := []string{"running tests", "writing code", "writing tests", "checking", "reading", "starting", "working", "plumbing", "searching the web", "searching code", "git", "building", "waiting", waitingForYou, waitingForAgents,
		"cheering", "falling", "waving", "greeting", "dropping in", "hatching", "casting", "appearing", "ticking", "sleeping"}
	hatNames, glassNames := []string{"", "santa", "witch"}, []string{""}
	for _, h := range hats {
		hatNames = append(hatNames, h.name)
	}
	for _, g := range glasses {
		glassNames = append(glassNames, g.name)
	}
	for n, scene := range scenes {
		frames := map[string]bool{}
		for k := range loop {
			frames[hash(pose{Look{species: "classic"}, "", k, scene, orange, green, ""}.draw().scaled(artWidth(scene), 1, false, artTop))] = true
		}
		if len(frames) < 2 {
			t.Errorf("%s hardly moves: %d pictures", scene, len(frames))
		}
		for i, h := range heads {
			for j, hat := range hatNames {
				p := pose{Look{species: h.name, hat: hat, glasses: glassNames[j%4], legs: i % 3, eyes: j % 4, arms: i % 3}, append(tiers, "")[(i+j)%4], 0, scene, orange, green, append(moments, "tired", "")[(n+j)%5]}
				for p.k = (n + i + j) % 5; p.k < loop; p.k += 5 {
					for at, c := range p.draw() {
						if at.x < 0 || at.x >= artWidth(scene) || at.y < artTop || at.y >= artH || min(c[0], c[1], c[2], c[3]) < 0 || max(c[0], c[1], c[2], c[3]) > 255 {
							t.Fatal(p, at, c)
						}
					}
				}
			}
		}
	}
}

var bigTitle = regexp.MustCompile("\x1b]66;s=2;(.*?)\x07")

func TestFitsEverySize(t *testing.T) {
	at(t, testNow)
	phases := []string{"reading", "running tests", "checking", "writing code", "working"}
	for _, w := range []int{24, 30, 41, 46, 60, 80, 109, 111, 200, 320} {
		for _, h := range []int{3, 6, 10, 16, 23, 24, 40, 90} {
			for _, n := range []int{0, 1, 3, 7} {
				for variant := range 3 {
					o := testOptions(nil)
					o.clawd = variant != 1
					if variant == 2 {
						o.clawdSize = "large"
					}
					v := view{sessions: []*Agent{mainSession("busy", typed(testNow-9, "please fix"), used(testNow-2, "Read", nil))}, project: "/p/a-long-project-name", big: variant == 2, opts: o}
					for i := range n {
						v.agents = append(v.agents, worker(fmt.Sprint("job", i), phases[i%5], 1))
					}
					text := bigTitle.ReplaceAllString(strip(v.frame(w, h, 0)), "$1$1")
					lines := strings.Split(text, "\n")
					where := fmt.Sprintf("%dx%d, %d agents, variant %d", w, h, n, variant)
					if len(lines) > h {
						t.Errorf("%s: %d lines", where, len(lines))
					}
					seen := 1
					for i := range n {
						seen += b2i(strings.Contains(text, fmt.Sprint("job", i)))
					}
					if _, more, ok := strings.Cut(text, "… "); ok && strings.Contains(more, " more") {
						var hidden int
						_, _ = fmt.Sscanf(text[strings.LastIndex(text, "… ")+len("… "):], "%d more", &hidden)
						seen += hidden
					}
					if h > 3 && seen != n+1 {
						t.Errorf("%s: %d cards:\n%s", where, seen, text)
					}
					for _, l := range lines {
						if length(l) > w || strings.Count(l, "╭") != strings.Count(l, "╮") || strings.Count(l, "│")%2 != 0 {
							t.Errorf("%s: %q", where, l)
						}
					}
				}
			}
		}
	}
}

func TestPlacesStay(t *testing.T) {
	at(t, testNow)
	v := view{opts: testOptions(nil)}
	for i := range 4 {
		a := worker(fmt.Sprint("job", i), "reading", float64(4-i))
		a.started = testNow - 100 + float64(i)
		v.agents = append(v.agents, a)
	}
	order := func() string {
		return fmt.Sprint(regexp.MustCompile(`job\d`).FindAllString(strip(v.frame(80, 999, 0)), -1))
	}
	first := order()
	v.agents[2].lastTS = testNow
	slices.Reverse(v.agents)
	equal(t, "order", order(), first)
	equal(t, "order", first, "[job0 job1 job2 job3]")
}

func TestSideBySide(t *testing.T) {
	at(t, testNow)
	s := pixels()
	v := view{opts: testOptions(s), sessions: []*Agent{mainSession("busy", typed(testNow-9, "x"))}}
	for i := range 3 {
		v.agents = append(v.agents, worker(fmt.Sprint("job", i), "reading", 1))
	}
	for _, c := range []struct{ w, h, columns int }{{200, 18, 4}, {70, 40, 1}} {
		_, g := s.flush(v.frame(c.w, c.h, 0), c.h)
		columns := map[int]bool{}
		at := regexp.MustCompile(`\x1b\[\d+;(\d+)H\x1b_Ga=p`).FindAllStringSubmatch(g, -1)
		for _, m := range at {
			columns[atoi(m[1])/(c.w/c.columns)] = true
		}
		equal(t, fmt.Sprint(c), fmt.Sprint(len(at), len(columns)), fmt.Sprint(4, c.columns))
	}
	_, g := s.flush(v.frame(70, 8, 0), 8)
	equal(t, "no room for images", strings.Count(g, "a=p,"), 0)
}
