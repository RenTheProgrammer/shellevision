package transcript

import (
	"cmp"
	"encoding/json"
	"fmt"
	"strings"
)

// failures notices when an agent gets nowhere. In real transcripts about 3 in 100 agents ever do.
type failures struct {
	calls   map[string]string // tool use id -> what it does
	failed  map[string]int    // the same, and how often it failed without a success since
	inARow  int               // failures of any kind
	success int               // successes in a row
	on      string            // what he is stuck on
}

const (
	sameAgain = 2 // the same thing failed this often
	anyInARow = 3 // or this many different things in a row
	overIt    = 5 // this many successes in a row, and he found another way
)

func (f *failures) called(id, name string, input map[string]any) {
	if id == "" {
		return
	}
	if f.calls == nil {
		f.calls, f.failed = map[string]string{}, map[string]int{}
	}
	text := func(key string) string { s, _ := input[key].(string); return s }
	what := cmp.Or(text("command"), text("file_path"))
	if what == "" {
		all, _ := json.Marshal(input)
		what = string(all)
	}
	f.calls[id] = name + " " + strings.Join(strings.Fields(what), " ")
}

// answered takes in a result: 1 when he is stuck now, -1 when he no longer is, 0 when nothing changed.
func (f *failures) answered(b block) int {
	what, known := f.calls[b.ToolUseID]
	if !known {
		return 0
	}
	delete(f.calls, b.ToolUseID)
	if b.IsError {
		said := fmt.Sprint(b.Content)
		if strings.Contains(said, "The user doesn't want to") || strings.Contains(said, "Cancelled: parallel tool call") { // not his doing
			return 0
		}
		f.failed[what]++
		f.inARow++
		f.success = 0
		if f.failed[what] >= sameAgain || f.inARow >= anyInARow {
			f.on = what
			return 1
		}
		return 0
	}
	delete(f.failed, what)
	f.inARow = 0
	f.success++
	if f.on != "" && (f.on == what || f.success >= overIt) {
		f.on = ""
		return -1
	}
	return 0
}
