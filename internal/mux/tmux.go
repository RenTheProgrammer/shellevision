package mux

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/RenTheProgrammer/shellevision/internal/kit"
)

// The same as in kitty.go, for tmux: opening a pane, following the pane it was opened from, and moving it. A pane's id
// starts with %, which tells it from a kitty window's.

// InTmux tells whether this runs in a tmux pane.
func InTmux() bool { return os.Getenv("TMUX") != "" && IsPane(os.Getenv("TMUX_PANE")) }

// IsPane tells a tmux pane from a kitty window.
func IsPane(id string) bool { return strings.HasPrefix(id, "%") }

// command runs a program that should answer at once. An error carries what it wrote.
func command(name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	var failed *exec.ExitError
	if errors.As(err, &failed) && ctx.Err() == nil {
		return "", refused(cmp.Or(strings.TrimSpace(stderr.String()), err.Error()))
	}
	return strings.TrimRight(string(out), "\n"), err
}

var tmux = func(args ...string) (string, error) { return command("tmux", args...) }

// processesOn lists what runs on a terminal, as process id, state and command line.
var processesOn = func(tty string) (string, error) {
	return command("ps", "-t", strings.TrimPrefix(tty, "/dev/"), "-o", "pid=,stat=,args=")
}

// paneSession is sessionIn for a tmux pane.
func paneSession(id string) (string, int) {
	panes, err := tmux("list-panes", "-a", "-F", "#{pane_id}\t#{pane_tty}\t#{pane_current_path}")
	if err != nil {
		return closed, 0
	}
	for line := range strings.Lines(panes) {
		pane := strings.SplitN(strings.TrimRight(line, "\n"), "\t", 3)
		if len(pane) < 3 || pane[0] != id {
			continue
		}
		processes, _ := processesOn(pane[1])
		for p := range strings.Lines(processes) {
			f := strings.Fields(p)
			if len(f) > 2 && strings.Contains(f[1], "+") && isClaude(f[2:]) { // +: in the foreground
				return pane[2], kit.Atoi(f[0])
			}
		}
		return noSession, 0
	}
	return closed, 0
}

// tmuxSplit is split for tmux.
func tmuxSplit(args []string, envColour string) error {
	me := os.Getenv("TMUX_PANE")
	out, err := tmux("display-message", "-p", "-t", me, "#{pane_width}")
	columns := kit.Atoi(strings.TrimSpace(out))
	if err != nil || columns == 0 {
		columns = 200
	}
	placement, side, share := placeFor(columns)
	split := []string{"split-window", "-d", side, "-l", share, "-t", me, "-c", kit.Getwd()}
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		split = append(split, "-e", "XDG_CONFIG_HOME="+xdg)
	}
	if _, err := tmux(slices.Concat(split, PaneCommand(args, me, placement, envColour))...); err != nil {
		return kit.Failure(fmt.Sprintf("shellevision: tmux refused the split: %v (it needs tmux 3.1 or newer)", err))
	}
	fmt.Println(opened(placement))
	return nil
}

func placeFor(columns int) (placement, side, share string) {
	if columns*sideBias >= minSide*100 {
		return "right", "-h", strconv.Itoa(sideBias) + "%"
	}
	return "bottom", "-v", strconv.Itoa(bottomBias) + "%"
}
