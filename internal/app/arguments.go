package app

import (
	"cmp"
	_ "embed"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/RenTheProgrammer/shellevision/internal/clawd"
	"github.com/RenTheProgrammer/shellevision/internal/config"
)

//go:embed help.txt
var help string

// arguments are the command line. A nil or empty one was not given.
type arguments struct {
	all, done, once, split, noBig bool
	demo                          bool
	version, checkUpdate          bool
	main, clawd, accessories      *bool
	updateCheck, notify           *bool
	hours                         *float64
	size, style, rare, autoPlace  string
	colour                        *string
	follow                        string
	interval                      float64
	help                          bool
}

func parseArguments(args []string) (arguments, error) {
	a := arguments{interval: 0.12}
	switches := map[string]*bool{"all": &a.all, "done": &a.done, "once": &a.once, "split": &a.split, "demo": &a.demo, "no-big": &a.noBig, "help": &a.help,
		"version": &a.version, "check-update": &a.checkUpdate}
	choices := map[string]**bool{"main": &a.main, "clawd": &a.clawd, "accessories": &a.accessories, "update-check": &a.updateCheck, "notify": &a.notify}
	word := func(to *string, allowed ...string) func(string) bool {
		return func(v string) bool { *to = v; return len(allowed) == 0 || slices.Contains(allowed, v) }
	}
	values := map[string]func(string) bool{
		"clawd-size": word(&a.size, config.ClawdSizes...), "clawd-style": word(&a.style, config.ClawdStyles...), "force-rare": word(&a.rare, clawd.Tiers...),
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
func (a arguments) options(path string, showAll bool, envColour string) (config.Options, error) {
	o := config.Load(path)
	o.ShowAll, o.Once, o.ForceRare = showAll, a.once, a.rare
	for _, set := range []struct {
		to   *bool
		from *bool
	}{{&o.Main, a.main}, {&o.Clawd, a.clawd}, {&o.Accessories, a.accessories}, {&o.UpdateCheck, a.updateCheck}} {
		if set.from != nil {
			*set.to = *set.from
		}
	}
	if a.notify != nil {
		o.Notify = nil
		if *a.notify {
			o.Notify = config.NotifyKinds
		}
	}
	if a.hours != nil {
		o.Hours = *a.hours
	}
	o.ClawdSize, o.ClawdStyle = cmp.Or(a.size, o.ClawdSize), cmp.Or(a.style, o.ClawdStyle)
	if a.colour != nil || envColour != "" {
		value := envColour
		if a.colour != nil {
			value = *a.colour
		}
		c, err := config.ReadColour(value)
		if err != nil {
			return o, err
		}
		o.ClawdColor = c
	}
	return o, nil
}
