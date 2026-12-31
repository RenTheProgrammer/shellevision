package mux

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/RenTheProgrammer/shellevision/internal/kit"
	"github.com/RenTheProgrammer/shellevision/internal/testkit"
)

func fakeTmux(t *testing.T, answers map[string]string, fail string) *[][]string {
	t.Setenv("TMUX", "/tmp/tmux-1/default,1,0")
	t.Setenv("TMUX_PANE", "%3")
	calls := &[][]string{}
	testkit.Swap(t, &tmux, func(args ...string) (string, error) {
		*calls = append(*calls, args)
		if args[0] == fail {
			return "", refused("no")
		}
		return answers[args[0]], nil
	})
	return calls
}

func TestSplitInTmux(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/conf")
	t.Setenv("KITTY_WINDOW_ID", "7") // tmux wins, also inside kitty
	for width, want := range map[string]string{"200": "right -h 34%", "100": "bottom -v 40%"} {
		calls := fakeTmux(t, map[string]string{"display-message": width}, "")
		place, side, share := strings.Fields(want)[0], strings.Fields(want)[1], strings.Fields(want)[2]
		out := testkit.Captured(t, &os.Stdout, func() {
			if err := Split([]string{"--split", "--all"}, ""); err != nil {
				t.Error(err)
			}
		})
		testkit.Contains(t, out, place)
		testkit.Equal(t, "command", fmt.Sprint((*calls)[1]), fmt.Sprintf("[split-window -d %s -l %s -t %%3 -c %s -e XDG_CONFIG_HOME=/conf %s --follow=%%3 --auto-place=%s --all]", side, share, kit.Getwd(), self(), place))
	}
	fakeTmux(t, nil, "split-window")
	testkit.Contains(t, Split(nil, "").Error(), "tmux refused the split: no")
}

func TestPaneSession(t *testing.T) {
	fakeTmux(t, map[string]string{"list-panes": "%1\t/dev/pts/1\t/p/a b\n%2\t/dev/pts/2\t/p/two"}, "")
	testkit.Swap(t, &processesOn, func(tty string) (string, error) {
		return map[string]string{"/dev/pts/1": "  10 Ss   -zsh\n  11 S+   claude --resume\n  12 S+   node x", "/dev/pts/2": " 20 T claude\n 21 S+ vim claude.md"}[tty], nil
	})
	for id, want := range map[string]string{"%1": "/p/a b 11", "%2": noSession + " 0", "%9": closed + " 0"} {
		dir, pid := sessionIn(id)
		testkit.Equal(t, id, fmt.Sprintf("%s %d", dir, pid), want)
	}
	fakeTmux(t, nil, "list-panes")
	dir, _ := sessionIn("%1")
	testkit.Equal(t, "no tmux any more", dir, closed)
}

func TestPlacerInTmux(t *testing.T) {
	settle := func(p *Placer, w int, at float64) { p.Check(w, 40, at); p.Check(w, 40, at+.6) }
	calls := fakeTmux(t, map[string]string{"display-message": "0"}, "")
	p := &Placer{Placement: "right", Window: "%4", Beside: "%3"}
	settle(p, 40, 1)
	testkit.Equal(t, "down", fmt.Sprint((*calls)[1]), "[move-pane -d -v -l 40% -s %4 -t %3]")
	settle(p, 170, 9)
	testkit.Equal(t, "back", fmt.Sprint((*calls)[3]), "[move-pane -d -h -l 34% -s %4 -t %3]")
	calls = fakeTmux(t, map[string]string{"display-message": "1"}, "")
	settle(p, 40, 20)
	testkit.Equal(t, "zoomed", len(*calls), 1)
	testkit.Equal(t, "later", p.due > 0, true)
	fakeTmux(t, nil, "move-pane")
	p.Check(40, 40, 30)
	testkit.Equal(t, "gives up", p.off, true)
}

func TestTitleOnlyInKitty(t *testing.T) {
	t.Setenv("KITTY_WINDOW_ID", "7") // inherited by a terminal that was started from kitty
	for term, want := range map[string]bool{"xterm-kitty": true, "xterm-ghostty": false, "tmux-256color": false} {
		t.Setenv("TERM", term)
		testkit.Equal(t, term, KittyTitle(), want)
	}
}

func TestCommandErrors(t *testing.T) {
	_, err := command("sh", "-c", "echo why >&2; exit 3")
	var no refused
	testkit.Equal(t, "refused", errors.As(err, &no) && no == "why", true)
	_, err = command("no-such-program-here")
	testkit.Equal(t, "missing", err != nil && !errors.As(err, &no), true)
	out, _ := command("printf", "a\tb\n")
	testkit.Equal(t, "output", slices.Equal([]string{out}, []string{"a\tb"}), true)
}
