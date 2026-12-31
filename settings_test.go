package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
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
	write(t, filepath.Join(p.global, "agent-watch.toml"), global)
	write(t, filepath.Join(p.project, ".agent-watch.toml"), project)
}

func (p place) options(t *testing.T, args ...string) (o Options, stderr string) {
	t.Helper()
	stderr = captured(t, &os.Stderr, func() {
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
	equal(t, "stderr", stderr, "")
	equal(t, "settings", fmt.Sprint(o.hours, o.main, o.clawd, o.clawdSize, o.clawdStyle, *o.clawdColor, o.accessories, o.rareRate), fmt.Sprint(3, true, true, "small", "text", orange, true, 0.04))
}

func TestPrecedence(t *testing.T) {
	p := places(t)
	p.set(t, "hours = 6\nmain = false\nclawd = false\nclawd_size = \"large\"\nclawd_style = \"pixel\"\nclawd_color = \"teal\"\naccessories = false\nrare_rate = 0.5\n[types.x]\nlabel = \"ex\"\ncolors = [\"#010203\", \"#040506\"]\n[tests]\nextra_commands = [\"make check\"]\n",
		"hours = 1.5\nclawd = true\n[types.x]\nlabel = \"why\"\n[types.y]\ncolors = \"coral\"\n")
	o, stderr := p.options(t)
	equal(t, "stderr", stderr, "")
	equal(t, "settings", words(o.hours, o.main, o.clawd, o.clawdSize, o.clawdStyle, *o.clawdColor, o.accessories, o.rareRate, o.extraTests), "1.5 false true large pixel [79 209 197] false 0.5 [make check]")
	equal(t, "type x", words(o.types["x"].label, *o.types["x"].colors), "why [[1 2 3] [4 5 6]]")
	equal(t, "type y", words(*o.types["y"].colors), "[[255 127 107] [255 127 107]]")
	o, _ = p.options(t, "--hours=9", "--main", "--no-clawd", "--clawd-size", "small", "--clawd-style", "text", "--clawd-color", "010203", "--accessories", "--done")
	equal(t, "flags", words(o.hours, o.main, o.clawd, o.clawdSize, o.clawdStyle, *o.clawdColor, o.accessories, o.showAll), "9 true false small text [1 2 3] true true")
}

func TestWrongConfig(t *testing.T) {
	p := places(t)
	p.set(t, "hours = \"x\"\nmain = 3\nclawd = 1\nclawd_size = \"huge\"\nclawd_color = 7\nrare_rate = 2\nunknown = 1\ntests = 4\n[types]\nz = 1\n[types.x]\ncolors = [\"nope\"]\nlabel = \"\"\n", "hours = 2\n")
	o, stderr := p.options(t)
	equal(t, "hours", o.hours, 2)
	contains(t, stderr, "ignored invalid values", "hours, main, clawd, clawd_size, clawd_color, rare_rate, types.x.colors, types.x.label, types.z, tests")
	equal(t, "lines", strings.Count(stderr, "\n"), 1)
	p.set(t, "hours = \n = 3", "hours = 4")
	o, stderr = p.options(t)
	equal(t, "hours", o.hours, 4)
	contains(t, stderr, "skipped", "agent-watch.toml")
	equal(t, "lines", strings.Count(stderr, "\n"), 1)
}

func TestColours(t *testing.T) {
	for _, v := range []string{"#D97757", "D97757", "d97757", "orange", "Orange"} {
		if c, err := readColour(v); err != nil || *c != orange {
			t.Errorf("%s: %v %v", v, c, err)
		}
	}
	if c, err := readColour("accent"); c != nil || err != nil {
		t.Error("accent", c, err)
	}
	for _, v := range []string{"nope", "#12345", "12345g", "#1234567", "", "D97757\n", "+12345"} {
		_, err := readColour(v)
		if err == nil {
			t.Fatalf("%q is no colour", v)
		}
		contains(t, err.Error(), "RRGGBB", "coral", "accent")
		lacks(t, err.Error(), "\n")
	}
}

func TestArguments(t *testing.T) {
	for _, args := range [][]string{{"--nope"}, {"x"}, {"--hours"}, {"--hours", "x"}, {"--clawd-size", "huge"}, {"--all=1"}, {"--no-all"}, {"--force-rare", "x"}, {"--interval", "0"}} {
		if err := run(args); err == nil {
			t.Errorf("%v was accepted", args)
		}
	}
	out := captured(t, &os.Stdout, func() { _ = run([]string{"--help"}) })
	equal(t, "help", out, help)
	for _, m := range regexp.MustCompile(`(?m)^  agent-watch (--[a-z-]+)`).FindAllStringSubmatch(help, -1) { // every option it describes exists
		if _, err := parseArguments([]string{m[1]}); err != nil && strings.Contains(err.Error(), "unknown") {
			t.Error(err)
		}
	}
	for _, s := range settings {
		contains(t, help, "\n  "+s.name+" = ")
	}
}

// ---------- kitty ----------

type fakeKitty struct {
	calls [][]string
	fail  string // the command that kitty refuses
	tab   *kittyTab
}

func fake(t *testing.T, tab *kittyTab) *fakeKitty {
	t.Setenv("TMUX", "")
	k := &fakeKitty{tab: tab}
	swap(t, &kittySocket, func() string { return "unix:@k" })
	swap(t, &kittyRC, func(args ...string) (string, error) {
		k.calls = append(k.calls, args)
		if k.fail != "" && slices.Contains(args, k.fail) {
			return "", refused("no " + k.fail)
		}
		return "", nil
	})
	swap(t, &kittyWindow, func(id string) (*kittyTab, *kittyWin) {
		if k.tab == nil {
			return nil, nil
		}
		return k.tab, &k.tab.Windows[0]
	})
	return k
}

func TestSplit(t *testing.T) {
	t.Setenv("KITTY_WINDOW_ID", "7")
	t.Setenv("XDG_CONFIG_HOME", "/conf")
	for _, c := range []struct {
		columns         int
		where, location string
	}{{200, "right", "--location=vsplit"}, {100, "bottom", "--location=hsplit"}} {
		k := fake(t, &kittyTab{Windows: []kittyWin{{ID: 7, Columns: c.columns}}})
		out := captured(t, &os.Stdout, func() {
			if err := split([]string{"--split", "--done", "--no-main"}, "teal"); err != nil {
				t.Error(err)
			}
		})
		contains(t, out, "agent-watch opened in a split", c.where)
		equal(t, "layout", fmt.Sprint(k.calls[0]), "[goto-layout --match window_id:7 splits]")
		launch := k.calls[1]
		for _, want := range []string{"launch", c.location, "--keep-focus", "window_id:7", "--env=XDG_CONFIG_HOME=/conf", self()} {
			if !slices.Contains(launch, want) {
				t.Errorf("no %s in %v", want, launch)
			}
		}
		equal(t, "arguments", fmt.Sprint(launch[slices.Index(launch, self())+1:]), "[--follow=7 --auto-place="+c.where+" --done --no-main --clawd-color=teal]")
		if _, err := parseArguments(launch[slices.Index(launch, self())+1:]); err != nil {
			t.Error(err)
		}
	}
	for fail, want := range map[string]string{"splits": "enabled_layouts", "launch": "refused the split"} {
		fake(t, &kittyTab{Windows: []kittyWin{{ID: 7}}}).fail = fail
		err := split(nil, "")
		if err == nil {
			t.Fatal("no error")
		}
		contains(t, err.Error(), want, "no "+fail)
	}
}

func TestSplitWithoutKitty(t *testing.T) {
	t.Setenv("TMUX", "")
	t.Setenv("TERM", "xterm")
	t.Setenv("KITTY_WINDOW_ID", "")
	_ = os.Unsetenv("KITTY_WINDOW_ID")
	swap(t, &kittySocket, func() string { return "" })
	err := split(nil, "")
	contains(t, err.Error(), "neither kitty nor tmux")
	lacks(t, err.Error(), "listen_on")
	var f failure
	if !errors.As(err, &f) {
		t.Error("not for the user")
	}
}

func TestSessionIn(t *testing.T) {
	for _, c := range []struct {
		cmdline []string
		want    string
	}{{[]string{"claude"}, "/p"}, {[]string{"/home/u/.local/bin/claude", "--resume"}, "/p"}, {[]string{"node", "/x/node_modules/@anthropic-ai/claude-code/cli.js"}, "/p"},
		{[]string{"fish"}, noSession}, {[]string{"python3", "/x/claude-notes.py"}, noSession}, {nil, noSession}} {
		win := kittyWin{ID: 7}
		win.Foreground = append(win.Foreground, struct {
			PID     int
			Cmdline []string
			Cwd     string
		}{5, c.cmdline, "/p"})
		fake(t, &kittyTab{Windows: []kittyWin{win}})
		got, pid := sessionIn("7")
		equal(t, fmt.Sprint(c.cmdline), got, c.want)
		equal(t, "process", pid, 5*b2i(c.want == "/p"))
	}
	fake(t, nil)
	got, _ := sessionIn("7")
	equal(t, "no window", got, closed)
}

func TestFollower(t *testing.T) {
	states := []string{"/p/one", "/p/one", noSession, "/p/two", closed}
	swap(t, &sessionIn, func(string) (string, int) { s := states[0]; states = states[1:]; return s, 5 })
	f := newFollower("7")
	for _, c := range []struct {
		at            float64
		changed       bool
		project, note string
	}{{100, true, "/p/one", ""}, {101, false, "/p/one", ""}, {104, false, "/p/one", ""}, {108, true, "", "No Claude session"}, {112, true, "/p/two", ""}, {116, true, "", "closed"}} {
		equal(t, fmt.Sprint(c.at), f.poll(c.at), c.changed)
		equal(t, "project", f.project(), c.project)
		contains(t, f.note(), c.note)
	}
}

func TestPlacer(t *testing.T) {
	tab := func() *kittyTab {
		return &kittyTab{Layout: "splits", IsFocused: true, Windows: []kittyWin{{ID: 7}, {ID: 3, IsActive: true}}}
	}
	settle := func(p *Placer, w int, at float64) { p.check(w, 40, at); p.check(w, 40, at+.6) }
	k := fake(t, tab())
	p := &Placer{placement: "right", window: "7"}
	p.check(40, 40, 0)
	p.check(40, 40, .2)
	equal(t, "too soon", len(k.calls), 0)
	p.check(40, 40, .6)
	equal(t, "calls", fmt.Sprint(k.calls), "[[focus-window --match id:7] [action layout_action move_to_screen_edge bottom] [action layout_action bias 40] [focus-window --match id:3]]")
	equal(t, "placement", p.placement, "bottom")
	settle(p, 150, 5) // not yet wide enough to go back
	equal(t, "stays", p.placement, "bottom")
	settle(p, 170, 9)
	equal(t, "goes back", p.placement, "right")
	n := len(k.calls)
	p.check(170, 40, 20)
	equal(t, "no repeat", len(k.calls), n)

	k = fake(t, tab())
	k.tab.IsFocused = false
	p = &Placer{placement: "right", window: "7"}
	settle(p, 40, 1)
	equal(t, "not focused", len(k.calls), 0)
	k.tab.IsFocused = true
	p.check(40, 40, 4)
	equal(t, "tries again", p.placement, "bottom")

	k = fake(t, tab())
	k.tab.Layout = "tall"
	p = &Placer{placement: "right", window: "7"}
	settle(p, 40, 1)
	equal(t, "another layout", len(k.calls), 0)

	k = fake(t, tab())
	k.fail = "bias"
	p = &Placer{placement: "right", window: "7"}
	settle(p, 40, 1)
	equal(t, "gives up", p.off, true)
	equal(t, "gives the focus back", fmt.Sprint(k.calls[len(k.calls)-1]), "[focus-window --match id:3]")
}
