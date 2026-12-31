package dashboard

import (
	"fmt"
	"testing"

	"github.com/RenTheProgrammer/shellevision/internal/ansi"
	"github.com/RenTheProgrammer/shellevision/internal/clawd"
	"github.com/RenTheProgrammer/shellevision/internal/clock"
	"github.com/RenTheProgrammer/shellevision/internal/testkit"
	"github.com/RenTheProgrammer/shellevision/internal/transcript"
)

func busyPane(s *Sprites) View {
	v := View{Opts: testOptions(s), Sessions: []*transcript.Agent{mainSession("busy", testkit.Typed(testkit.TestNow-99, "x"), testkit.Used(testkit.TestNow-2, "Read", nil))}}
	for i, phase := range []string{"reading", "running tests", "checking", "writing code"} {
		v.Agents = append(v.Agents, worker(fmt.Sprint("job", i), phase, 1))
	}
	return v
}

// BenchmarkFrame draws a pane whose images are all in the terminal already.
func BenchmarkFrame(b *testing.B) {
	clock.Now = func() float64 { return testkit.TestNow }
	s := pixels()
	v := busyPane(s)
	for i := 0; b.Loop(); i++ {
		s.Clock = float64(i%300) / 3
		s.Flush(v.Frame(70, 60, i%300/3), 60)
	}
}

// BenchmarkPicture draws and packs one new image.
func BenchmarkPicture(b *testing.B) {
	for i := 0; b.Loop(); i++ {
		s := pixels()
		s.place("a", clawd.Pose{His: clawd.Look{Species: "cat", Hat: "cap"}, Tier: "", K: i % clawd.Loop, Mode: "running tests", Body: ansi.Orange, Accent: ansi.Green, Mood: ""}, true, 0, 2, "small")
	}
}
