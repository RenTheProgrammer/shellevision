// Package demo plays a made-up session, for a look at the dashboard without any agents. It writes no files: it feeds
// lines like those of Claude Code to the same code that reads real transcripts.
package demo

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/RenTheProgrammer/shellevision/internal/transcript"
)

type fields = map[string]any

// step is one thing that happens, so many seconds after the start.
type step struct {
	at     float64
	who    string
	tool   string
	input  fields
	result string // of the tool
	failed bool
	ends   bool   // his turn, or for a subagent his work
	state  string // of the main session, from here on
}

const (
	lead     = "" // the main session
	explorer = "explorer"
	planner  = "planner"
	designer = "designer"
	writer   = "writer"
	reviewer = "reviewer"
	coder    = "coder"
)

var cast = map[string]struct{ kind, title, brief, model string }{
	explorer: {"Explore", "Find hard-coded colours", "List every colour that isn't a design token.", "claude-haiku-5-5"},
	planner:  {"Plan", "Plan the theme switch", "Decide where the choice of theme is kept.", "claude-opus-5-6"},
	designer: {"ui-designer", "Design the dark theme", "Pick dark colours with enough contrast.", "claude-sonnet-5-6"},
	coder:    {"frontend-developer", "Build the theme switch", "Add a light, dark and system switch to the settings page.", "claude-sonnet-5-6"},
	writer:   {"docs-writer", "Document the themes", "Explain the theme setting in the user guide.", "claude-haiku-5-5"},
	reviewer: {"code-reviewer", "Review the change", "Look for bugs and missing tests.", "claude-opus-5-6"},
}

const (
	prompt  = "Add dark mode to the settings page, with tests and docs"
	starts  = 12.0 // what comes before was already going on
	length  = 172.0
	restful = 48.0 // a moment with a lot to see, for a single picture
)

func bash(command string) fields { return fields{"command": command} }
func file(path string) fields    { return fields{"file_path": path} }

func todos(done int, texts ...string) fields {
	var list []any
	for n, t := range texts {
		status := "pending"
		if n < done {
			status = "completed"
		} else if n == done {
			status = "in_progress"
		}
		list = append(list, fields{"content": t, "status": status, "activeForm": t})
	}
	return fields{"todos": list}
}

func work(done int) fields { return todos(done, "Add the switch", "Remember the choice", "Test it") }

const testCommand = "npm test -- ThemeSwitch"

var script = []step{
	{at: 0, tool: "WebSearch", input: fields{"query": "prefers-color-scheme"}, state: "busy"},
	{at: 6, tool: "Agent", input: fields{"description": "Find hard-coded colours"}},
	{at: 7, who: explorer, tool: "Grep", input: fields{"pattern": "#[0-9a-f]{6}"}},
	{at: 13, tool: "Agent", input: fields{"description": "Plan the theme switch"}},
	{at: 14, who: planner, tool: "Read", input: file("src/settings/Settings.tsx")},
	{at: 17, who: explorer, tool: "Read", input: file("src/styles/card.css")},
	{at: 27, who: planner, tool: "Bash", input: bash("rg localStorage src")},
	{at: 28, who: explorer, ends: true},
	{at: 33, tool: "Agent", input: fields{"description": "Design the dark theme"}},
	{at: 34, who: designer, tool: "Edit", input: file("src/styles/dark.css")},
	{at: 36, who: planner, ends: true},
	{at: 41, tool: "Agent", input: fields{"description": "Build the theme switch"}},
	{at: 42, who: coder, tool: "TodoWrite", input: work(0)},
	{at: 42.5, who: coder, tool: "Write", input: file("src/settings/ThemeSwitch.tsx")},
	{at: 53, who: designer, tool: "mcp__figma__get_screenshot", input: fields{}},
	{at: 54, who: coder, tool: "TodoWrite", input: work(1)},
	{at: 54.5, who: coder, tool: "Edit", input: file("src/settings/theme.ts")},
	{at: 60, tool: "Agent", input: fields{"description": "Document the themes"}},
	{at: 61, who: writer, tool: "Write", input: file("docs/themes.md")},
	{at: 63, who: designer, ends: true},
	{at: 65, who: coder, tool: "TodoWrite", input: work(2)},
	{at: 65.5, who: coder, tool: "Write", input: file("src/settings/ThemeSwitch.test.tsx")},
	{at: 72, who: coder, tool: "Bash", input: bash(testCommand), result: "Tests  1 failed | 11 passed (12)", failed: true},
	{at: 80, who: writer, ends: true},
	{at: 82, who: coder, tool: "Bash", input: bash(testCommand), result: "exit code 1", failed: true},
	{at: 92, who: coder, tool: "Edit", input: file("src/settings/theme.ts")},
	{at: 97, who: coder, tool: "Bash", input: bash(testCommand), result: "Tests  12 passed (12)"},
	{at: 108, who: coder, tool: "TodoWrite", input: work(3)},
	{at: 109, tool: "Agent", input: fields{"description": "Review the change"}},
	{at: 110, who: reviewer, tool: "Bash", input: bash("git diff main")},
	{at: 112, who: coder, ends: true},
	{at: 124, who: reviewer, ends: true},
	{at: 129, tool: "Bash", input: bash("git commit -m 'Add dark mode'")},
	{at: 135, tool: "Bash", input: bash("git push -u origin dark-mode")},
	{at: 141, tool: "Bash", input: bash("gh pr checks --watch")},
	{at: 149, tool: "mcp__chat__post_message", input: fields{"text": "Dark mode is ready"}},
	{at: 154, tool: "Bash", input: bash("npm run deploy"), state: "waiting"}, // may I?
	{at: 160, tool: "Bash", input: bash("npm run deploy"), state: "busy"},
	{at: 166, ends: true, state: "idle"},
}

// Show is a running demo.
type Show struct {
	start    float64
	round    int // it starts again after the end
	fed      int
	sessions map[string]*transcript.Agent
	agents   map[string]*transcript.Agent
	context  map[string]int
}

// New is a demo in which something is going on already. still: for a single picture.
func New(now float64, still bool) *Show {
	s := &Show{start: now - starts}
	if still {
		s.start = now - restful
	}
	s.reset()
	return s
}

func (s *Show) reset() {
	s.fed, s.context = 0, map[string]int{}
	s.sessions, s.agents = map[string]*transcript.Agent{}, map[string]*transcript.Agent{}
}

func (s *Show) session() string { return fmt.Sprintf("demo%d", s.round) }

// who is the one with this role, who appears when he is first needed.
func (s *Show) who(role string, at float64) *transcript.Agent {
	path, all := "/demo/"+s.session()+".jsonl", s.sessions
	if role != lead {
		path, all = "/demo/"+s.session()+"/subagents/agent-"+role+s.session()+".jsonl", s.agents
	}
	if a := all[path]; a != nil {
		return a
	}
	a, brief := transcript.NewSession(path), prompt
	if role != lead {
		a = transcript.New(path)
		a.KindName, a.TitleName, a.Model, brief = cast[role].kind, cast[role].title, cast[role].model, cast[role].brief
	} else {
		a.TitleName = "Dark mode"
	}
	all[path] = a
	feed(a, "user", at, fields{"content": brief}, fields{"origin": fields{"kind": "human"}})
	return a
}

func feed(a *transcript.Agent, kind string, at float64, message, more fields) {
	line := fields{"type": kind, "timestamp": time.UnixMicro(int64(at * 1e6)).UTC().Format(time.RFC3339Nano), "message": message}
	maps.Copy(line, more)
	data, _ := json.Marshal(line)
	a.Read(data)
}

// play does one step.
func (s *Show) play(n int, st step) {
	at := s.start + st.at
	a := s.who(st.who, at)
	if st.state != "" {
		a.State = st.state
	}
	if s.context[st.who] == 0 {
		s.context[st.who] = 18_000
	}
	s.context[st.who] += 9_000 + n*5_323%31_000
	model := cast[st.who].model
	if st.who == lead {
		model = "claude-opus-5-6"
	}
	message := fields{"id": fmt.Sprint("reply", n), "model": model, "stop_reason": "tool_use",
		"usage": fields{"input_tokens": 3, "cache_read_input_tokens": s.context[st.who], "output_tokens": 400 + n*977%2_600}}
	if st.ends {
		message["stop_reason"], message["content"] = "end_turn", []any{fields{"type": "text", "text": "Done."}}
		if st.who != lead {
			message["content"] = []any{fields{"type": "tool_use", "id": fmt.Sprint("tool", n), "name": "SubagentHandback", "input": fields{}}}
		}
	} else {
		message["content"] = []any{fields{"type": "tool_use", "id": fmt.Sprint("tool", n), "name": st.tool, "input": st.input}}
	}
	feed(a, "assistant", at, message, nil)
}

// answer gives him the result of the tool of step n.
func (s *Show) answer(n int, st step, at float64) {
	feed(s.who(st.who, at), "user", at, fields{"content": []any{fields{"type": "tool_result", "tool_use_id": fmt.Sprint("tool", n), "is_error": st.failed, "content": st.result}}}, nil)
}

type event struct {
	at float64
	do func(*Show)
}

// events are the steps and the results of the tools, in order.
var events = func() (all []event) {
	for n, st := range script {
		all = append(all, event{st.at, func(s *Show) { s.play(n, st) }})
		if st.ends {
			continue
		}
		until := 0.0
		for _, next := range script[n+1:] {
			if next.who == st.who {
				until = next.at
				break
			}
		}
		if st.result != "" {
			until = min(until, st.at+5.5) // so that there is time to react to it
		}
		at := max(st.at, until-0.1)
		all = append(all, event{at, func(s *Show) { s.answer(n, st, s.start+at) }})
	}
	slices.SortStableFunc(all, func(a, b event) int { return cmp.Compare(a.at, b.at) })
	return all
}()

// Update plays what should have happened by now, and gives everyone who is there.
func (s *Show) Update(now float64) (agents, sessions map[string]*transcript.Agent) {
	if now-s.start >= length {
		s.round++
		s.start = now
		s.reset()
	}
	for s.fed < len(events) && events[s.fed].at <= now-s.start {
		events[s.fed].do(s)
		s.fed++
	}
	return s.agents, s.sessions
}
