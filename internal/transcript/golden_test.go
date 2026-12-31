package transcript

import (
	"testing"

	"github.com/RenTheProgrammer/shellevision/internal/golden"
)

func TestGoldenCommands(t *testing.T) {
	g := golden.Load(t)
	defer func() { g.Save(t) }()
	for i := range g.Commands {
		c := &g.Commands[i]
		phase := commandPhase(c.Command, c.Description, c.Extra)
		scene := phase
		if phase == "working" || phase == "checking" {
			scene = commandActivity(c.Command, phase)
		}
		if *golden.Update {
			c.Phase, c.Scene = phase, scene
		} else if phase != c.Phase || scene != c.Scene {
			t.Errorf("%q, %q: got %s, %s; want %s, %s", c.Command, c.Description, phase, scene, c.Phase, c.Scene)
		}
	}
}

func TestGoldenResults(t *testing.T) {
	for _, c := range golden.Load(t).Results {
		a := New("/x/agent-a.jsonl")
		a.readResult(block{Content: c.Text})
		if a.Tests != c.Tests || (a.Verdict == nil) != (c.Verdict == nil) || a.Verdict != nil && a.Verdict.Passed != *c.Verdict {
			t.Errorf("%q: got %q %v, want %q %v", c.Text, a.Tests, a.Verdict, c.Tests, c.Verdict)
		}
	}
}
