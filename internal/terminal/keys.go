package terminal

import "strings"

// special keys, as terminals send them.
var special = []struct{ sent, name string }{
	{"\x1b[A", "up"}, {"\x1b[B", "down"}, {"\x1b[C", "right"}, {"\x1b[D", "left"},
	{"\x1bOA", "up"}, {"\x1bOB", "down"}, {"\x1bOC", "right"}, {"\x1bOD", "left"},
	{"\r", "enter"}, {"\n", "enter"},
}

// Keys tells which keys were pressed. Sequences for others are left out.
func Keys(typed []byte) (keys []string) {
	rest := string(typed)
next:
	for rest != "" {
		for _, k := range special {
			if after, ok := strings.CutPrefix(rest, k.sent); ok {
				keys, rest = append(keys, k.name), after
				continue next
			}
		}
		if rest[0] != '\x1b' {
			keys, rest = append(keys, rest[:1]), rest[1:]
			continue
		}
		if len(rest) == 1 || rest[1] == '\x1b' {
			keys, rest = append(keys, "esc"), rest[1:]
			continue
		}
		end := strings.IndexFunc(rest[2:], func(r rune) bool { return r >= '@' && r <= '~' }) // of an unknown sequence
		if rest[1] != '[' || end < 0 {
			return keys
		}
		rest = rest[2+end+1:]
	}
	return keys
}
