package dashboard

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"io"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/RenTheProgrammer/shellevision/internal/clock"
	"github.com/RenTheProgrammer/shellevision/internal/config"
	"github.com/RenTheProgrammer/shellevision/internal/golden"
	"github.com/RenTheProgrammer/shellevision/internal/transcript"
)

func build(g golden.Agent) *transcript.Agent {
	a := transcript.New(g.Path)
	if g.Main {
		a = transcript.NewSession(g.Path)
		a.State = g.State
	} else {
		a.KindName, a.TitleName, a.Model = g.Meta.AgentType, g.Meta.Description, g.Meta.Model
	}
	for _, l := range g.Lines {
		a.Read([]byte(l))
	}
	return a
}

func TestGoldenGradients(t *testing.T) {
	for _, c := range golden.Load(t).Looks {
		if got := nameGradient(c.Kind); got != config.Gradient(c.Gradient) {
			t.Errorf("%s: got %v, want %v", c.Kind, got, c.Gradient)
		}
	}
}

var (
	graphic = regexp.MustCompile(`\x1b_G[^\x1b]*\x1b\\|\x1b\[\d+;\d+H`)
	upload  = regexp.MustCompile(`\A\x1b_G(a=t,.*?)?q=2,m=([01]);(.*)\x1b\\\z`)
)

// plainGraphics gives images as a hash of their pixels, because every zlib packs them differently.
func plainGraphics(t *testing.T, g string) string {
	var out []string
	about, data := "", ""
	for _, part := range graphic.FindAllString(g, -1) {
		m := upload.FindStringSubmatch(part)
		if m == nil {
			out = append(out, part)
			continue
		}
		if m[1] != "" {
			about, data = m[1], ""
		}
		data += m[3]
		if m[2] == "0" {
			packed, err := base64.StdEncoding.DecodeString(data)
			if err != nil {
				t.Fatal(err)
			}
			z, err := zlib.NewReader(bytes.NewReader(packed))
			if err != nil {
				t.Fatal(err)
			}
			pixels, err := io.ReadAll(z)
			if err != nil {
				t.Fatal(err)
			}
			out = append(out, about+golden.Hash(pixels))
		}
	}
	return strings.Join(out, "\n")
}

func TestGoldenFrames(t *testing.T) {
	golden.Exactly(t)
	golden.InUTC(t)
	wasNow, wasHome := clock.Now, transcript.Home
	t.Cleanup(func() { clock.Now, transcript.Home = wasNow, wasHome })
	transcript.Home = "/home/u"
	bad, g := 0, golden.Load(t)
	defer func() { g.Save(t) }()
	for n, c := range g.Frames {
		o := Settings{Options: config.Options{ShowAll: c.Opts.ShowAll, Hours: c.Opts.Hours, Once: c.Opts.Once, Main: true, Clawd: c.Opts.Clawd, ClawdSize: c.Opts.ClawdSize, ClawdColor: c.Opts.ClawdColor,
			Accessories: c.Opts.Accessories, RareRate: c.Opts.RareRate, ForceRare: c.Opts.ForceRare, ExtraTests: c.Opts.ExtraTests, Types: map[string]config.TypeConf{}}}
		for kind, conf := range c.Opts.Types {
			o.Types[kind] = config.TypeConf{Colors: (*config.Gradient)(conf.Colors), Label: conf.Label}
		}
		if c.Cell != nil {
			o.Sprites = NewSprites()
			o.Sprites.cellW, o.Sprites.cellH = c.Cell[0], c.Cell[1]
		}
		v := View{Project: c.Project, Note: c.Note, Big: c.Big, Opts: &o}
		clock.Now = func() float64 { return c.Steps[0].Now }
		for _, a := range c.Agents {
			v.Agents = append(v.Agents, build(a))
		}
		for _, a := range c.Sessions {
			v.Sessions = append(v.Sessions, build(a))
		}
		for i, s := range c.Steps {
			clock.Now = func() float64 { return s.Now }
			if o.Sprites != nil {
				o.Sprites.Clock = float64(s.Tick) + s.Part
			}
			lines, graphics := v.Frame(s.W, s.H, s.Tick), ""
			if o.Sprites != nil {
				lines, graphics = o.Sprites.Flush(lines, s.H)
				graphics = plainGraphics(t, graphics)
			}
			if *golden.Update {
				c.Steps[i].Lines, c.Steps[i].Graphics = strings.Join(lines, "\n"), graphics
				continue
			}
			got, want := strings.Split(strings.Join(lines, "\n"), "\n"), strings.Split(s.Lines, "\n")
			if s.Graphics != "" || graphics != "" {
				got, want = append(got, strings.Split(graphics, "\n")...), append(want, strings.Split(s.Graphics, "\n")...)
			}
			if !reflect.DeepEqual(got, want) {
				if bad++; bad <= 6 {
					at := 0
					for at < min(len(got), len(want)) && got[at] == want[at] {
						at++
					}
					line := func(l []string) string { return strings.Join(l[min(at, len(l)):min(at+1, len(l))], "") }
					t.Errorf("case %d step %d (%dx%d): %d lines, want %d; line %d:\n got %q\nwant %q", n, i, s.W, s.H, len(got), len(want), at, line(got), line(want))
				}
				break
			}
		}
	}
	if bad > 0 {
		t.Errorf("%d cases differ", bad)
	}
}
