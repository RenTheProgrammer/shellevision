package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Opening a pane in kitty, following the window it was opened from, and moving it along with the window's shape.

const (
	sideBias, bottomBias = 34, 40 // the pane's share (%) of the tab, on the right and at the bottom
	minSide              = 46     // fewest columns for a pane on the right (cards need 40)
	hysteresis           = 10     // extra columns needed before moving back to the right
)

// kittyTitle tells whether a double-size title works: this terminal itself has to be kitty. KITTY_WINDOW_ID doesn't show
// that, because another terminal started from kitty inherits it.
func kittyTitle() bool { return os.Getenv("TERM") == "xterm-kitty" }

func isKitty() bool {
	_, inside := os.LookupEnv("KITTY_WINDOW_ID")
	return inside || os.Getenv("TERM") == "xterm-kitty"
}

var socketPID = regexp.MustCompile(`-(\d+)$`)

// kittySocket is the remote-control socket of the kitty that owns this process: KITTY_LISTEN_ON, else a listen_on
// socket (kitty appends -{pid}) whose kitty is one of our ancestors. "" when kitty has no listen_on.
var kittySocket = func() string {
	if s := os.Getenv("KITTY_LISTEN_ON"); s != "" {
		return s
	}
	ancestors := map[int]bool{}
	for pid := os.Getpid(); pid > 1; {
		ancestors[pid] = true
		stat, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
		if err != nil {
			break
		}
		fields := strings.Fields(string(stat[strings.LastIndexByte(string(stat), ')')+1:]))
		if len(fields) < 2 {
			break
		}
		pid = atoi(fields[1])
	}
	runtime := or(os.Getenv("XDG_RUNTIME_DIR"), fmt.Sprintf("/run/user/%d", os.Getuid()))
	found, _ := filepath.Glob("/tmp/kitty-*")
	more, _ := filepath.Glob(filepath.Join(runtime, "kitty-*"))
	found = append(found, more...)
	if data, err := os.ReadFile("/proc/net/unix"); err == nil { // abstract sockets (unix:@name) only show up here
		for line := range strings.Lines(string(data)) {
			if f := strings.Fields(line); len(f) > 0 && strings.HasPrefix(f[len(f)-1], "@kitty") {
				found = append(found, f[len(f)-1])
			}
		}
	}
	for _, s := range found {
		if m := socketPID.FindStringSubmatch(s); m != nil && ancestors[atoi(m[1])] {
			return "unix:" + s
		}
	}
	return ""
}

// kittyRC runs one kitty remote-control command. An error carries what kitty wrote.
var kittyRC = func(args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	all := []string{"@"}
	if s := kittySocket(); s != "" {
		all = append(all, "--to", s)
	}
	cmd := exec.CommandContext(ctx, "kitty", append(all, args...)...)
	cmd.Stdin = os.Stdin // without a socket, kitty is asked through the terminal
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	var failed *exec.ExitError
	if errors.As(err, &failed) && ctx.Err() == nil {
		return "", refused(strings.TrimSpace(stderr.String()))
	}
	return string(out), err
}

// refused is kitty's own answer that it won't do something.
type refused string

func (r refused) Error() string { return string(r) }

type kittyWin struct {
	ID         int
	Columns    int
	IsActive   bool `json:"is_active"`
	Foreground []struct {
		PID     int
		Cmdline []string
		Cwd     string
	} `json:"foreground_processes"`
}

type kittyTab struct {
	Layout    string
	IsFocused bool `json:"is_focused"`
	Windows   []kittyWin
}

// kittyWindow is the tab and the window as kitty's ls describes them, or nil. Matches on the tab, because matching on
// the window would leave the tab's other windows out of the answer.
var kittyWindow = func(id string) (*kittyTab, *kittyWin) {
	out, err := kittyRC("ls", "--match-tab", "window_id:"+id)
	var all []struct{ Tabs []kittyTab }
	if err != nil || json.Unmarshal([]byte(out), &all) != nil {
		return nil, nil
	}
	for _, osWindow := range all {
		for t := range osWindow.Tabs {
			tab := &osWindow.Tabs[t]
			for w := range tab.Windows {
				if strconv.Itoa(tab.Windows[w].ID) == id {
					return tab, &tab.Windows[w]
				}
			}
		}
	}
	return nil, nil
}

// isClaude tells whether a command line is Claude Code: the claude binary, or node running the claude-code package.
func isClaude(cmdline []string) bool {
	return slices.ContainsFunc(cmdline[:min(2, len(cmdline))], func(x string) bool {
		return filepath.Base(x) == "claude" || strings.Contains(x, "@anthropic-ai/claude-code/")
	})
}

// What a followed window may hold instead of a session's folder.
const closed, unasked, noSession = "\x00closed", "\x00unasked", ""

// sessionIn is the folder and process id of the Claude session in that kitty window. The folder is noSession when none
// runs there, closed when kitty doesn't know the window (any more).
var sessionIn = func(id string) (string, int) {
	if isPane(id) {
		return paneSession(id)
	}
	_, win := kittyWindow(id)
	if win == nil {
		return closed, 0
	}
	for _, p := range win.Foreground {
		if isClaude(p.Cmdline) {
			return p.Cwd, p.PID
		}
	}
	return noSession, 0
}

// Follower follows the Claude session of the window a split pane was opened from, asking kitty every few seconds.
type Follower struct {
	window, state string
	last          float64
	pid           int
}

func newFollower(window string) *Follower { return &Follower{window: window, state: unasked} }

// poll is true when what runs in the window changed (always on the first call).
func (f *Follower) poll(now float64) bool {
	if f.last != 0 && now-f.last < 3 {
		return false
	}
	f.last = now
	was := f.state
	f.state, f.pid = sessionIn(f.window)
	return f.state != was
}

func (f *Follower) project() string {
	if f.state == closed || f.state == unasked {
		return ""
	}
	return f.state
}

func (f *Follower) note() string {
	switch f.state {
	case closed:
		return "The window this pane was opened from is closed (q to quit)."
	case noSession:
		return "No Claude session in the window this pane was opened from. It shows the next one that starts there."
	}
	return ""
}

// Placer moves our own pane between the right and the bottom of its tab as the window is resized.
type Placer struct {
	placement, window string
	beside            string // in tmux, the pane it was opened from
	off               bool
	w, h              int
	due               float64 // when to look at the current size; 0 once it has been handled
}

func (p *Placer) check(w, h int, now float64) {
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
	if p.placement == "right" && w < minSide {
		return "bottom"
	}
	if p.placement == "bottom" && w*sideBias >= (minSide+hysteresis)*100 { // a pane at the bottom is as wide as the tab
		return "right"
	}
	return ""
}

// move is false when our tab isn't focused: try again later.
func (p *Placer) move(to string) (moved bool, err error) {
	if isPane(p.window) {
		return p.moveInTmux(to)
	}
	tab, _ := kittyWindow(p.window)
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
	run("focus-window", "--match", "id:"+p.window)
	run("action", "layout_action", "move_to_screen_edge", to)
	if err == nil {
		p.placement = to
	}
	run("action", "layout_action", "bias", strconv.Itoa(bias))
	if active != "" && active != p.window {
		if _, back := kittyRC("focus-window", "--match", "id:"+active); err == nil {
			err = back
		}
	}
	return err == nil, err
}

// failure is a message for the user; the program ends with it.
type failure string

func (f failure) Error() string { return string(f) }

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
	if _, err := exec.LookPath("agent-watch"); err == nil {
		me = "agent-watch"
	}
	text := fmt.Sprintf("agent-watch: can't open a split: %s.\nRun %s in a pane of your terminal instead, or start tmux, where --split works too.", why, me)
	if isKitty() {
		text += "\nTo let --split reach kitty, add this line to ~/.config/kitty/kitty.conf and restart kitty:\n    listen_on unix:@kitty"
	}
	return failure(text)
}

// split opens a pane that runs this program with the same arguments. envColour: a colour set by the environment, passed
// on as a flag because kitty launches the pane without this shell's environment.
func split(args []string, envColour string) error {
	if inTmux() {
		return tmuxSplit(args, envColour)
	}
	socket := kittySocket()
	if socket == "" && !isKitty() {
		return unreachable("this is neither kitty nor tmux")
	}
	if socket == "" && !isTerminal(0) { // with a terminal, kitty can also answer through that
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
			return failure(refusal)
		case socket == "":
			return unreachable("kitty didn't answer: " + err.Error())
		}
		return failure("agent-watch: kitty didn't answer: " + err.Error())
	}
	// kitty only honours vsplit/hsplit in the splits layout
	if _, err := kittyRC(slices.Concat([]string{"goto-layout"}, match, []string{"splits"})...); err != nil {
		var no refused
		if socket == "" && errors.As(err, &no) {
			return unreachable("kitty refused remote control or its splits layout: " + err.Error())
		}
		return problem(err, fmt.Sprintf("agent-watch: kitty can't switch to the splits layout: %v\n"+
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
	launch := append([]string{"launch", "--location=" + location, fmt.Sprintf("--bias=%d", bias), "--title=agent-watch", "--keep-focus",
		"--cwd=" + getwd()}, match...)
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		launch = append(launch, "--env=XDG_CONFIG_HOME="+xdg)
	}
	if _, err := kittyRC(append(launch, paneCommand(args, me, placement, envColour)...)...); err != nil {
		return problem(err, fmt.Sprintf("agent-watch: kitty refused the split: %v", err))
	}
	fmt.Println(opened(placement))
	return nil
}

func opened(placement string) string {
	if placement == "right" {
		return "agent-watch opened in a split on the right."
	}
	return "agent-watch opened in a split at the bottom."
}

// paneCommand is what runs in the new pane. me: the window it is opened from.
func paneCommand(args []string, me, placement, envColour string) []string {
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
