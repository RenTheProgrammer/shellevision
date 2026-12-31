package demo

import (
	"testing"

	names "github.com/RenTheProgrammer/shellevision/internal/phase"
	"github.com/RenTheProgrammer/shellevision/internal/testkit"
	"github.com/RenTheProgrammer/shellevision/internal/transcript"
)

func TestTheWholeShow(t *testing.T) {
	now := testkit.TestNow
	testkit.At(t, now)
	s := New(now, false)
	seen := map[string]bool{}
	for range int(length * 2) { // half a second each
		now += 0.5
		testkit.At(t, now)
		agents, sessions := s.Update(now)
		testkit.Equal(t, "sessions", len(sessions), 1)
		for _, all := range []map[string]*transcript.Agent{agents, sessions} {
			for _, a := range all {
				if a.Status(now) != "done" {
					seen[a.Scene(nil)] = true
				}
				if a.Stuck != 0 {
					seen["stuck"] = true
				}
				if a.Verdict != nil {
					seen[map[bool]string{true: "passed", false: "failed"}[a.Verdict.Passed]] = true
				}
			}
		}
	}
	for _, want := range []string{"investigating", "planning", "designing", "writing code", "writing docs", "writing tests", "running tests", "reviewing", "failed", "stuck", "passed",
		"committing", "pushing", "watching checks", "calling", "deploying", names.NeedsAnswer, names.WaitingForYou} {
		if !seen[want] {
			t.Errorf("%s is never seen", want)
		}
	}
	testkit.Equal(t, "it starts again", s.round, 1)
}

func TestStill(t *testing.T) {
	testkit.At(t, testkit.TestNow)
	agents, _ := New(testkit.TestNow, true).Update(testkit.TestNow)
	running := 0
	for _, a := range agents {
		if a.Status(testkit.TestNow) == "running" {
			running++
		}
	}
	testkit.Equal(t, "at work", running, 2)
}
