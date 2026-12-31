// agent-watch is a live, read-only dashboard of Claude Code subagents and their main session. help.txt describes it.
package main

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

//go:embed help.txt
var help string

// arguments are the command line. A nil or empty one was not given.
type arguments struct {
	all, done, once, split, noBig bool
	version, checkUpdate          bool
	main, clawd, accessories      *bool
	updateCheck                   *bool
	hours                         *float64
	size, style, rare, autoPlace  string
	colour                        *string
	follow                        string
	interval                      float64
	help                          bool
}

func parseArguments(args []string) (arguments, error) {
	a := arguments{interval: 0.12}
	switches := map[string]*bool{"all": &a.all, "done": &a.done, "once": &a.once, "split": &a.split, "no-big": &a.noBig, "help": &a.help,
		"version": &a.version, "check-update": &a.checkUpdate}
	choices := map[string]**bool{"main": &a.main, "clawd": &a.clawd, "accessories": &a.accessories, "update-check": &a.updateCheck}
	word := func(to *string, allowed ...string) func(string) bool {
		return func(v string) bool { *to = v; return len(allowed) == 0 || slices.Contains(allowed, v) }
	}
	values := map[string]func(string) bool{
		"clawd-size": word(&a.size, clawdSizes...), "clawd-style": word(&a.style, clawdStyles...), "force-rare": word(&a.rare, tiers...),
		"auto-place": word(&a.autoPlace, "right", "bottom"), "follow": word(&a.follow),
		"clawd-color": func(v string) bool { a.colour = &v; return true },
		"hours":       func(v string) bool { n, err := strconv.ParseFloat(v, 64); a.hours = &n; return err == nil },
		"interval":    func(v string) bool { n, err := strconv.ParseFloat(v, 64); a.interval = n; return err == nil && n > 0 },
	}
	for i := 0; i < len(args); i++ {
		if args[i] == "-h" {
			a.help = true
			continue
		}
		name, value, given := strings.Cut(strings.TrimPrefix(args[i], "--"), "=")
		if !strings.HasPrefix(args[i], "--") {
			return a, fmt.Errorf("unknown argument %s", args[i])
		}
		if set := switches[name]; set != nil && !given {
			*set = true
		} else if set := choices[strings.TrimPrefix(name, "no-")]; set != nil && !given {
			yes := !strings.HasPrefix(name, "no-")
			*set = &yes
		} else if read := values[name]; read != nil {
			if !given {
				if i++; i == len(args) {
					return a, fmt.Errorf("--%s needs a value", name)
				}
				value = args[i]
			}
			if !read(value) {
				return a, fmt.Errorf("--%s can't be %q", name, value)
			}
		} else {
			return a, fmt.Errorf("unknown option --%s", name)
		}
	}
	return a, nil
}

// options are the settings for a project: the flags win over the config files.
func (a arguments) options(path string, showAll bool, envColour string) (Options, error) {
	o := config(path)
	o.showAll, o.once, o.forceRare = showAll, a.once, a.rare
	for _, set := range []struct {
		to   *bool
		from *bool
	}{{&o.main, a.main}, {&o.clawd, a.clawd}, {&o.accessories, a.accessories}, {&o.updateCheck, a.updateCheck}} {
		if set.from != nil {
			*set.to = *set.from
		}
	}
	if a.hours != nil {
		o.hours = *a.hours
	}
	o.clawdSize, o.clawdStyle = or(a.size, o.clawdSize), or(a.style, o.clawdStyle)
	if a.colour != nil || envColour != "" {
		value := envColour
		if a.colour != nil {
			value = *a.colour
		}
		c, err := readColour(value)
		if err != nil {
			return o, err
		}
		o.clawdColor = c
	}
	return o, nil
}

// dashboard is a running agent-watch.
type dashboard struct {
	args             arguments
	envColour        string
	opts             Options
	follower         *Follower
	project          string
	dirs             []string
	agents, sessions map[string]*Agent
}

func newDashboard(args arguments, envColour string) (*dashboard, error) {
	d := &dashboard{args: args, envColour: envColour, agents: map[string]*Agent{}, sessions: map[string]*Agent{}}
	if !args.all {
		d.project = getwd()
		if args.follow != "" {
			d.follower = newFollower(args.follow)
			d.follower.poll(now())
			d.project = d.follower.project()
		}
	}
	return d, d.open(args.done)
}

// open reads the settings and looks up the directories of the current project.
func (d *dashboard) open(showAll bool) (err error) {
	d.opts, err = d.args.options(or(d.project, getwd()), showAll, d.envColour)
	d.dirs = nil
	if d.args.all || d.project != "" {
		d.dirs = projectDirs(d.args.all, d.project)
	}
	return err
}

func (d *dashboard) read() {
	updateAll(d.agents)
	pid := 0
	if d.follower != nil {
		pid = d.follower.pid
	}
	if d.opts.main && (d.args.all || d.project != "") {
		findSessions(d.sessions, d.dirs, pid)
	} else {
		clear(d.sessions)
	}
}

func (d *dashboard) view() view {
	v := view{agents: byPath(d.agents), sessions: byPath(d.sessions), project: d.project, opts: &d.opts}
	v.big = !d.args.once && !d.args.noBig && kittyTitle()
	if d.follower != nil {
		v.note = d.follower.note()
	}
	return v
}

func (d *dashboard) watch() error {
	out := os.Stdout
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGINT)
	_, _ = out.WriteString("\x1b[?1049h\x1b[?25l\x1b]2;agent-watch\x07")
	restoreKeys := keysAtOnce(0)
	var images *Sprites
	asked := false
	defer func() {
		if images != nil {
			images.forget()
			_, graphics := images.flush(nil, 0)
			_, _ = out.WriteString(graphics)
		}
		if restoreKeys != nil {
			restoreKeys()
		}
		_, _ = out.WriteString("\x1b[?25h\x1b[?1049l")
	}()
	var placer *Placer
	if d.args.autoPlace != "" {
		if me := os.Getenv("KITTY_WINDOW_ID"); isPane(d.args.follow) && inTmux() {
			placer = &Placer{placement: d.args.autoPlace, window: os.Getenv("TMUX_PANE"), beside: d.args.follow}
		} else if me != "" {
			placer = &Placer{placement: d.args.autoPlace, window: me}
		}
	}
	var newer atomic.Value // the name of a newer release
	if d.opts.updateCheck {
		go func() {
			for ; ; time.Sleep(24 * time.Hour) {
				newer.Store(updateNote())
			}
		}()
	}
	interval := time.Duration(d.args.interval * float64(time.Second))
	lastScan, lastRead := 0.0, 0.0
	for tick := 0; ; tick++ {
		now := now()
		if d.follower != nil && d.follower.poll(now) {
			d.project = d.follower.project()
			clear(d.agents)
			if err := d.open(d.opts.showAll); err != nil {
				return err
			}
			lastScan, lastRead = 0, 0
		}
		if now-lastScan > 3 {
			discover(d.agents, d.dirs, d.opts.hours)
			lastScan = now
		}
		if now-lastRead > 1 {
			d.read()
			lastRead = now
		}
		w, h := paneSize()
		if placer != nil {
			placer.check(w, h, now)
		}
		pixel := d.opts.clawdStyle == "pixel" && restoreKeys != nil
		if pixel && !asked {
			asked = true
			if drawsImages(0, out) {
				images = newSprites()
			}
		}
		d.opts.sprites = nil
		if pixel {
			d.opts.sprites = images
		}
		if images != nil {
			images.measure(windowSize(1))
			images.clock = float64(tick)
		}
		d.opts.newer, _ = newer.Load().(string)
		v := d.view()
		lines, graphics := v.frame(w, h, tick), ""
		if images != nil {
			lines, graphics = images.flush(lines, h)
		}
		// synchronized update (no flicker), home, draw, clear the rest
		_, err := out.WriteString("\x1b[?2026h\x1b[H" + strings.Join(lines, "\x1b[K\n") + "\x1b[K\x1b[J" + graphics + "\x1b[?2026l")
		if err != nil {
			return nil // the terminal is gone
		}
		parts := 1
		if images != nil && len(images.live) > 0 {
			parts = 3
		}
		for part := range parts { // images also move between two ticks
			if part > 0 {
				images.clock = float64(tick) + float64(part)/float64(parts)
				_, graphics := images.flush(v.frame(w, h, tick), h)
				_, _ = out.WriteString("\x1b[?2026h" + graphics + "\x1b[?2026l")
			}
			pressed := false
			if wait := interval / time.Duration(parts); restoreKeys != nil {
				pressed = readable(0, wait)
			} else {
				time.Sleep(wait)
			}
			select {
			case <-signals:
				return nil
			default:
			}
			if pressed {
				key := make([]byte, 1)
				if n, err := unix.Read(0, key); n == 0 || err != nil && err != unix.EINTR {
					return nil
				}
				switch key[0] {
				case 'q', 'Q', '\x1b':
					return nil
				case 'a', 'A':
					d.opts.showAll = !d.opts.showAll
				}
				break
			}
		}
	}
}

func run(args []string) error {
	a, err := parseArguments(args)
	if err != nil {
		return failure("agent-watch: " + err.Error() + " (see agent-watch --help)")
	}
	if a.help {
		fmt.Print(help)
		return nil
	}
	if a.version {
		fmt.Println("agent-watch " + version)
		return nil
	}
	if a.checkUpdate {
		text, err := checkUpdate()
		if err == nil {
			fmt.Println(text)
		}
		return err
	}
	envColour := ""
	if a.colour == nil {
		envColour = os.Getenv("AGENT_WATCH_CLAWD_COLOR")
	}
	if a.split {
		if _, err := a.options(getwd(), false, envColour); err != nil { // reports a bad colour before a pane opens
			return failure("agent-watch: " + err.Error())
		}
		return split(args, envColour)
	}
	d, err := newDashboard(a, envColour)
	if err != nil {
		return failure("agent-watch: " + err.Error())
	}
	if !a.once {
		return d.watch()
	}
	discover(d.agents, d.dirs, d.opts.hours)
	d.read()
	w, _ := paneSize()
	fmt.Println(strings.Join(d.view().frame(w, 10_000, 0), "\n"))
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		var f failure
		if !errors.As(err, &f) {
			err = fmt.Errorf("agent-watch: %w", err)
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
