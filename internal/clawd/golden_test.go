package clawd

import (
	"fmt"
	"testing"

	"github.com/RenTheProgrammer/shellevision/internal/golden"
)

func TestGoldenLooks(t *testing.T) {
	for _, c := range golden.Load(t).Looks {
		l := lookOf(c.Kind, c.ID)
		if got, want := fmt.Sprint(l), fmt.Sprintf("{%v %v %v %v %v %v %v}", c.Look...); got != want {
			t.Errorf("%s %s: got %s, want %s", c.Kind, c.ID, got, want)
		}
		if got := Rarity(c.ID, 0.3); got != c.Rare {
			t.Errorf("%s: got tier %q, want %q", c.ID, got, c.Rare)
		}
		for n, want := range c.Moments {
			if got := Moment(c.ID, n); got != want {
				t.Errorf("%s loop %d: got %q, want %q", c.ID, n, got, want)
			}
		}
	}
}

func TestGoldenSeasons(t *testing.T) {
	golden.InUTC(t)
	for _, c := range golden.Load(t).Seasons {
		if got := SeasonHat(c.At); got != c.Hat {
			t.Errorf("%v: got %q, want %q", c.At, got, c.Hat)
		}
	}
}

func TestGoldenArt(t *testing.T) {
	golden.Exactly(t)
	bad, g := map[string]int{}, golden.Load(t)
	defer func() { g.Save(t) }()
	for i := range g.Art {
		c := &g.Art[i]
		his := Look{Species: c.Look.Species, eyes: c.Look.Eyes, arms: c.Look.Arms, legs: c.Look.Legs, Hat: c.Look.Hat, Glasses: c.Look.Glasses}
		art := Pose{his, c.Tier, c.K, c.Mode, c.Body, c.Accent, c.Mood}.Draw()
		if got := golden.Hash(art.Scaled(ArtWidth(c.Mode), c.Scale, c.Mirror, c.Top)); *golden.Update {
			c.Want = got
		} else if got != c.Want {
			if bad[c.Mode]++; bad[c.Mode] <= 2 {
				t.Errorf("%s, frame %d: a different picture of %+v %s %s", c.Mode, c.K, his, c.Tier, c.Mood)
			}
		}
	}
	if len(bad) > 0 {
		t.Log(bad)
	}
}
