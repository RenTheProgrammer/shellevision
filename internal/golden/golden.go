// Package golden loads what the original Python version did, for the tests to compare with.
package golden

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/RenTheProgrammer/shellevision/internal/ansi"
)

// testdata/golden.json.gz holds what the original Python agent-watch did with made-up transcripts (testdata/golden.py). The
// Python version is in python/, for reference.

// Agent is a made-up agent and the lines of its transcript.
type Agent struct {
	Path  string
	Main  bool
	State string
	Meta  struct{ AgentType, Description, Model string }
	Lines []string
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
		Gradient [2]ansi.RGB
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
		Body, Accent ansi.RGB
		Mood         string
		Scale        int
		Mirror       bool
		Top          int
		Want         string
	}
	Frames []struct {
		Agents, Sessions []Agent
		Opts             struct {
			ShowAll     bool `json:"show_all"`
			Clawd       bool
			ClawdSize   string `json:"clawd_size"`
			Accessories bool
			RareRate    float64   `json:"rare_rate"`
			ForceRare   string    `json:"force_rare"`
			ClawdColor  *ansi.RGB `json:"clawd_color"`
			ExtraTests  []string  `json:"extra_tests"`
			Hours       float64
			Once        bool
			Types       map[string]struct {
				Label  string
				Colors *[2]ansi.RGB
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

// Load reads the recorded results.
func Load(t *testing.T) (g goldenData) {
	t.Helper()
	f, err := os.Open(cmp.Or(os.Getenv("GOLDEN"), goldenFile))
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

// goldenFile is found from the package that is tested.
const goldenFile = "../../testdata/golden.json.gz"

// Update is the flag -update.
var Update = flag.Bool("update", false, "record what this version does as the new expectation")

// Save records new expectations, if asked to.
func (g goldenData) Save(t *testing.T) {
	t.Helper()
	if !*Update {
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
	if err := os.WriteFile(goldenFile, packed.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Hash is short, but tells pictures apart.
func Hash(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b))[:20] }

// InUTC runs a test in the time zone of the recording.
func InUTC(t *testing.T) {
	was := time.Local
	time.Local = time.UTC
	t.Cleanup(func() { time.Local = was })
}

// Exactly: other processors round a few colours differently.
func Exactly(t *testing.T) {
	if runtime.GOARCH != "amd64" {
		t.Skip("recorded on amd64")
	}
}
