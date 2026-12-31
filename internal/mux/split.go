// Package mux opens a pane next to a Claude session, follows that session and moves the pane, in kitty and in tmux.
package mux

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strconv"

	"github.com/RenTheProgrammer/shellevision/internal/kit"
	"github.com/RenTheProgrammer/shellevision/internal/terminal"
)

// Opening a pane in kitty, following the window it was opened from, and moving it along with the window's shape.

const (
	sideBias, bottomBias = 34, 40 // the pane's share (%) of the tab, on the right and at the bottom
	minSide              = 46     // fewest columns for a pane on the right (cards need 40)
	hysteresis           = 10     // extra columns needed before moving back to the right
)

// What a followed window may hold instead of a session's folder.
const closed, unasked, noSession = "\x00closed", "\x00unasked", ""

// Placer moves our own pane between the right and the bottom of its tab as the window is resized.
type Placer struct {
	Placement, Window string
	Beside            string // in tmux, the pane it was opened from
	off               bool
	w, h              int
	due               float64 // when to look at the current size; 0 once it has been handled
}

// Check moves the pane once its size has settled, if it should be on the other side.
func (p *Placer) Check(w, h int, now float64) {
	if p.off {
		return
	}
	if w != p.w || h != p.h {
		p.w, p.h, p.due = w, h, now+0.5
		return
	}
	if p.due == 0 || now < p.due {
		return
	}
	p.due = 0
	if to := p.target(w); to != "" {
		moved, err := p.move(to)
		if err != nil {
			p.off = true
		} else if !moved {
			p.due = now + 2
		}
	}
}

func (p *Placer) target(w int) string {
	if p.Placement == "right" && w < minSide {
		return "bottom"
	}
	if p.Placement == "bottom" && w*sideBias >= (minSide+hysteresis)*100 { // a pane at the bottom is as wide as the tab
		return "right"
	}
	return ""
}

// move is false when our tab isn't focused: try again later.
func (p *Placer) move(to string) (moved bool, err error) {
	if IsPane(p.Window) {
		return p.moveInTmux(to)
	}
	tab, _ := kittyWindow(p.Window)
	if tab == nil {
		return false, errors.New("kitty window not found")
	}
	if tab.Layout != "splits" { // changed by hand: leave it alone
		return true, nil
	}
	if !tab.IsFocused {
		return false, nil
	}
	active := ""
	for _, w := range tab.Windows {
		if w.IsActive {
			active = strconv.Itoa(w.ID)
			break
		}
	}
	bias := bottomBias
	if to == "right" {
		bias = sideBias
	}
	run := func(args ...string) {
		if err == nil {
			_, err = kittyRC(args...)
		}
	}
	// layout_action always works on the tab's active window
	run("focus-window", "--match", "id:"+p.Window)
	run("action", "layout_action", "move_to_screen_edge", to)
	if err == nil {
		p.Placement = to
	}
	run("action", "layout_action", "bias", strconv.Itoa(bias))
	if active != "" && active != p.Window {
		if _, back := kittyRC("focus-window", "--match", "id:"+active); err == nil {
			err = back
		}
	}
	return err == nil, err
}

func self() string {
	me, err := os.Executable()
	if err != nil {
		return os.Args[0]
	}
	return me
}

// unreachable says how to get a dashboard next to the session without kitty's remote control.
func unreachable(why string) error {
	me := self()
	if _, err := exec.LookPath("shellevision"); err == nil {
		me = "shellevision"
	}
	text := fmt.Sprintf("shellevision: can't open a split: %s.\nRun %s in a pane of your terminal instead, or start tmux, where --split works too.", why, me)
	if isKitty() {
		text += "\nTo let --split reach kitty, add this line to ~/.config/kitty/kitty.conf and restart kitty:\n    listen_on unix:@kitty"
	}
	return kit.Failure(text)
}

// Split opens a pane that runs this program with the same arguments. envColour: a colour set by the environment, passed
// on as a flag because kitty launches the pane without this shell's environment.
func Split(args []string, envColour string) error {
	if InTmux() {
		return tmuxSplit(args, envColour)
	}
	socket := kittySocket()
	if socket == "" && !isKitty() {
		return unreachable("this is neither kitty nor tmux")
	}
	if socket == "" && !terminal.IsTerminal(0) { // with a terminal, kitty can also answer through that
		return unreachable("kitty has no remote-control socket")
	}
	me := os.Getenv("KITTY_WINDOW_ID")
	var match []string
	if me != "" {
		match = []string{"--match", "window_id:" + me}
	}
	problem := func(err error, refusal string) error {
		var no refused
		switch {
		case errors.As(err, &no):
			return kit.Failure(refusal)
		case socket == "":
			return unreachable("kitty didn't answer: " + err.Error())
		}
		return kit.Failure("shellevision: kitty didn't answer: " + err.Error())
	}
	// kitty only honours vsplit/hsplit in the splits layout
	if _, err := kittyRC(slices.Concat([]string{"goto-layout"}, match, []string{"splits"})...); err != nil {
		var no refused
		if socket == "" && errors.As(err, &no) {
			return unreachable("kitty refused remote control or its splits layout: " + err.Error())
		}
		return problem(err, fmt.Sprintf("shellevision: kitty can't switch to the splits layout: %v\n"+
			"If enabled_layouts is set in ~/.config/kitty/kitty.conf, add splits to it.", err))
	}
	columns := 200
	if me != "" {
		if _, win := kittyWindow(me); win != nil && win.Columns > 0 {
			columns = win.Columns
		}
	}
	placement, location, bias := "bottom", "hsplit", bottomBias
	if columns*sideBias >= minSide*100 {
		placement, location, bias = "right", "vsplit", sideBias
	}
	launch := append([]string{"launch", "--location=" + location, fmt.Sprintf("--bias=%d", bias), "--title=shellevision", "--keep-focus",
		"--cwd=" + kit.Getwd()}, match...)
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		launch = append(launch, "--env=XDG_CONFIG_HOME="+xdg)
	}
	if _, err := kittyRC(append(launch, PaneCommand(args, me, placement, envColour)...)...); err != nil {
		return problem(err, fmt.Sprintf("shellevision: kitty refused the split: %v", err))
	}
	fmt.Println(opened(placement))
	return nil
}

func opened(placement string) string {
	if placement == "right" {
		return "shellevision opened in a split on the right."
	}
	return "shellevision opened in a split at the bottom."
}

// PaneCommand is what runs in the new pane. me: the window it is opened from.
func PaneCommand(args []string, me, placement, envColour string) []string {
	run := []string{self()}
	if me != "" {
		run = append(run, "--follow="+me)
	}
	run = append(run, "--auto-place="+placement)
	for _, a := range args {
		if a != "--split" {
			run = append(run, a)
		}
	}
	if envColour != "" {
		run = append(run, "--clawd-color="+envColour)
	}
	return run
}

// moveInTmux is move for tmux.
func (p *Placer) moveInTmux(to string) (bool, error) {
	zoomed, err := tmux("display-message", "-p", "-t", p.Window, "#{window_zoomed_flag}")
	if err != nil || zoomed == "1" { // moving would end the zoom
		return false, err
	}
	side, share := "-v", bottomBias
	if to == "right" {
		side, share = "-h", sideBias
	}
	if _, err := tmux("move-pane", "-d", side, "-l", fmt.Sprintf("%d%%", share), "-s", p.Window, "-t", p.Beside); err != nil {
		return false, err
	}
	p.Placement = to
	return true, nil
}
