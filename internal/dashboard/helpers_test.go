package dashboard

import (
	"github.com/RenTheProgrammer/shellevision/internal/config"
	"github.com/RenTheProgrammer/shellevision/internal/testkit"
	"github.com/RenTheProgrammer/shellevision/internal/transcript"
)

// worker is a subagent that started 754 seconds before its last action, which was age seconds ago.
func worker(name, phase string, age float64) *transcript.Agent {
	a := transcript.New("/x/projects/-p/abc/subagents/agent-" + name + ".jsonl")
	a.KindName, a.TitleName = "backend-developer", name
	return feed(a, testkit.LineOf("user", testkit.TestNow-age-754, "x\n## Goal\nDo it", nil), testkit.Tools[phase](testkit.TestNow-age))
}

func feed(a *transcript.Agent, lines ...string) *transcript.Agent {
	for _, l := range lines {
		a.Read([]byte(l))
	}
	return a
}

func mainSession(state string, lines ...string) *transcript.Agent {
	a := transcript.NewSession("/x/projects/-p/abc.jsonl")
	a.State = state
	return feed(a, lines...)
}

func pixels() *Sprites {
	s := NewSprites()
	s.cellW, s.cellH = 10, 20
	return s
}

func testOptions(s *Sprites) *Settings {
	o := Settings{Options: config.Defaults()}
	o.RareRate, o.Sprites = 0, s
	return &o
}
