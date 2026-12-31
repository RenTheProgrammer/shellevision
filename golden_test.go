package main

import (
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"reflect"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"
)

// testdata/golden.json.gz holds what the original Python agent-watch did with made-up transcripts (testdata/golden.py). The
// Python version is in python/, for reference.

type goldenAgent struct {
	Path  string
	Main  bool
	State string
	Meta  struct{ AgentType, Description, Model string }
	Lines []string
}

func (g goldenAgent) build() *Agent {
	a := newAgent(g.Path)
	if g.Main {
		a = newSession(g.Path)
		a.state = g.State
	} else {
		a.kindName, a.titleName, a.model = g.Meta.AgentType, g.Meta.Description, g.Meta.Model
	}
	for _, l := range g.Lines {
		a.read([]byte(l))
	}
	return a
}

type goldenData struct {
	Commands []struct {
		Command, Description string
		Extra                []string
		Phase, Scene         string
	}
	Results []struct {
		Text, Tests string
		Verdict     *bool
	}
	Looks []struct {
		Kind, ID string
		Look     []any
		Rare     string
		Moments  []string
		Gradient gradient
	}
	Seasons []struct {
		At  float64
		Hat string
	}
	Art []struct {
		Look struct {
			Species          string
			Eyes, Arms, Legs int
			Hat, Glasses     string
		}
		Tier         string
		K            int
		Mode         string
		Body, Accent RGB
		Mood         string
		Scale        int
		Mirror       bool
		Top          int
		Want         string
	}
	Frames []struct {
		Agents, Sessions []goldenAgent
		Opts             struct {
			ShowAll     bool `json:"show_all"`
			Clawd       bool
			ClawdSize   string `json:"clawd_size"`
			Accessories bool
			RareRate    float64  `json:"rare_rate"`
			ForceRare   string   `json:"force_rare"`
			ClawdColor  *RGB     `json:"clawd_color"`
			ExtraTests  []string `json:"extra_tests"`
			Hours       float64
			Once        bool
			Types       map[string]struct {
				Label  string
				Colors *gradient
			}
		}
		Cell          []int
		Note, Project string
		Big           bool
		Steps         []struct {
			Now             float64
			Tick            int
			Part            float64
			W, H            int
			Lines, Graphics string
		}
	}
}

func golden(t *testing.T) (g goldenData) {
	t.Helper()
	f, err := os.Open(or(os.Getenv("GOLDEN"), "testdata/golden.json.gz"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err == nil {
		err = json.NewDecoder(z).Decode(&g)
	}
	if err != nil {
		t.Fatal(err)
	}
	return g
}

var update = flag.Bool("update", false, "record what this version does as the new expectation")

// save records new expectations, if asked to.
func (g goldenData) save(t *testing.T) {
	t.Helper()
	if !*update {
		return
	}
	data, err := json.Marshal(g)
	if err != nil {
		t.Fatal(err)
	}
	var packed bytes.Buffer
	z, _ := gzip.NewWriterLevel(&packed, gzip.BestCompression)
	_, _ = z.Write(data)
	_ = z.Close()
	if err := os.WriteFile("testdata/golden.json.gz", packed.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func hash(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b))[:20] }

func TestGoldenCommands(t *testing.T) {
	for _, c := range golden(t).Commands {
		phase := commandPhase(c.Command, c.Description, c.Extra)
		scene := phase
		if phase == "working" || phase == "checking" {
			scene = commandActivity(c.Command, phase)
		}
		if phase != c.Phase || scene != c.Scene {
			t.Errorf("%q, %q: got %s, %s; want %s, %s", c.Command, c.Description, phase, scene, c.Phase, c.Scene)
		}
	}
}

func TestGoldenResults(t *testing.T) {
	for _, c := range golden(t).Results {
		a := newAgent("/x/agent-a.jsonl")
		a.readResult(block{Content: c.Text})
		if a.tests != c.Tests || (a.verdict == nil) != (c.Verdict == nil) || a.verdict != nil && a.verdict.passed != *c.Verdict {
			t.Errorf("%q: got %q %v, want %q %v", c.Text, a.tests, a.verdict, c.Tests, c.Verdict)
		}
	}
}

func TestGoldenLooks(t *testing.T) {
	for _, c := range golden(t).Looks {
		l := lookOf(c.Kind, c.ID)
		if got, want := fmt.Sprint(l), fmt.Sprintf("{%v %v %v %v %v %v %v}", c.Look...); got != want {
			t.Errorf("%s %s: got %s, want %s", c.Kind, c.ID, got, want)
		}
		if got := rarity(c.ID, 0.3); got != c.Rare {
			t.Errorf("%s: got tier %q, want %q", c.ID, got, c.Rare)
		}
		if got := nameGradient(c.Kind); got != c.Gradient {
			t.Errorf("%s: got %v, want %v", c.Kind, got, c.Gradient)
		}
		for n, want := range c.Moments {
			if got := moment(c.ID, n); got != want {
				t.Errorf("%s loop %d: got %q, want %q", c.ID, n, got, want)
			}
		}
	}
}

func TestGoldenSeasons(t *testing.T) {
	utc(t)
	for _, c := range golden(t).Seasons {
		if got := seasonHat(c.At); got != c.Hat {
			t.Errorf("%v: got %q, want %q", c.At, got, c.Hat)
		}
	}
}

func utc(t *testing.T) {
	was := time.Local
	time.Local = time.UTC
	t.Cleanup(func() { time.Local = was })
}

// exactly: other processors round a few colours differently.
func exactly(t *testing.T) {
	if runtime.GOARCH != "amd64" {
		t.Skip("recorded on amd64")
	}
}

func TestGoldenArt(t *testing.T) {
	exactly(t)
	bad, g := map[string]int{}, golden(t)
	defer func() { g.save(t) }()
	for i := range g.Art {
		c := &g.Art[i]
		his := Look{species: c.Look.Species, eyes: c.Look.Eyes, arms: c.Look.Arms, legs: c.Look.Legs, hat: c.Look.Hat, glasses: c.Look.Glasses}
		art := pose{his, c.Tier, c.K, c.Mode, c.Body, c.Accent, c.Mood}.draw()
		if got := hash(art.scaled(artWidth(c.Mode), c.Scale, c.Mirror, c.Top)); *update {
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
			out = append(out, about+hash(pixels))
		}
	}
	return strings.Join(out, "\n")
}

func TestGoldenFrames(t *testing.T) {
	exactly(t)
	utc(t)
	wasNow, wasHome := now, home
	t.Cleanup(func() { now, home = wasNow, wasHome })
	home = "/home/u"
	bad, g := 0, golden(t)
	defer func() { g.save(t) }()
	for n, c := range g.Frames {
		o := Options{showAll: c.Opts.ShowAll, hours: c.Opts.Hours, once: c.Opts.Once, main: true, clawd: c.Opts.Clawd, clawdSize: c.Opts.ClawdSize, clawdColor: c.Opts.ClawdColor,
			accessories: c.Opts.Accessories, rareRate: c.Opts.RareRate, forceRare: c.Opts.ForceRare, extraTests: c.Opts.ExtraTests, types: map[string]typeConf{}}
		for kind, conf := range c.Opts.Types {
			o.types[kind] = typeConf{conf.Colors, conf.Label}
		}
		if c.Cell != nil {
			o.sprites = newSprites()
			o.sprites.cellW, o.sprites.cellH = c.Cell[0], c.Cell[1]
		}
		v := view{project: c.Project, note: c.Note, big: c.Big, opts: &o}
		now = func() float64 { return c.Steps[0].Now }
		for _, a := range c.Agents {
			v.agents = append(v.agents, a.build())
		}
		for _, a := range c.Sessions {
			v.sessions = append(v.sessions, a.build())
		}
		for i, s := range c.Steps {
			now = func() float64 { return s.Now }
			if o.sprites != nil {
				o.sprites.clock = float64(s.Tick) + s.Part
			}
			lines, graphics := v.frame(s.W, s.H, s.Tick), ""
			if o.sprites != nil {
				lines, graphics = o.sprites.flush(lines, s.H)
				graphics = plainGraphics(t, graphics)
			}
			if *update {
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
