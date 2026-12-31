package dashboard

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/RenTheProgrammer/shellevision/internal/ansi"
	"github.com/RenTheProgrammer/shellevision/internal/clawd"
	"github.com/RenTheProgrammer/shellevision/internal/clock"
	"github.com/RenTheProgrammer/shellevision/internal/kit"
	names "github.com/RenTheProgrammer/shellevision/internal/phase"
	"github.com/RenTheProgrammer/shellevision/internal/terminal"
	"github.com/RenTheProgrammer/shellevision/internal/testkit"
	"github.com/RenTheProgrammer/shellevision/internal/transcript"
)

func playing(a *act) string {
	if a == nil {
		return "-"
	}
	return fmt.Sprint(a.scene, " ", a.k)
}

func TestReactionsPlayOnce(t *testing.T) {
	for text, scene := range map[string]string{"== 3 passed in 0.1s ==": "cheering", "== 1 failed in 0.1s ==": "falling"} {
		s, a := pixels(), feed(worker("n", "running tests", 1), testkit.Gave(testkit.TestNow, text))
		for _, c := range []struct {
			at   float64
			want string
		}{{1, scene + " 0"}, {3.01, scene + " 24"}, {5.1, "-"}, {9, "-"}} {
			testkit.Equal(t, fmt.Sprint(c.at), playing(s.act(a, testkit.TestNow+c.at)), c.want)
		}
		feed(a, testkit.Gave(testkit.TestNow+20, text))
		testkit.Equal(t, "the next run", playing(s.act(a, testkit.TestNow+21)), scene+" 0")
	}
	testkit.Equal(t, "old news", playing(pixels().act(feed(worker("n", "reading", 90), testkit.Gave(testkit.TestNow-60, "== 3 passed in 0.1s ==")), testkit.TestNow)), "-")
	testkit.Equal(t, "idle", playing(pixels().act(worker("n", "reading", 700), testkit.TestNow)), "sleeping -1")
}

func TestReactionsTakeTurns(t *testing.T) {
	todos := func(states ...string) string {
		var list []any
		for _, s := range states {
			list = append(list, testkit.Fields{"status": s})
		}
		return testkit.Used(testkit.TestNow, "TodoWrite", testkit.Fields{"todos": list})
	}
	s, a := pixels(), feed(worker("n", "running tests", 5), testkit.Gave(testkit.TestNow-1, "== 3 passed in 0.1s =="))
	testkit.Equal(t, "tests", playing(s.act(a, testkit.TestNow)), "cheering 0")
	feed(a, todos("pending"), todos("completed"))
	testkit.Equal(t, "to its end", playing(s.act(a, testkit.TestNow+1)), "cheering 12")
	testkit.Equal(t, "then the to-do", playing(s.act(a, testkit.TestNow+4.1)), "ticking 0")
	feed(a, testkit.Used(testkit.TestNow+5, "SubagentHandback", nil))
	testkit.Equal(t, "done wins", playing(s.act(a, testkit.TestNow+5)), "waving 0")
}

func newcomer(name string, age float64) *transcript.Agent {
	a := worker(name, "reading", 0)
	a.Started = testkit.TestNow - age
	return a
}

func TestArrivals(t *testing.T) {
	seen := map[string]bool{}
	for i := range 20 {
		seen[playing(pixels().act(newcomer(fmt.Sprint("a", i), 1), testkit.TestNow))] = true
	}
	testkit.Equal(t, "entrances", fmt.Sprint(len(seen), seen["dropping in 0"], seen["hatching 0"]), "2 true true")
	testkit.Equal(t, "an old one", playing(pixels().act(newcomer("n", 20), testkit.TestNow)), "-")
}

func TestSpell(t *testing.T) {
	s, wizard, a, old := pixels(), mainSession("busy", testkit.Typed(testkit.TestNow-9, "x"), testkit.Used(testkit.TestNow-1, "Agent", nil)), newcomer("a", 1), newcomer("old", 99)
	stranger := newcomer("stranger", 99)
	stranger.Path = "/x/projects/-p/zzz/subagents/agent-stranger.jsonl"
	scene := func(at float64, who ...*transcript.Agent) string {
		s.relate([]*transcript.Agent{wizard}, who)
		s.meet(who, testkit.TestNow+at)
		var out []string
		for _, a := range who {
			out = append(out, playing(s.act(a, testkit.TestNow+at)))
		}
		return strings.Join(out, ", ")
	}
	testkit.Equal(t, "cast", scene(0, wizard, old, stranger, a), "casting 0, -, -, appearing 0")
	testkit.Equal(t, "in time", scene(2, wizard, old, a), "casting 24, -, appearing 24")
	b := newcomer("b", -3)
	testkit.Equal(t, "again", scene(3, wizard, a, b), "casting 0, appearing 36, appearing 0")
	testkit.Equal(t, "over", scene(8, wizard, a, b), "-, -, -")
	s.relate(nil, []*transcript.Agent{a})
	a.Started, s.acts = testkit.TestNow, pixels().acts
	testkit.Lacks(t, playing(s.act(a, testkit.TestNow)), "appearing") // nobody there to cast it
}

func TestHandover(t *testing.T) {
	s := pixels()
	wizard, a := mainSession("busy", testkit.Typed(testkit.TestNow-99, "x"), testkit.Used(testkit.TestNow-1, "Agent", nil)), worker("a", "reading", 1)
	v := View{Sessions: []*transcript.Agent{wizard}, Agents: []*transcript.Agent{a}, Opts: testOptions(s)}
	scenes := func(at float64) string {
		testkit.Swap(t, &clock.Now, func() float64 { return testkit.TestNow + at })
		text := testkit.Strip(v.Frame(80, 99, 0))
		return testkit.Words(playing(s.act(wizard, testkit.TestNow+at)), playing(s.act(a, testkit.TestNow+at)), strings.Contains(text, "job done"))
	}
	a.TitleName = "job done"
	scenes(-1)
	feed(a, testkit.Used(testkit.TestNow, "SubagentHandback", nil))
	testkit.Equal(t, "starts", scenes(0), "receiving 0 handing over 0 true")
	testkit.Equal(t, "in time", scenes(2), "receiving 24 handing over 24 true")
	for _, at := range []float64{4.1, 5, 9, 14, 20} { // he leaves, and doesn't come back to wave
		testkit.Equal(t, "over", scenes(at), "- - false")
	}
	v.Sessions = nil
	b := worker("b", "reading", 1)
	v.Agents = []*transcript.Agent{b}
	scenes(29)
	feed(b, testkit.Used(testkit.TestNow+30, "SubagentHandback", nil))
	scenes(30)
	testkit.Equal(t, "without the main session's card", playing(s.act(b, testkit.TestNow+30)), "waving 0")
}

func TestStuckOnACard(t *testing.T) {
	testkit.At(t, testkit.TestNow)
	a, s := worker("n", "running tests", 1), pixels()
	a.Stuck = testkit.TestNow
	testkit.Equal(t, "scene", playing(s.act(a, testkit.TestNow)), "stuck 0")
	for level := range 5 {
		testkit.Contains(t, testkit.Strip(card(a, 60, testkit.TestNow, 0, testOptions(nil), level)), "✗")
	}
	testkit.Contains(t, testkit.Strip(card(a, 60, testkit.TestNow, 0, testOptions(nil), 0)), "✗ stuck")
	feed(a, testkit.Gave(testkit.TestNow, "== 1 failed in 0.1s =="))
	testkit.Equal(t, "not only the failed test", playing(pixels().act(a, testkit.TestNow)), "stuck 0")
}

func TestGoodbye(t *testing.T) {
	s := pixels()
	gone, near, far := feed(worker("gone", "reading", 1), testkit.Used(testkit.TestNow-1, "SubagentHandback", nil)), worker("near", "reading", 2), worker("far", "reading", 3)
	greets := func(a *transcript.Agent, at float64) string {
		s.meet([]*transcript.Agent{gone, near, far}, testkit.TestNow+at)
		return playing(s.act(a, testkit.TestNow+at))
	}
	testkit.Equal(t, "near", greets(near, 0), "greeting 0")
	testkit.Equal(t, "near", greets(near, 1), "greeting 12")
	testkit.Equal(t, "far", greets(far, 1), "-")
	testkit.Equal(t, "later", greets(near, 2.1), "-")
	v := View{Agents: []*transcript.Agent{near, gone}, Opts: testOptions(pixels())}
	for _, c := range []struct {
		at    float64
		there bool
	}{{0, true}, {3.9, true}, {4.1, false}} { // he stays until he has waved
		testkit.Swap(t, &clock.Now, func() float64 { return testkit.TestNow + c.at })
		testkit.Equal(t, fmt.Sprint(c.at), strings.Contains(testkit.Strip(v.Frame(80, 999, 0)), "gone"), c.there)
	}
}

func TestMoods(t *testing.T) {
	testkit.Swap(t, &clawd.Moment, func(string, int) string { return "" })
	s := pixels()
	mood, _ := s.mood(newcomer("n", 3500), testkit.TestNow, 1)
	testkit.Equal(t, "fresh", mood, "")
	mood, _ = s.mood(newcomer("n", 3700), testkit.TestNow, 1)
	testkit.Equal(t, "tired", mood, "tired")
	waits := mainSession("idle", testkit.Typed(testkit.TestNow-9999, "x"), testkit.Used(testkit.TestNow-9000, "Read", nil))
	mood, _ = s.mood(waits, testkit.TestNow, 1)
	testkit.Equal(t, "a waiting session isn't tired", mood, "")
	testkit.Equal(t, "but falls asleep", playing(s.act(waits, testkit.TestNow)), "sleeping -1")
	testkit.At(t, testkit.TestNow)
	for _, c := range []struct {
		phase string
		age   float64
		k     int
	}{{"running tests", 5, 15}, {"running tests", 40, 30}, {"checking", 40, 15}} { // a long test run is twice as fast
		s := pixels()
		s.Clock = 10
		mascot(worker("n", c.phase, c.age), 60, 10, ansi.Green, testOptions(s), nil, testkit.TestNow)
		for key := range s.known {
			testkit.Equal(t, c.phase, key.K, c.k)
		}
	}
}

func TestImagesAreSentOnce(t *testing.T) {
	testkit.At(t, testkit.TestNow)
	testkit.Swap(t, &clawd.Moment, func(string, int) string { return "" })
	s, a, sent := pixels(), worker("n", "reading", 1), 0
	for i := range 900 {
		s.Clock = float64(i) / 3
		_, g := s.Flush(card(a, 60, testkit.TestNow, i/3, testOptions(s), 0), 99)
		sent += strings.Count(g, "a=t,")
		testkit.Equal(t, "on the screen", len(s.Live), 1)
	}
	testkit.Equal(t, "sent", sent, len(s.known))
	if sent > 2*clawd.Loop {
		t.Error(sent)
	}
	_, g := s.Flush([]string{"nothing"}, 99)
	testkit.Contains(t, g, "a=d,d=i")
	s.Measure(terminal.Window{Rows: 40, Cols: 100, Width: 1000, Height: 800})
	_, g = s.Flush(nil, 0)
	testkit.Equal(t, "deleted after a resize", strings.Count(g, "a=d,d=I"), sent)
	testkit.Equal(t, "new cell", fmt.Sprint(s.cellW, s.cellH), "10 20")
	s.Measure(terminal.Window{Rows: 40, Cols: 100, Width: 0, Height: 0})
	testkit.Equal(t, "no pixels known", s.cellW, 0)
}

var bigTitle = regexp.MustCompile("\x1b]66;s=2;(.*?)\x07")

func TestFitsEverySize(t *testing.T) {
	testkit.At(t, testkit.TestNow)
	phases := []string{"reading", "running tests", "checking", "writing code", "working"}
	for _, w := range []int{24, 30, 41, 46, 60, 80, 109, 111, 200, 320} {
		for _, h := range []int{3, 6, 10, 16, 23, 24, 40, 90} {
			for _, n := range []int{0, 1, 3, 7} {
				for variant := range 3 {
					o := testOptions(nil)
					o.Clawd = variant != 1
					if variant == 2 {
						o.ClawdSize = "large"
					}
					v := View{Sessions: []*transcript.Agent{mainSession("busy", testkit.Typed(testkit.TestNow-9, "please fix"), testkit.Used(testkit.TestNow-2, "Read", nil))}, Project: "/p/a-long-project-name", Big: variant == 2, Opts: o}
					for i := range n {
						v.Agents = append(v.Agents, worker(fmt.Sprint("job", i), phases[i%5], 1))
					}
					text := bigTitle.ReplaceAllString(testkit.Strip(v.Frame(w, h, 0)), "$1$1")
					lines := strings.Split(text, "\n")
					where := fmt.Sprintf("%dx%d, %d agents, variant %d", w, h, n, variant)
					if len(lines) > h {
						t.Errorf("%s: %d lines", where, len(lines))
					}
					seen := 1
					for i := range n {
						seen += kit.Btoi(strings.Contains(text, fmt.Sprint("job", i)))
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
						if ansi.Length(l) > w || strings.Count(l, "╭") != strings.Count(l, "╮") || strings.Count(l, "│")%2 != 0 {
							t.Errorf("%s: %q", where, l)
						}
					}
				}
			}
		}
	}
}

func TestPlacesStay(t *testing.T) {
	testkit.At(t, testkit.TestNow)
	v := View{Opts: testOptions(nil)}
	for i := range 4 {
		a := worker(fmt.Sprint("job", i), "reading", float64(4-i))
		a.Started = testkit.TestNow - 100 + float64(i)
		v.Agents = append(v.Agents, a)
	}
	order := func() string {
		return fmt.Sprint(regexp.MustCompile(`job\d`).FindAllString(testkit.Strip(v.Frame(80, 999, 0)), -1))
	}
	first := order()
	v.Agents[2].LastSeen = testkit.TestNow
	slices.Reverse(v.Agents)
	testkit.Equal(t, "order", order(), first)
	testkit.Equal(t, "order", first, "[job0 job1 job2 job3]")
}

func TestSideBySide(t *testing.T) {
	testkit.At(t, testkit.TestNow)
	s := pixels()
	v := View{Opts: testOptions(s), Sessions: []*transcript.Agent{mainSession("busy", testkit.Typed(testkit.TestNow-9, "x"))}}
	for i := range 3 {
		v.Agents = append(v.Agents, worker(fmt.Sprint("job", i), "reading", 1))
	}
	for _, c := range []struct{ w, h, columns int }{{200, 18, 4}, {70, 40, 1}} {
		_, g := s.Flush(v.Frame(c.w, c.h, 0), c.h)
		columns := map[int]bool{}
		at := regexp.MustCompile(`\x1b\[\d+;(\d+)H\x1b_Ga=p`).FindAllStringSubmatch(g, -1)
		for _, m := range at {
			columns[kit.Atoi(m[1])/(c.w/c.columns)] = true
		}
		testkit.Equal(t, fmt.Sprint(c), fmt.Sprint(len(at), len(columns)), fmt.Sprint(4, c.columns))
	}
	_, g := s.Flush(v.Frame(70, 8, 0), 8)
	testkit.Equal(t, "no room for images", strings.Count(g, "a=p,"), 0)
}

func TestStrangeLinesCanBeDrawn(t *testing.T) {
	testkit.At(t, testkit.TestNow)
	a := feed(transcript.New("/x/agent-a.jsonl"), testkit.StrangeLines...)
	for level := range 5 {
		card(a, 60, testkit.TestNow, 3, testOptions(nil), level)
	}
}

func TestHeaderTellsOfAnUpdate(t *testing.T) {
	o := testOptions(nil)
	o.Newer = "v1.3.0"
	testkit.Contains(t, testkit.Strip(header(80, nil, testkit.TestNow, false, o, "", false)), "q to quit  ·  v1.3.0 is out")
	testkit.Lacks(t, testkit.Strip(header(44, nil, testkit.TestNow, false, o, "", false)), "v1.3.0")
}

func TestHeaderShowsTheVersion(t *testing.T) {
	o := testOptions(nil)
	o.Version = "v1.2.0"
	testkit.Contains(t, testkit.Strip(header(80, nil, testkit.TestNow, false, o, "", false)), "q to quit  ·  v1.2.0")
	testkit.Contains(t, testkit.Strip(header(90, nil, testkit.TestNow, false, o, "", true)), "q to quit  ·  v1.2.0")
	testkit.Lacks(t, testkit.Strip(header(44, nil, testkit.TestNow, false, o, "", false)), "v1.2.0")
	o.Newer = "v1.3.0"
	testkit.Contains(t, testkit.Strip(header(80, nil, testkit.TestNow, false, o, "", false)), "q to quit  ·  v1.2.0  ·  v1.3.0 is out")
	narrow := testkit.Strip(header(60, nil, testkit.TestNow, false, o, "", false)) // the news matters more
	testkit.Contains(t, narrow, "q to quit  ·  v1.3.0 is out")
	testkit.Lacks(t, narrow, "v1.2.0")
}

func TestHeaderAsksToReopen(t *testing.T) {
	o := testOptions(nil)
	o.Version, o.Newer, o.Replaced = "v1.2.0", "v1.3.0", true
	wide := testkit.Strip(header(90, nil, testkit.TestNow, false, o, "", false))
	testkit.Contains(t, wide, "q to quit  ·  v1.2.0  ·  updated: quit and reopen")
	testkit.Lacks(t, wide, "v1.3.0") // it may be the one just installed
	testkit.Contains(t, testkit.Strip(header(36, nil, testkit.TestNow, false, o, "", false)), "updated: quit and reopen")
	testkit.Contains(t, testkit.Strip(header(90, nil, testkit.TestNow, false, o, "", true)), "updated: quit and reopen")
	for width := 20; width < 100; width++ {
		for _, short := range []bool{false, true} {
			for _, l := range header(width, nil, testkit.TestNow, false, o, "", short) {
				if ansi.VisibleLen(l) > width {
					t.Errorf("width %d, short %v: too long: %q", width, short, l)
				}
			}
		}
	}
}

func TestWavesAFlagWhenItNeedsAnAnswer(t *testing.T) {
	testkit.At(t, testkit.TestNow)
	for _, c := range []struct {
		state string
		age   float64
		scene string
	}{{"waiting", 5, names.NeedsAnswer}, {"waiting", 70, names.StillNeedsAnswer}, {"waiting", 9000, names.StillNeedsAnswer}, {"idle", 5, names.WaitingForYou}, {"idle", 9000, "sleeping"}} {
		a, o := mainSession(c.state, testkit.Typed(testkit.TestNow-9999, "x"), testkit.Used(testkit.TestNow-c.age, "Read", nil)), testOptions(pixels())
		card(a, 60, testkit.TestNow, 0, o, 0)
		var drawn []string
		for key := range o.Sprites.known {
			drawn = append(drawn, key.Mode)
		}
		testkit.Equal(t, fmt.Sprint(c.state, c.age), fmt.Sprint(drawn), fmt.Sprint([]string{c.scene}))
	}
}

func TestCardShowsTheContext(t *testing.T) {
	testkit.At(t, testkit.TestNow)
	a := worker("n", "reading", 5)
	a.Model, a.Context, a.Window, a.Written = "claude-sonnet-5-6", 142_300, 1_000_000, 38_400
	line := func(width int) string {
		return strings.Split(testkit.Strip(card(a, width, testkit.TestNow, 0, testOptions(nil), 0)), "\n")[2]
	}
	testkit.Contains(t, line(110), "sonnet-5-6  ·  12m 39s  ·  context 142k (14%)  ·  1 tool calls  ·  38k written")
	testkit.Contains(t, line(58), "backend-developer  ·  sonnet-5-6  ·  12m 39s  ·  14%")
	testkit.Contains(t, line(44), "backend-developer  ·  12m 39s  ·  14%")
	for width := 20; width < 120; width++ {
		for _, l := range card(a, width, testkit.TestNow, 0, testOptions(nil), 0) {
			if ansi.VisibleLen(l) != width {
				t.Fatalf("width %d: %q", width, testkit.Strip([]string{l}))
			}
		}
	}
	amber := func() bool {
		return strings.Contains(card(a, 110, testkit.TestNow, 0, testOptions(nil), 0)[2], ansi.Foreground(ansi.Amber)+"context")
	}
	testkit.Equal(t, "plenty of room", amber(), false)
	a.Context = 850_000
	testkit.Equal(t, "nearly full", amber(), true)
	a.Window = 0
	testkit.Contains(t, line(110), "context 850k  ·")
}

func TestSummaryWhenAllAreDone(t *testing.T) {
	testkit.At(t, testkit.TestNow)
	main := mainSession("idle", testkit.Typed(testkit.TestNow-900, "x"), testkit.Ended(testkit.TestNow-10))
	one, two, earlier := worker("one", "reading", 100), worker("two", "reading", 20), worker("earlier", "reading", 1000)
	for _, a := range []*transcript.Agent{one, two, earlier} {
		feed(a, testkit.Used(a.LastSeen, "SubagentHandback", nil))
	}
	one.Tests, one.Written = "jest  ✗0 ✓12 ⊘0", 2_000
	v := View{Agents: []*transcript.Agent{one, two, earlier}, Sessions: []*transcript.Agent{main}, Opts: testOptions(nil)}
	text := testkit.Strip(v.Frame(100, 60, 0))
	testkit.Contains(t, text, "✓ All 2 agents are done  ·  13m 54s  ·  2k written")
	testkit.Contains(t, text, "one  backend-developer  ·  12m 34s  ·  jest  ✗0 ✓12 ⊘0")
	testkit.Lacks(t, text, "earlier") // of a turn before
	feed(two, testkit.Tools["reading"](testkit.TestNow))
	v.Agents = append(v.Agents, worker("three", "reading", 1))
	testkit.Lacks(t, testkit.Strip(v.Frame(100, 60, 0)), "are done")
}

func TestOpenACard(t *testing.T) {
	testkit.At(t, testkit.TestNow)
	a, b := worker("one", "reading", 5), worker("two", "reading", 4)
	call := testkit.LineOf("assistant", testkit.TestNow-3, []any{testkit.Fields{"type": "tool_use", "id": "t1", "name": "Bash", "input": testkit.Fields{"command": "make it"}}}, nil)
	fails := testkit.LineOf("user", testkit.TestNow-2, []any{testkit.Fields{"type": "tool_result", "tool_use_id": "t1", "is_error": true, "content": "no"}}, nil)
	feed(b, call, fails)
	o := testOptions(nil)
	v := View{Agents: []*transcript.Agent{a, b}, Opts: o}
	o.Select(1) // nothing is shown yet
	testkit.Equal(t, "nothing yet", o.Selected, "")
	v.Frame(80, 60, 0)
	var moves []string
	for _, by := range []int{1, 1, 1, -1} {
		o.Select(by)
		moves = append(moves, o.Selected)
	}
	testkit.Equal(t, "round and round", strings.Join(moves, " "), "one two one two")
	testkit.Contains(t, testkit.Strip(v.Frame(80, 60, 0)), "┏━")
	o.Opened = true
	for height := 5; height < 60; height++ {
		if n := len(v.Frame(80, height, 0)); n > height {
			t.Errorf("%d lines in a pane of %d", n, height)
		}
	}
	text := testkit.Strip(v.Frame(80, 60, 0))
	for _, want := range []string{"esc: back", "Task", "## Goal", "Lately", "✗ make it", "Reading"} {
		testkit.Contains(t, text, want)
	}
	testkit.Lacks(t, text, "one")
	testkit.Equal(t, "back", fmt.Sprint(o.Back(), o.Back(), o.Back()), "true true false")
	o.Selected, o.Opened = "gone", true
	v.Frame(80, 60, 0)
	testkit.Equal(t, "he is gone", fmt.Sprint(o.Selected, o.Opened), "false")
}
