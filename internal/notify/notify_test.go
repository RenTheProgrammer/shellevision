package notify

import (
	"fmt"
	"strings"
	"testing"

	"github.com/RenTheProgrammer/shellevision/internal/testkit"
	"github.com/RenTheProgrammer/shellevision/internal/transcript"
)

const start = testkit.TestNow

func agent(name string) *transcript.Agent {
	a := transcript.New("/x/s/subagents/agent-" + name + ".jsonl")
	a.Read([]byte(testkit.LineOf("user", start, name, nil)))
	return a
}

func session(turn float64) *transcript.Agent {
	a := transcript.NewSession("/x/main.jsonl")
	a.State = "busy"
	a.Read([]byte(testkit.Typed(start-turn, "go")))
	a.Read([]byte(testkit.Used(start, "Read", nil)))
	return a
}

func done(a *transcript.Agent) { a.Read([]byte(testkit.Used(start, "SubagentHandback", nil))) }

func fail(a *transcript.Agent, times int) {
	for i := range times {
		id := fmt.Sprint(a.ID, i)
		a.Read([]byte(testkit.LineOf("assistant", start, []any{testkit.Fields{"type": "tool_use", "id": id, "name": "Bash", "input": testkit.Fields{"command": "make"}}}, nil)))
		a.Read([]byte(testkit.LineOf("user", start, []any{testkit.Fields{"type": "tool_result", "tool_use_id": id, "is_error": true, "content": "no"}}, nil)))
	}
}

func all() *Watcher { return NewWatcher([]string{"waiting", "stuck", "done"}) }

func titles(news []Message) string {
	var out []string
	for _, m := range news {
		out = append(out, strings.TrimSuffix(m.Title+": "+m.Text, ": "))
	}
	return strings.Join(out, " | ")
}

func TestDone(t *testing.T) {
	w, a, b, old := all(), agent("a"), agent("b"), agent("old")
	done(old)
	list := []*transcript.Agent{a, b, old}
	news := func(at float64) string { return titles(w.News(list, nil, start+at)) }
	testkit.Equal(t, "at first", news(0), "")
	testkit.Equal(t, "old ones are no news", news(9), "")
	done(a)
	testkit.Equal(t, "not at once", news(10), "")
	done(b)
	testkit.Equal(t, "another one", news(12), "")
	testkit.Equal(t, "together", news(15), "2 agents are done: a, b")
	testkit.Equal(t, "once", news(30), "")
}

func TestStuckIsToldOnce(t *testing.T) {
	w, a := all(), agent("a")
	news := func() string { return titles(w.News([]*transcript.Agent{a}, nil, start)) }
	news()
	fail(a, 1)
	testkit.Equal(t, "one failure", news(), "")
	fail(a, 1)
	testkit.Equal(t, "again", news(), "a is stuck: It keeps failing: make")
	fail(a, 1)
	testkit.Equal(t, "and again", news(), "")
}

func TestWaiting(t *testing.T) {
	for _, c := range []struct {
		state string
		turn  float64
		want  string
	}{{"idle", 90, "Claude is done and waits for you: main"}, {"idle", 20, ""}, {"waiting", 5, "Claude needs your answer: main"}} {
		w, s := all(), session(c.turn)
		news := func(at float64) string { return titles(w.News(nil, []*transcript.Agent{s}, start+at)) }
		news(0)
		s.State = c.state
		testkit.Equal(t, c.state+", not at once", news(1), "")
		testkit.Equal(t, c.state, news(5), c.want)
		testkit.Equal(t, c.state+", once", news(60), "")
		s.State = "busy"
		news(61)
		s.State = c.state
		news(62)
		testkit.Equal(t, c.state+", the next time", news(66), c.want)
	}
	w, s := all(), session(90)
	s.State = "waiting"
	testkit.Equal(t, "from before", titles(w.News(nil, []*transcript.Agent{s}, start))+titles(w.News(nil, []*transcript.Agent{s}, start+9)), "")
	w, s = all(), session(90) // its agents are still at work
	w.News(nil, []*transcript.Agent{s}, start)
	s.State, s.Helpers = "idle", true
	w.News(nil, []*transcript.Agent{s}, start+1)
	testkit.Equal(t, "helpers", titles(w.News(nil, []*transcript.Agent{s}, start+9)), "")
}

func TestOnlyTheKindsAskedFor(t *testing.T) {
	w, a := NewWatcher([]string{"done"}), agent("a")
	w.News([]*transcript.Agent{a}, nil, start)
	fail(a, 2)
	testkit.Equal(t, "stuck", titles(w.News([]*transcript.Agent{a}, nil, start)), "")
	done(a)
	w.News([]*transcript.Agent{a}, nil, start)
	testkit.Equal(t, "done", titles(w.News([]*transcript.Agent{a}, nil, start+5)), "a is done")
}

func TestNothingFromATranscriptIsACommand(t *testing.T) {
	var out strings.Builder
	Send(&out, Message{"evil\x1b]0;x\x07 \x1b\\title", strings.Repeat("long ", 99)}, true)
	testkit.Equal(t, "escapes", strings.Count(out.String(), "\x1b"), 4) // two for each part, all of them ours
	testkit.Contains(t, out.String(), "\x1b]99;", "o=invisible")
	testkit.Equal(t, "clean", clean("a\x1b[31m\nb\u009bc"), "a [31m b c")
	testkit.Equal(t, "length", len([]rune(clean(strings.Repeat("x", 500)))), 200)
	t.Setenv("DISPLAY", ":0")
	if name, args := desktop(Message{"--help", "x"}); name != "" && !strings.Contains(strings.Join(args, " "), "-- --help") && !strings.Contains(name, "osascript") {
		t.Error(name, args)
	}
}
