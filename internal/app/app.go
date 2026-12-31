// Package app is the program: its arguments and its main loop.
package app

import (
	"cmp"
	"fmt"
	"os"
	"os/signal"
	"slices"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/RenTheProgrammer/shellevision/internal/clock"
	"github.com/RenTheProgrammer/shellevision/internal/dashboard"
	"github.com/RenTheProgrammer/shellevision/internal/demo"
	"github.com/RenTheProgrammer/shellevision/internal/kit"
	"github.com/RenTheProgrammer/shellevision/internal/mux"
	"github.com/RenTheProgrammer/shellevision/internal/notify"
	"github.com/RenTheProgrammer/shellevision/internal/terminal"
	"github.com/RenTheProgrammer/shellevision/internal/transcript"
	"github.com/RenTheProgrammer/shellevision/internal/update"
	"golang.org/x/sys/unix"
)

// program is a running shellevision.
type program struct {
	args             arguments
	envColour        string
	opts             dashboard.Settings
	follower         *mux.Follower
	project          string
	dirs             []string
	agents, sessions map[string]*transcript.Agent
	demo             *demo.Show // or nil
}

func newProgram(args arguments, envColour string) (*program, error) {
	d := &program{args: args, envColour: envColour, agents: map[string]*transcript.Agent{}, sessions: map[string]*transcript.Agent{}}
	if args.demo {
		d.demo = demo.New(clock.Now(), args.once)
	} else if !args.all {
		d.project = kit.Getwd()
		if args.follow != "" {
			d.follower = mux.NewFollower(args.follow)
			d.follower.Poll(clock.Now())
			d.project = d.follower.Project()
		}
	}
	return d, d.open(args.done)
}

// open reads the settings and looks up the directories of the current project.
func (d *program) open(showAll bool) (err error) {
	d.opts.Version = update.Version
	d.opts.Options, err = d.args.options(cmp.Or(d.project, kit.Getwd()), showAll, d.envColour)
	d.dirs = nil
	if d.demo != nil {
		d.opts.Main, d.opts.Notify = true, nil // nobody waits for its news
		return err
	}
	if d.args.all || d.project != "" {
		d.dirs = transcript.ProjectDirs(d.args.all, d.project)
	}
	return err
}

// discover looks for new agents.
func (d *program) discover() {
	if d.demo == nil {
		transcript.Discover(d.agents, d.dirs, d.opts.Hours)
	}
}

func (d *program) read() {
	if d.demo != nil {
		d.agents, d.sessions = d.demo.Update(clock.Now())
		return
	}
	transcript.UpdateAll(d.agents)
	pid := 0
	if d.follower != nil {
		pid = d.follower.PID
	}
	if d.opts.Main && (d.args.all || d.project != "") {
		transcript.FindSessions(d.sessions, d.dirs, pid)
	} else {
		clear(d.sessions)
	}
}

func (d *program) view() dashboard.View {
	v := dashboard.View{Agents: transcript.ByPath(d.agents), Sessions: transcript.ByPath(d.sessions), Project: d.project, Opts: &d.opts}
	if d.demo != nil {
		v.Project = "demo"
	}
	v.Big = !d.args.once && !d.args.noBig && mux.KittyTitle()
	if d.follower != nil {
		v.Note = d.follower.Note()
	}
	return v
}

func (d *program) watch() error {
	out := os.Stdout
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGINT)
	_, _ = out.WriteString("\x1b[?1049h\x1b[?25l\x1b]2;shellevision\x07")
	restoreKeys := terminal.KeysAtOnce(0)
	var images *dashboard.Sprites
	asked := false
	defer func() {
		if images != nil {
			images.Forget()
			_, graphics := images.Flush(nil, 0)
			_, _ = out.WriteString(graphics)
		}
		if restoreKeys != nil {
			restoreKeys()
		}
		_, _ = out.WriteString("\x1b[?25h\x1b[?1049l")
	}()
	var placer *mux.Placer
	if d.args.autoPlace != "" {
		if me := os.Getenv("KITTY_WINDOW_ID"); mux.IsPane(d.args.follow) && mux.InTmux() {
			placer = &mux.Placer{Placement: d.args.autoPlace, Window: os.Getenv("TMUX_PANE"), Beside: d.args.follow}
		} else if me != "" {
			placer = &mux.Placer{Placement: d.args.autoPlace, Window: me}
		}
	}
	var newer atomic.Value // the name of a newer release
	if d.opts.UpdateCheck {
		go func() {
			for ; ; time.Sleep(24 * time.Hour) {
				newer.Store(update.NewerRelease())
			}
		}()
	}
	running := update.Running()
	interval := time.Duration(d.args.interval * float64(time.Second))
	watcher := notify.NewWatcher(d.opts.Notify)
	lastScan, lastRead := 0.0, 0.0
	for tick := 0; ; tick++ {
		now, news := clock.Now(), false
		if d.follower != nil && d.follower.Poll(now) {
			d.project = d.follower.Project()
			clear(d.agents)
			if err := d.open(d.opts.ShowAll); err != nil {
				return err
			}
			watcher = notify.NewWatcher(d.opts.Notify)
			lastScan, lastRead = 0, 0
		}
		if now-lastScan > 3 {
			d.discover()
			d.opts.Replaced = running.Replaced()
			lastScan = now
		}
		if now-lastRead > 1 {
			d.read()
			lastRead = now
			news = true
		}
		w, h := terminal.PaneSize()
		if placer != nil {
			placer.Check(w, h, now)
		}
		pixel := d.opts.ClawdStyle == "pixel" && restoreKeys != nil
		if pixel && !asked {
			asked = true
			if terminal.DrawsImages(0, out) {
				images = dashboard.NewSprites()
			}
		}
		d.opts.Sprites = nil
		if pixel {
			d.opts.Sprites = images
		}
		if images != nil {
			images.Measure(terminal.WindowSize(1))
			images.Clock = float64(tick)
		}
		d.opts.Newer, _ = newer.Load().(string)
		v := d.view()
		lines, graphics := v.Frame(w, h, tick), ""
		if images != nil {
			lines, graphics = images.Flush(lines, h)
		}
		// synchronized update (no flicker), home, draw, clear the rest
		_, err := out.WriteString("\x1b[?2026h\x1b[H" + strings.Join(lines, "\x1b[K\n") + "\x1b[K\x1b[J" + graphics + "\x1b[?2026l")
		if err != nil {
			return nil // the terminal is gone
		}
		if news { // once it is drawn, because that also finds out who still has agents at work
			for _, m := range watcher.News(v.Agents, v.Sessions, now) {
				notify.Send(out, m, mux.KittyTitle())
			}
		}
		parts := 1
		if images != nil && len(images.Live) > 0 {
			parts = 3
		}
		for part := range parts { // images also move between two ticks
			if part > 0 {
				images.Clock = float64(tick) + float64(part)/float64(parts)
				_, graphics := images.Flush(v.Frame(w, h, tick), h)
				_, _ = out.WriteString("\x1b[?2026h" + graphics + "\x1b[?2026l")
			}
			pressed := false
			if wait := interval / time.Duration(parts); restoreKeys != nil {
				pressed = terminal.Readable(0, wait)
			} else {
				time.Sleep(wait)
			}
			select {
			case <-signals:
				return nil
			default:
			}
			if pressed {
				typed := make([]byte, 64)
				n, err := unix.Read(0, typed)
				if n == 0 || err != nil && err != unix.EINTR {
					return nil
				}
				if slices.ContainsFunc(terminal.Keys(typed[:max(0, n)]), d.press) {
					return nil
				}
				break
			}
		}
	}
}

// press does what a key is for, and tells whether that is to quit.
func (d *program) press(key string) (quit bool) {
	o := &d.opts
	switch key {
	case "q", "Q":
		return true
	case "a", "A":
		o.ShowAll = !o.ShowAll
	case "up", "left", "k":
		o.Select(-1)
	case "down", "right", "j":
		o.Select(1)
	case "enter":
		o.Opened = o.Selected != "" && !o.Opened
	case "esc":
		return !o.Back()
	}
	return false
}

// Run is the whole program. An error is a message for the user.
func Run(args []string) error {
	a, err := parseArguments(args)
	if err != nil {
		return kit.Failure("shellevision: " + err.Error() + " (see shellevision --help)")
	}
	if a.help {
		fmt.Print(help)
		return nil
	}
	if a.version {
		fmt.Println("shellevision " + update.Version)
		return nil
	}
	if a.checkUpdate {
		text, err := update.AskNow()
		if err == nil {
			fmt.Println(text)
		}
		return err
	}
	envColour := ""
	if a.colour == nil {
		envColour = cmp.Or(os.Getenv("SHELLEVISION_CLAWD_COLOR"), os.Getenv("AGENT_WATCH_CLAWD_COLOR")) // its old name
	}
	if a.split {
		if _, err := a.options(kit.Getwd(), false, envColour); err != nil { // reports a bad colour before a pane opens
			return kit.Failure("shellevision: " + err.Error())
		}
		return mux.Split(args, envColour)
	}
	d, err := newProgram(a, envColour)
	if err != nil {
		return kit.Failure("shellevision: " + err.Error())
	}
	if !a.once {
		return d.watch()
	}
	d.discover()
	d.read()
	w, _ := terminal.PaneSize()
	fmt.Println(strings.Join(d.view().Frame(w, 10_000, 0), "\n"))
	return nil
}
