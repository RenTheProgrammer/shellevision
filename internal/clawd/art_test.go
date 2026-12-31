package clawd

import (
	"testing"

	"github.com/RenTheProgrammer/shellevision/internal/ansi"
	"github.com/RenTheProgrammer/shellevision/internal/golden"
	names "github.com/RenTheProgrammer/shellevision/internal/phase"
)

func TestEveryPictureFits(t *testing.T) {
	scenes := []string{"running tests", "writing code", "writing tests", "checking", "reviewing", "watching checks", "writing docs", "designing", "deploying", "flashing a device", "committing", "pushing", "calling", "planning", "investigating", "reading", "starting", "working", "plumbing", "searching the web", "searching code", "git", "building", "waiting", names.WaitingForYou, names.WaitingForAgents, names.NeedsAnswer, names.StillNeedsAnswer,
		"cheering", "falling", "waving", "greeting", "dropping in", "hatching", "casting", "appearing", "handing over", "receiving", "stuck", "ticking", "sleeping"}
	hatNames, glassNames := []string{"", "santa", "witch"}, []string{""}
	for _, h := range Hats {
		hatNames = append(hatNames, h.name)
	}
	for _, g := range glasses {
		glassNames = append(glassNames, g.name)
	}
	for n, scene := range scenes {
		frames := map[string]bool{}
		for k := range Loop {
			frames[golden.Hash(Pose{Look{Species: "classic"}, "", k, scene, ansi.Orange, ansi.Green, ""}.Draw().Scaled(ArtWidth(scene), 1, false, ArtTop))] = true
		}
		if len(frames) < 2 {
			t.Errorf("%s hardly moves: %d pictures", scene, len(frames))
		}
		for i, h := range heads {
			for j, hat := range hatNames {
				p := Pose{Look{Species: h.name, Hat: hat, Glasses: glassNames[j%4], legs: i % 3, eyes: j % 4, arms: i % 3}, append(Tiers, "")[(i+j)%4], 0, scene, ansi.Orange, ansi.Green, append(moments, "tired", "")[(n+j)%5]}
				for p.K = (n + i + j) % 5; p.K < Loop; p.K += 5 {
					for at, c := range p.Draw() {
						if at.x < 0 || at.x >= ArtWidth(scene) || at.y < ArtTop || at.y >= ArtH || min(c[0], c[1], c[2], c[3]) < 0 || max(c[0], c[1], c[2], c[3]) > 255 {
							t.Fatal(p, at, c)
						}
					}
				}
			}
		}
	}
}
