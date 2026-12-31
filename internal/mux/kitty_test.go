package mux

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/RenTheProgrammer/shellevision/internal/kit"
	"github.com/RenTheProgrammer/shellevision/internal/testkit"
)

// ---------- kitty ----------

type fakeKitty struct {
	calls [][]string
	fail  string // the command that kitty refuses
	tab   *kittyTab
}

func fake(t *testing.T, tab *kittyTab) *fakeKitty {
	t.Setenv("TMUX", "")
	k := &fakeKitty{tab: tab}
	testkit.Swap(t, &kittySocket, func() string { return "unix:@k" })
	testkit.Swap(t, &kittyRC, func(args ...string) (string, error) {
		k.calls = append(k.calls, args)
		if k.fail != "" && slices.Contains(args, k.fail) {
			return "", refused("no " + k.fail)
		}
		return "", nil
	})
	testkit.Swap(t, &kittyWindow, func(id string) (*kittyTab, *kittyWin) {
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
		out := testkit.Captured(t, &os.Stdout, func() {
			if err := Split([]string{"--split", "--done", "--no-main"}, "teal"); err != nil {
				t.Error(err)
			}
		})
		testkit.Contains(t, out, "shellevision opened in a split", c.where)
		testkit.Equal(t, "layout", fmt.Sprint(k.calls[0]), "[goto-layout --match window_id:7 splits]")
		launch := k.calls[1]
		for _, want := range []string{"launch", c.location, "--keep-focus", "window_id:7", "--env=XDG_CONFIG_HOME=/conf", self()} {
			if !slices.Contains(launch, want) {
				t.Errorf("no %s in %v", want, launch)
			}
		}
		testkit.Equal(t, "arguments", fmt.Sprint(launch[slices.Index(launch, self())+1:]), "[--follow=7 --auto-place="+c.where+" --done --no-main --clawd-color=teal]")
	}
	for fail, want := range map[string]string{"splits": "enabled_layouts", "launch": "refused the split"} {
		fake(t, &kittyTab{Windows: []kittyWin{{ID: 7}}}).fail = fail
		err := Split(nil, "")
		if err == nil {
			t.Fatal("no error")
		}
		testkit.Contains(t, err.Error(), want, "no "+fail)
	}
}

func TestSplitWithoutKitty(t *testing.T) {
	t.Setenv("TMUX", "")
	t.Setenv("TERM", "xterm")
	t.Setenv("KITTY_WINDOW_ID", "")
	_ = os.Unsetenv("KITTY_WINDOW_ID")
	testkit.Swap(t, &kittySocket, func() string { return "" })
	err := Split(nil, "")
	testkit.Contains(t, err.Error(), "neither kitty nor tmux")
	testkit.Lacks(t, err.Error(), "listen_on")
	if _, ok := errors.AsType[kit.Failure](err); !ok {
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
		testkit.Equal(t, fmt.Sprint(c.cmdline), got, c.want)
		testkit.Equal(t, "process", pid, 5*kit.Btoi(c.want == "/p"))
	}
	fake(t, nil)
	got, _ := sessionIn("7")
	testkit.Equal(t, "no window", got, closed)
}

func TestFollower(t *testing.T) {
	states := []string{"/p/one", "/p/one", noSession, "/p/two", closed}
	testkit.Swap(t, &sessionIn, func(string) (string, int) { s := states[0]; states = states[1:]; return s, 5 })
	f := NewFollower("7")
	for _, c := range []struct {
		at            float64
		changed       bool
		project, note string
	}{{100, true, "/p/one", ""}, {101, false, "/p/one", ""}, {104, false, "/p/one", ""}, {108, true, "", "No Claude session"}, {112, true, "/p/two", ""}, {116, true, "", "closed"}} {
		testkit.Equal(t, fmt.Sprint(c.at), f.Poll(c.at), c.changed)
		testkit.Equal(t, "project", f.Project(), c.project)
		testkit.Contains(t, f.Note(), c.note)
	}
}

func TestPlacer(t *testing.T) {
	tab := func() *kittyTab {
		return &kittyTab{Layout: "splits", IsFocused: true, Windows: []kittyWin{{ID: 7}, {ID: 3, IsActive: true}}}
	}
	settle := func(p *Placer, w int, at float64) { p.Check(w, 40, at); p.Check(w, 40, at+.6) }
	k := fake(t, tab())
	p := &Placer{Placement: "right", Window: "7"}
	p.Check(40, 40, 0)
	p.Check(40, 40, .2)
	testkit.Equal(t, "too soon", len(k.calls), 0)
	p.Check(40, 40, .6)
	testkit.Equal(t, "calls", fmt.Sprint(k.calls), "[[focus-window --match id:7] [action layout_action move_to_screen_edge bottom] [action layout_action bias 40] [focus-window --match id:3]]")
	testkit.Equal(t, "placement", p.Placement, "bottom")
	settle(p, 150, 5) // not yet wide enough to go back
	testkit.Equal(t, "stays", p.Placement, "bottom")
	settle(p, 170, 9)
	testkit.Equal(t, "goes back", p.Placement, "right")
	n := len(k.calls)
	p.Check(170, 40, 20)
	testkit.Equal(t, "no repeat", len(k.calls), n)

	k = fake(t, tab())
	k.tab.IsFocused = false
	p = &Placer{Placement: "right", Window: "7"}
	settle(p, 40, 1)
	testkit.Equal(t, "not focused", len(k.calls), 0)
	k.tab.IsFocused = true
	p.Check(40, 40, 4)
	testkit.Equal(t, "tries again", p.Placement, "bottom")

	k = fake(t, tab())
	k.tab.Layout = "tall"
	p = &Placer{Placement: "right", Window: "7"}
	settle(p, 40, 1)
	testkit.Equal(t, "another layout", len(k.calls), 0)

	k = fake(t, tab())
	k.fail = "bias"
	p = &Placer{Placement: "right", Window: "7"}
	settle(p, 40, 1)
	testkit.Equal(t, "gives up", p.off, true)
	testkit.Equal(t, "gives the focus back", fmt.Sprint(k.calls[len(k.calls)-1]), "[focus-window --match id:3]")
}
