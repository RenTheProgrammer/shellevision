package app

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/RenTheProgrammer/shellevision/internal/ansi"
	"github.com/RenTheProgrammer/shellevision/internal/config"
	"github.com/RenTheProgrammer/shellevision/internal/mux"
	"github.com/RenTheProgrammer/shellevision/internal/testkit"
)

type place struct{ project, sub, global string }

func places(t *testing.T) place {
	dir := t.TempDir()
	p := place{filepath.Join(dir, "p"), filepath.Join(dir, "p", "a", "b"), filepath.Join(dir, "x")}
	for _, d := range []string{p.sub, p.global} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("XDG_CONFIG_HOME", p.global)
	return p
}

func (p place) set(t *testing.T, global, project string) {
	testkit.Write(t, filepath.Join(p.global, "shellevision.toml"), global)
	testkit.Write(t, filepath.Join(p.project, ".shellevision.toml"), project)
}

func (p place) options(t *testing.T, args ...string) (o config.Options, stderr string) {
	t.Helper()
	stderr = testkit.Captured(t, &os.Stderr, func() {
		a, err := parseArguments(args)
		if err == nil {
			o, err = a.options(p.sub, a.done, "")
		}
		if err != nil {
			t.Fatal(err)
		}
	})
	return o, stderr
}

func TestDefaults(t *testing.T) {
	o, stderr := places(t).options(t)
	testkit.Equal(t, "stderr", stderr, "")
	testkit.Equal(t, "settings", fmt.Sprint(o.Hours, o.Main, o.Clawd, o.ClawdSize, o.ClawdStyle, *o.ClawdColor, o.Accessories, o.RareRate), fmt.Sprint(3, true, true, "small", "text", ansi.Orange, true, 0.04))
}

func TestPrecedence(t *testing.T) {
	p := places(t)
	p.set(t, "hours = 6\nmain = false\nclawd = false\nclawd_size = \"large\"\nclawd_style = \"pixel\"\nclawd_color = \"teal\"\naccessories = false\nrare_rate = 0.5\n[types.x]\nlabel = \"ex\"\ncolors = [\"#010203\", \"#040506\"]\n[tests]\nextra_commands = [\"make check\"]\n",
		"hours = 1.5\nclawd = true\n[types.x]\nlabel = \"why\"\n[types.y]\ncolors = \"coral\"\n")
	o, stderr := p.options(t)
	testkit.Equal(t, "stderr", stderr, "")
	testkit.Equal(t, "settings", testkit.Words(o.Hours, o.Main, o.Clawd, o.ClawdSize, o.ClawdStyle, *o.ClawdColor, o.Accessories, o.RareRate, o.ExtraTests), "1.5 false true large pixel [79 209 197] false 0.5 [make check]")
	testkit.Equal(t, "type x", testkit.Words(o.Types["x"].Label, *o.Types["x"].Colors), "why [[1 2 3] [4 5 6]]")
	testkit.Equal(t, "type y", testkit.Words(*o.Types["y"].Colors), "[[255 127 107] [255 127 107]]")
	o, _ = p.options(t, "--hours=9", "--main", "--no-clawd", "--clawd-size", "small", "--clawd-style", "text", "--clawd-color", "010203", "--accessories", "--done")
	testkit.Equal(t, "flags", testkit.Words(o.Hours, o.Main, o.Clawd, o.ClawdSize, o.ClawdStyle, *o.ClawdColor, o.Accessories, o.ShowAll), "9 true false small text [1 2 3] true true")
}

func TestNotifySetting(t *testing.T) {
	p := places(t)
	for value, want := range map[string]string{"true": "[waiting stuck done]", "false": "[]", `["stuck"]`: "[stuck]", "[]": "[]"} {
		p.set(t, "notify = "+value+"\n", "")
		o, stderr := p.options(t)
		testkit.Equal(t, value, fmt.Sprint(o.Notify), want)
		testkit.Equal(t, "stderr", stderr, "")
	}
	p.set(t, "notify = [\"nope\"]\n", "")
	o, stderr := p.options(t)
	testkit.Contains(t, stderr, "notify")
	testkit.Equal(t, "default", len(o.Notify), 3)
	o, _ = p.options(t, "--no-notify")
	testkit.Equal(t, "flag", len(o.Notify), 0)
}

func TestWrongConfig(t *testing.T) {
	p := places(t)
	p.set(t, "hours = \"x\"\nmain = 3\nclawd = 1\nclawd_size = \"huge\"\nclawd_color = 7\nrare_rate = 2\nunknown = 1\ntests = 4\n[types]\nz = 1\n[types.x]\ncolors = [\"nope\"]\nlabel = \"\"\n", "hours = 2\n")
	o, stderr := p.options(t)
	testkit.Equal(t, "hours", o.Hours, 2)
	testkit.Contains(t, stderr, "ignored invalid values", "hours, main, clawd, clawd_size, clawd_color, rare_rate, types.x.colors, types.x.label, types.z, tests")
	testkit.Equal(t, "lines", strings.Count(stderr, "\n"), 1)
	p.set(t, "hours = \n = 3", "hours = 4")
	o, stderr = p.options(t)
	testkit.Equal(t, "hours", o.Hours, 4)
	testkit.Contains(t, stderr, "skipped", "shellevision.toml")
	testkit.Equal(t, "lines", strings.Count(stderr, "\n"), 1)
}

func TestArguments(t *testing.T) {
	if _, err := parseArguments(mux.PaneCommand([]string{"--done", "--no-main"}, "7", "right", "teal")[1:]); err != nil { // what split passes on
		t.Error(err)
	}
	for _, args := range [][]string{{"--nope"}, {"x"}, {"--hours"}, {"--hours", "x"}, {"--clawd-size", "huge"}, {"--all=1"}, {"--no-all"}, {"--force-rare", "x"}, {"--interval", "0"}} {
		if err := Run(args); err == nil {
			t.Errorf("%v was accepted", args)
		}
	}
	out := testkit.Captured(t, &os.Stdout, func() { _ = Run([]string{"--help"}) })
	testkit.Equal(t, "help", out, help)
	for _, m := range regexp.MustCompile(`(?m)^  shellevision (--[a-z-]+)`).FindAllStringSubmatch(help, -1) { // every option it describes exists
		if _, err := parseArguments([]string{m[1]}); err != nil && strings.Contains(err.Error(), "unknown") {
			t.Error(err)
		}
	}
	for _, s := range config.Settings {
		testkit.Contains(t, help, "\n  "+s.Name+" = ")
	}
}

func TestOldNames(t *testing.T) { // of when it was called agent-watch
	p := places(t)
	testkit.Write(t, filepath.Join(p.global, "agent-watch.toml"), "hours = 5\nmain = false")
	testkit.Write(t, filepath.Join(p.project, ".agent-watch.toml"), "clawd_size = \"large\"")
	o, stderr := p.options(t)
	testkit.Equal(t, "both old files", testkit.Words(o.Hours, o.Main, o.ClawdSize), "5 false large")
	p.set(t, "hours = 7", "")
	o, _ = p.options(t)
	testkit.Equal(t, "the new ones win", testkit.Words(o.Hours, o.Main, o.ClawdSize), "7 true small")
	testkit.Equal(t, "silently", stderr, "")
}
