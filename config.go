package main

import (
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
)

type gradient [2]RGB

type typeConf struct {
	colors *gradient
	label  string
}

// Options are the settings of one run.
type Options struct {
	showAll     bool // idle and done agents too
	hours       float64
	once        bool
	main        bool // a card for the main session
	clawd       bool
	clawdSize   string
	clawdStyle  string
	clawdColor  *RGB // nil: each card's accent colour
	accessories bool // hats and glasses
	rareRate    float64
	updateCheck bool   // look for a newer release once a day
	newer       string // its name, if there is one
	forceRare   string // a tier, for previews
	types       map[string]typeConf
	extraTests  []string // more commands that run tests
	sprites     *Sprites // when the pixel style can be drawn
}

func defaults() Options {
	c := orange
	return Options{hours: 3, main: true, clawd: true, clawdSize: "small", clawdStyle: "text", clawdColor: &c, accessories: true, rareRate: 0.04, updateCheck: true}
}

type namedColour struct {
	name string
	RGB
}

var clawdColours = []namedColour{
	{"orange", orange}, {"coral", RGB{255, 127, 107}}, {"pink", RGB{244, 143, 177}}, {"purple", RGB{183, 148, 246}},
	{"blue", RGB{108, 176, 255}}, {"teal", RGB{79, 209, 197}}, {"green", RGB{125, 216, 125}}, {"yellow", RGB{242, 204, 96}},
	{"white", RGB{240, 238, 230}},
}

var hexColour = regexp.MustCompile(`\A#?([0-9a-f]{6})\z`)

// readColour gives nil for "accent".
func readColour(value string) (*RGB, error) {
	name := strings.ToLower(value)
	if name == "accent" {
		return nil, nil
	}
	var names []string
	for _, c := range clawdColours {
		if c.name == name {
			return &RGB{c.RGB[0], c.RGB[1], c.RGB[2]}, nil
		}
		names = append(names, c.name)
	}
	if m := hexColour.FindStringSubmatch(name); m != nil {
		n, _ := strconv.ParseUint(m[1], 16, 32)
		return &RGB{int(n >> 16), int(n >> 8 & 255), int(n & 255)}, nil
	}
	return nil, fmt.Errorf("invalid Clawd colour %q: use RRGGBB, #RRGGBB, accent or one of %s", value, strings.Join(names, ", "))
}

// setting changes the options, or says that the value is wrong.
type setting struct {
	name string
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

var clawdSizes, clawdStyles = []string{"small", "large"}, []string{"text", "pixel"}

var settings = []setting{
	{"hours", number(0, 1e6, func(o *Options, n float64) { o.hours = n })},
	{"main", yesNo(func(o *Options, b bool) { o.main = b })},
	{"clawd", yesNo(func(o *Options, b bool) { o.clawd = b })},
	{"clawd_size", oneOf(clawdSizes, func(o *Options, s string) { o.clawdSize = s })},
	{"clawd_style", oneOf(clawdStyles, func(o *Options, s string) { o.clawdStyle = s })},
	{"clawd_color", func(v any) (func(*Options), bool) {
		s, ok := v.(string)
		c, err := readColour(s)
		return func(o *Options) { o.clawdColor = c }, ok && err == nil
	}},
	{"accessories", yesNo(func(o *Options, b bool) { o.accessories = b })},
	{"update_check", yesNo(func(o *Options, b bool) { o.updateCheck = b })},
	{"rare_rate", number(0, 1, func(o *Options, n float64) { o.rareRate = n })},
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

func readGradient(v any) (*gradient, bool) {
	list, ok := v.([]any)
	if !ok {
		list = []any{v}
	}
	var colours []RGB
	for _, item := range list {
		s, ok := item.(string)
		c, err := readColour(s)
		if !ok || err != nil || c == nil {
			return nil, false
		}
		colours = append(colours, *c)
	}
	if len(colours) < 1 || len(colours) > 2 {
		return nil, false
	}
	return &gradient{colours[0], colours[len(colours)-1]}, true
}

// loadConfig applies one config file to the options. Anything wrong with it is one line on stderr.
func loadConfig(path string, o *Options) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
		return
	}
	var data map[string]any
	if err == nil {
		err = toml.Unmarshal(raw, &data)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "agent-watch: skipped %s: %s\n", path, strings.Join(strings.Fields(err.Error()), " "))
		return
	}
	var wrong []string
	for _, s := range settings {
		if v, there := data[s.name]; there {
			if set, ok := s.read(v); ok {
				set(o)
			} else {
				wrong = append(wrong, s.name)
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
	if o.types == nil {
		o.types = map[string]typeConf{}
	}
	for _, kind := range slices.Sorted(maps.Keys(types)) {
		conf, entry := table(kind, types, "types."+kind), o.types[kind]
		if v, there := conf["colors"]; there {
			if g, ok := readGradient(v); ok {
				entry.colors = g
			} else {
				wrong = append(wrong, "types."+kind+".colors")
			}
		}
		if v, there := conf["label"]; there {
			if s, ok := plain(v); ok {
				entry.label = s
			} else {
				wrong = append(wrong, "types."+kind+".label")
			}
		}
		o.types[kind] = entry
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
			o.extraTests = commands
		} else {
			wrong = append(wrong, "tests.extra_commands")
		}
	}
	if len(wrong) > 0 {
		fmt.Fprintf(os.Stderr, "agent-watch: ignored invalid values in %s: %s\n", path, strings.Join(wrong, ", "))
	}
}

// config is the defaults with the global config file and then the project's on top.
func config(path string) Options {
	o := defaults()
	dir := or(os.Getenv("XDG_CONFIG_HOME"), filepath.Join(home, ".config"))
	loadConfig(filepath.Join(dir, "agent-watch.toml"), &o)
	for {
		file := filepath.Join(path, ".agent-watch.toml")
		info, err := os.Stat(file)
		if err == nil && info.Mode().IsRegular() || path == filepath.Dir(path) {
			loadConfig(file, &o)
			return o
		}
		path = filepath.Dir(path)
	}
}
