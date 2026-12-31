package mux

import (
	"cmp"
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

	"github.com/RenTheProgrammer/shellevision/internal/kit"
)

// KittyTitle tells whether a double-size title works: this terminal itself has to be kitty. KITTY_WINDOW_ID doesn't show
// that, because another terminal started from kitty inherits it.
func KittyTitle() bool { return os.Getenv("TERM") == "xterm-kitty" }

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
		pid = kit.Atoi(fields[1])
	}
	runtime := cmp.Or(os.Getenv("XDG_RUNTIME_DIR"), fmt.Sprintf("/run/user/%d", os.Getuid()))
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
		if m := socketPID.FindStringSubmatch(s); m != nil && ancestors[kit.Atoi(m[1])] {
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

// Error makes it an error.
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

// sessionIn is the folder and process id of the Claude session in that kitty window. The folder is noSession when none
// runs there, closed when kitty doesn't know the window (any more).
var sessionIn = func(id string) (string, int) {
	if IsPane(id) {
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
	PID           int
}

// NewFollower follows a kitty window or a tmux pane.
func NewFollower(window string) *Follower { return &Follower{window: window, state: unasked} }

// Poll is true when what runs in the window changed (always on the first call).
func (f *Follower) Poll(now float64) bool {
	if f.last != 0 && now-f.last < 3 {
		return false
	}
	f.last = now
	was := f.state
	f.state, f.PID = sessionIn(f.window)
	return f.state != was
}

// Project is the folder of the followed session, or "".
func (f *Follower) Project() string {
	if f.state == closed || f.state == unasked {
		return ""
	}
	return f.state
}

// Note says why there is no session to show, or "".
func (f *Follower) Note() string {
	switch f.state {
	case closed:
		return "The window this pane was opened from is closed (q to quit)."
	case noSession:
		return "No Claude session in the window this pane was opened from. It shows the next one that starts there."
	}
	return ""
}
