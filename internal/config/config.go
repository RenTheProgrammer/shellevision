// Package config reads the settings from the config files.
package config

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"unicode"

	"github.com/BurntSushi/toml"
	"github.com/RenTheProgrammer/shellevision/internal/ansi"
	"github.com/RenTheProgrammer/shellevision/internal/clawd"
)

// Gradient goes from one colour to another.
type Gradient [2]ansi.RGB

// TypeConf is how an agent type is shown.
type TypeConf struct {
	Colors *Gradient
	Label  string
}

// Options are the settings of one run.
type Options struct {
	ShowAll     bool // idle and done agents too
	Hours       float64
	Once        bool
	Main        bool // a card for the main session
	Clawd       bool
	ClawdSize   string
	ClawdStyle  string
	ClawdColor  *ansi.RGB // nil: each card's accent colour
	Accessories bool      // hats and glasses
	RareRate    float64
	Notify      []string // what to send notifications about, of NotifyKinds
	UpdateCheck bool     // look for a newer release once a day
	ForceRare   string   // a tier, for previews
	Types       map[string]TypeConf
	ExtraTests  []string // more commands that run tests
}

// NotifyKinds are what there can be notifications about.
var NotifyKinds = []string{"waiting", "stuck", "done"}

// Defaults are the options without any config file or flag.
func Defaults() Options {
	c := ansi.Orange
	return Options{Hours: 3, Main: true, Clawd: true, ClawdSize: "small", ClawdStyle: "text", ClawdColor: &c, Accessories: true, RareRate: 0.04, UpdateCheck: true, Notify: NotifyKinds}
}

var hexColour = regexp.MustCompile(`\A#?([0-9a-f]{6})\z`)

// ReadColour gives nil for "accent".
func ReadColour(value string) (*ansi.RGB, error) {
	name := strings.ToLower(value)
	if name == "accent" {
		return nil, nil
	}
	var names []string
	for _, c := range clawd.Colours {
		if c.Name == name {
			return &ansi.RGB{c.RGB[0], c.RGB[1], c.RGB[2]}, nil
		}
		names = append(names, c.Name)
	}
	if m := hexColour.FindStringSubmatch(name); m != nil {
		n, _ := strconv.ParseUint(m[1], 16, 32)
		return &ansi.RGB{int(n >> 16), int(n >> 8 & 255), int(n & 255)}, nil
	}
	return nil, fmt.Errorf("invalid Clawd colour %q: use RRGGBB, #RRGGBB, accent or one of %s", value, strings.Join(names, ", "))
}

// setting changes the options, or says that the value is wrong.
type setting struct {
	Name string
	read func(v any) (func(*Options), bool)
}

func number(low, high float64, set func(*Options, float64)) func(any) (func(*Options), bool) {
	return func(v any) (func(*Options), bool) {
		n, ok := v.(float64)
		if i, whole := v.(int64); whole {
			n, ok = float64(i), true
		}
		return func(o *Options) { set(o, n) }, ok && low <= n && n <= high
	}
}

func yesNo(set func(*Options, bool)) func(any) (func(*Options), bool) {
	return func(v any) (func(*Options), bool) {
		b, ok := v.(bool)
		return func(o *Options) { set(o, b) }, ok
	}
}

func oneOf(allowed []string, set func(*Options, string)) func(any) (func(*Options), bool) {
	return func(v any) (func(*Options), bool) {
		s, ok := v.(string)
		return func(o *Options) { set(o, s) }, ok && slices.Contains(allowed, s)
	}
}

// ClawdSizes and ClawdStyles are what those two settings can be.
var ClawdSizes, ClawdStyles = []string{"small", "large"}, []string{"text", "pixel"}

// Settings are all that a config file can hold, besides its tables.
var Settings = []setting{
	{"hours", number(0, 1e6, func(o *Options, n float64) { o.Hours = n })},
	{"main", yesNo(func(o *Options, b bool) { o.Main = b })},
	{"clawd", yesNo(func(o *Options, b bool) { o.Clawd = b })},
	{"clawd_size", oneOf(ClawdSizes, func(o *Options, s string) { o.ClawdSize = s })},
	{"clawd_style", oneOf(ClawdStyles, func(o *Options, s string) { o.ClawdStyle = s })},
	{"clawd_color", func(v any) (func(*Options), bool) {
		s, ok := v.(string)
		c, err := ReadColour(s)
		return func(o *Options) { o.ClawdColor = c }, ok && err == nil
	}},
	{"accessories", yesNo(func(o *Options, b bool) { o.Accessories = b })},
	{"notify", func(v any) (func(*Options), bool) { // true, false, or a list
		var kinds []string
		if all, ok := v.(bool); ok {
			if all {
				kinds = NotifyKinds
			}
			return func(o *Options) { o.Notify = kinds }, true
		}
		list, ok := v.([]any)
		for _, item := range list {
			kind, _ := item.(string)
			ok = ok && slices.Contains(NotifyKinds, kind)
			kinds = append(kinds, kind)
		}
		return func(o *Options) { o.Notify = kinds }, ok
	}},
	{"update_check", yesNo(func(o *Options, b bool) { o.UpdateCheck = b })},
	{"rare_rate", number(0, 1, func(o *Options, n float64) { o.RareRate = n })},
}

func plain(v any) (string, bool) {
	s, ok := v.(string)
	if !ok || strings.TrimSpace(s) == "" {
		return "", false
	}
	return strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) {
			return r
		}
		return -1
	}, s), true
}

func readGradient(v any) (*Gradient, bool) {
	list, ok := v.([]any)
	if !ok {
		list = []any{v}
	}
	var colours []ansi.RGB
	for _, item := range list {
		s, ok := item.(string)
		c, err := ReadColour(s)
		if !ok || err != nil || c == nil {
			return nil, false
		}
		colours = append(colours, *c)
	}
	if len(colours) < 1 || len(colours) > 2 {
		return nil, false
	}
	return &Gradient{colours[0], colours[len(colours)-1]}, true
}

// readFile applies one config file to the options. Anything wrong with it is one line on stderr.
func readFile(path string, o *Options) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
		return
	}
	var data map[string]any
	if err == nil {
		err = toml.Unmarshal(raw, &data)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "shellevision: skipped %s: %s\n", path, strings.Join(strings.Fields(err.Error()), " "))
		return
	}
	var wrong []string
	for _, s := range Settings {
		if v, there := data[s.Name]; there {
			if set, ok := s.read(v); ok {
				set(o)
			} else {
				wrong = append(wrong, s.Name)
			}
		}
	}
	table := func(name string, parent map[string]any, label string) map[string]any {
		v, there := parent[name]
		t, ok := v.(map[string]any)
		if there && !ok {
			wrong = append(wrong, label)
		}
		return t
	}
	types := table("types", data, "types")
	if o.Types == nil {
		o.Types = map[string]TypeConf{}
	}
	for _, kind := range slices.Sorted(maps.Keys(types)) {
		conf, entry := table(kind, types, "types."+kind), o.Types[kind]
		if v, there := conf["colors"]; there {
			if g, ok := readGradient(v); ok {
				entry.Colors = g
			} else {
				wrong = append(wrong, "types."+kind+".colors")
			}
		}
		if v, there := conf["label"]; there {
			if s, ok := plain(v); ok {
				entry.Label = s
			} else {
				wrong = append(wrong, "types."+kind+".label")
			}
		}
		o.Types[kind] = entry
	}
	if v, there := table("tests", data, "tests")["extra_commands"]; there {
		list, ok := v.([]any)
		var commands []string
		for _, item := range list {
			s, fine := plain(item)
			ok = ok && fine
			commands = append(commands, s)
		}
		if ok {
			o.ExtraTests = commands
		} else {
			wrong = append(wrong, "tests.extra_commands")
		}
	}
	if len(wrong) > 0 {
		fmt.Fprintf(os.Stderr, "shellevision: ignored invalid values in %s: %s\n", path, strings.Join(wrong, ", "))
	}
}

// The program was called agent-watch until v0.6.0. Its files still count where there is none with the new name.
const fileName, oldFileName = "shellevision.toml", "agent-watch.toml"

// first is the first of the files that is there, or "".
func first(files ...string) string {
	for _, f := range files {
		if info, err := os.Stat(f); err == nil && !info.IsDir() {
			return f
		}
	}
	return ""
}

// Load gives the defaults with the global config file and then the project's on top.
func Load(path string) Options {
	o := Defaults()
	home, _ := os.UserHomeDir()
	dir := cmp.Or(os.Getenv("XDG_CONFIG_HOME"), filepath.Join(home, ".config"))
	if file := first(filepath.Join(dir, fileName), filepath.Join(dir, oldFileName)); file != "" {
		readFile(file, &o)
	}
	for {
		file := first(filepath.Join(path, "."+fileName), filepath.Join(path, "."+oldFileName))
		if file != "" {
			readFile(file, &o)
			return o
		}
		if path == filepath.Dir(path) {
			return o
		}
		path = filepath.Dir(path)
	}
}
