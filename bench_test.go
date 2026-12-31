package main

import (
	"fmt"
	"testing"
)

func busyPane(s *Sprites) view {
	v := view{opts: testOptions(s), sessions: []*Agent{mainSession("busy", typed(testNow-99, "x"), used(testNow-2, "Read", nil))}}
	for i, phase := range []string{"reading", "running tests", "checking", "writing code"} {
		v.agents = append(v.agents, worker(fmt.Sprint("job", i), phase, 1))
	}
	return v
}

// BenchmarkFrame draws a pane whose images are all in the terminal already.
func BenchmarkFrame(b *testing.B) {
	now = func() float64 { return testNow }
	s := pixels()
	v := busyPane(s)
	for i := 0; b.Loop(); i++ {
		s.clock = float64(i%300) / 3
		s.flush(v.frame(70, 60, i%300/3), 60)
	}
}

// BenchmarkPicture draws and packs one new image.
func BenchmarkPicture(b *testing.B) {
	for i := 0; b.Loop(); i++ {
		s := pixels()
		s.place("a", pose{Look{species: "cat", hat: "cap"}, "", i % loop, "running tests", orange, green, ""}, true, 0, 2, "small")
	}
}
