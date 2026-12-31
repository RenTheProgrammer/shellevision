package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const waitingForYou, waitingForAgents = "waiting for you", "waiting for agents"

// now is the time in seconds; tests replace it.
var now = func() float64 { return float64(time.Now().UnixMicro()) / 1e6 }

type todo struct{ status, content, activeForm string }

type toolUse struct {
	name  string
	input map[string]any
}

func (t toolUse) str(key string) string { s, _ := t.input[key].(string); return s }

type verdict struct {
	at     float64 // when the test run ended
	passed bool
}

// Agent is a subagent, or the main session, as its transcript tells.
type Agent struct {
	path, id                string
	kindName, titleName     string
	model                   string
	offset                  int64
	brief                   string // the task; of the main session, the user's last prompt
	briefed                 bool
	todos                   []todo
	lastTool                *toolUse
	tools                   int
	started, lastTS, ticked float64 // 0: not yet. ticked: when he last completed a to-do
	done, endedTurn         bool
	cwd                     string
	tests                   string // the latest summary
	verdict                 *verdict

	// the main session only
	main    bool
	named   bool   // the user chose its title
	state   string // "busy", "idle" or "waiting", from Claude Code's session file; "": only the transcript tells
	helpers bool   // whether subagents of his are running
}

func newAgent(path string) *Agent {
	return &Agent{path: path, id: strings.TrimSuffix(strings.TrimPrefix(filepath.Base(path), "agent-"), ".jsonl")}
}

func newSession(path string) *Agent {
	return &Agent{path: path, id: strings.TrimSuffix(filepath.Base(path), ".jsonl"), main: true, kindName: "main session"}
}

func (a *Agent) loadMeta() {
	data, err := os.ReadFile(strings.TrimSuffix(a.path, ".jsonl") + ".meta.json")
	if err != nil {
		return
	}
	var meta struct{ AgentType, Description, Model string }
	if err := json.Unmarshal(data, &meta); err == nil || isTypeError(err) {
		a.kindName, a.titleName, a.model = meta.AgentType, meta.Description, meta.Model
	}
}

func isTypeError(err error) bool {
	var wrong *json.UnmarshalTypeError
	return errors.As(err, &wrong)
}

// update reads what was added to the transcript since the last time.
func (a *Agent) update() {
	info, err := os.Stat(a.path)
	if err != nil {
		return
	}
	if info.Size() < a.offset { // it was rewritten
		fresh := newAgent(a.path)
		if a.main {
			fresh = newSession(a.path)
			fresh.state, fresh.helpers = a.state, a.helpers
		}
		*a = *fresh
	}
	if info.Size() == a.offset {
		return
	}
	if !a.main && a.kindName == "" && a.titleName == "" {
		a.loadMeta()
	}
	f, err := os.Open(a.path)
	if err != nil {
		return
	}
	defer f.Close()
	if _, err := f.Seek(a.offset, io.SeekStart); err != nil {
		return
	}
	lines := bufio.NewReaderSize(f, 1<<16)
	for {
		line, err := lines.ReadBytes('\n')
		if err != nil { // the end, or a line that is still being written
			return
		}
		a.offset += int64(len(line))
		a.read(line)
	}
}

// record is one line of a transcript, as far as it matters here.
type record struct {
	Type, Subtype, Cwd, Timestamp         string
	IsSidechain, IsMeta, IsCompactSummary bool
	CustomTitle, AiTitle                  string
	Origin                                *struct{ Kind string }
	Message                               struct {
		Content    any
		StopReason string `json:"stop_reason"`
		Model      string
	}
}

type block struct {
	Type, Text, Name string
	Input            map[string]any
	Content          any
}

func (a *Agent) read(line []byte) {
	if len(bytes.TrimSpace(line)) == 0 {
		return
	}
	var r record
	if err := json.Unmarshal(line, &r); err != nil && !isTypeError(err) {
		return
	}
	a.consume(&r)
}

// contents are the text or the blocks of a message.
func contents(content any) (text string, blocks []block, isText bool) {
	if text, isText = content.(string); isText {
		return text, nil, true
	}
	list, _ := content.([]any)
	for _, item := range list {
		if fields, ok := item.(map[string]any); ok {
			b := block{Content: fields["content"]}
			b.Type, _ = fields["type"].(string)
			b.Text, _ = fields["text"].(string)
			b.Name, _ = fields["name"].(string)
			b.Input, _ = fields["input"].(map[string]any)
			blocks = append(blocks, b)
		}
	}
	return "", blocks, false
}

func texts(blocks []block, all bool) string {
	var out []string
	for _, b := range blocks {
		if all || b.Type == "text" {
			out = append(out, b.Text)
		}
	}
	return strings.Join(out, " ")
}

func (a *Agent) consume(r *record) {
	if !a.main {
		a.consumeLine(r)
		return
	}
	if r.IsSidechain { // older versions kept the subagents in here too
		return
	}
	if r.Type == "ai-title" || r.Type == "custom-title" {
		if r.CustomTitle != "" {
			a.titleName, a.named = r.CustomTitle, true
		} else if r.AiTitle != "" && !a.named {
			a.titleName = r.AiTitle
		}
	}
	if prompt := asked(r); prompt != "" { // a new turn
		a.brief, a.briefed, a.started, a.tools, a.lastTool, a.endedTurn = prompt, true, parseTime(r.Timestamp), 0, nil, false
		a.tests, a.verdict = "", nil
	} else if r.Type == "user" && !a.briefed {
		return
	}
	a.consumeLine(r)
	if r.Type == "user" {
		text, blocks, _ := contents(r.Message.Content)
		if strings.HasPrefix(text+texts(blocks, false), "[Request interrupted") {
			a.endedTurn = true
		}
	}
	if m := r.Message.Model; r.Type == "assistant" && m != "" && !strings.HasPrefix(m, "<") {
		a.model = m
	}
}

func (a *Agent) consumeLine(r *record) {
	if r.Cwd != "" {
		a.cwd = r.Cwd
	}
	text, blocks, isText := contents(r.Message.Content)
	if r.Type == "user" && !a.briefed {
		if !isText {
			text = texts(blocks, false)
		}
		if strings.TrimSpace(text) != "" {
			a.brief, a.briefed = text, true
		}
	}
	if t := parseTime(r.Timestamp); t != 0 && a.briefed { // attachments before the brief carry older, session-level timestamps
		if a.started == 0 {
			a.started = t
		}
		a.lastTS = t
	}
	if r.Type == "user" {
		for _, b := range blocks {
			if b.Type == "tool_result" {
				a.readResult(b)
			}
		}
	}
	if r.Type != "assistant" {
		return
	}
	a.endedTurn = r.Message.StopReason == "end_turn"
	for _, b := range blocks {
		if b.Type != "tool_use" {
			continue
		}
		a.tools++
		a.endedTurn = false
		a.lastTool = &toolUse{b.Name, b.Input}
		if list, ok := b.Input["todos"].([]any); ok && b.Name == "TodoWrite" {
			before, had := a.completed(), len(a.todos) > 0
			a.todos = nil
			for _, item := range list {
				t := toolUse{input: nil}
				t.input, _ = item.(map[string]any)
				a.todos = append(a.todos, todo{t.str("status"), t.str("content"), t.str("activeForm")})
			}
			if had && a.completed() > before {
				a.ticked = a.lastTS
			}
		}
		if b.Name == "SubagentHandback" {
			a.done = true
		}
	}
}

func (a *Agent) completed() int {
	n := 0
	for _, t := range a.todos {
		n += b2i(t.status == "completed")
	}
	return n
}

// readResult looks for the outcome of a test run in a tool's output.
func (a *Agent) readResult(b block) {
	text, blocks, isText := contents(b.Content)
	if !isText {
		text = texts(blocks, true)
	}
	text = colourCodes.ReplaceAllString(text, "")
	failed, passed := 0, 0
	found := func(r result, line string) {
		a.tests = line
		failed += r.failed
		passed += r.passed
	}
	for _, s := range summaries {
		if strings.Contains(text, s.needs) {
			if r, ok := s.read(text); ok {
				found(r, fmt.Sprintf("%s  ✗%d ✓%d ⊘%d", s.name, r.failed, r.passed, r.skipped))
			}
		}
	}
	if m := dotnetLine.FindStringSubmatch(text); m != nil {
		found(result{atoi(m[1]), atoi(m[2]), 0}, fmt.Sprintf("dotnet  ✗%s ✓%s ⊘%s", m[1], m[2], m[3]))
	}
	if m := vitestLine.FindStringSubmatch(text); m != nil {
		found(result{atoi(m[1]), atoi(m[2]), 0}, fmt.Sprintf("vitest  ✗%s ✓%s", or(m[1], "0"), m[2]))
	}
	if failed > 0 || passed > 0 {
		a.verdict = &verdict{a.lastTS, failed == 0}
	}
}

func or(options ...string) string {
	for _, s := range options {
		if s != "" {
			return s
		}
	}
	return ""
}

// ---------- derived ----------

func (a *Agent) kind() string { return or(a.kindName, "agent") }

func (a *Agent) title() string {
	if a.main && a.titleName == "" && a.cwd != "" {
		return filepath.Base(a.cwd)
	}
	return or(a.titleName, head(a.id, 8))
}

var goalLine, marks = regexp.MustCompile(`##\s*Goal\s*\n+(.+)`), strings.NewReplacer("`", "", "*", "", "_", "")

func (a *Agent) goal() string {
	line := ""
	if m := goalLine.FindStringSubmatch(a.brief); m != nil {
		line = m[1]
	} else {
		for l := range strings.Lines(a.brief) {
			if strings.TrimSpace(l) != "" {
				line = l
				break
			}
		}
	}
	return marks.Replace(strings.TrimSpace(line))
}

func (a *Agent) current() string {
	for _, t := range a.todos {
		if t.status == "in_progress" {
			return or(t.activeForm, t.content)
		}
	}
	return ""
}

func (a *Agent) action() string {
	if a.lastTool == nil {
		return "Starting"
	}
	t := *a.lastTool
	switch t.name {
	case "Bash":
		return or(t.str("description"), trunc(t.str("command"), 80))
	case "Read", "Edit", "Write", "MultiEdit":
		verb := map[string]string{"Read": "Reading", "Write": "Writing"}[t.name]
		return or(verb, "Editing") + " " + shortPath(t.str("file_path"))
	case "Grep":
		return "Searching for “" + t.str("pattern") + "”"
	case "Glob":
		return "Listing " + t.str("pattern")
	case "TodoWrite":
		return "Updating its plan"
	case "Skill":
		return "Using skill " + or(t.str("skill"), t.str("name"))
	case "SubagentHandback":
		return "Handed back its report"
	}
	return t.name
}

var testFile = regexp.MustCompile(`(Tests?/|\.test\.|Tests\.cs)`)

// phase is what he is doing, as the text style shows it.
func (a *Agent) phase(extraTests []string) string {
	if a.main {
		if a.status(now()) == "waiting" {
			return waitingForYou
		}
		if a.helpers && (a.endedTurn || a.state == "idle") {
			return waitingForAgents
		}
	}
	if a.lastTool == nil {
		return "starting"
	}
	switch t := *a.lastTool; t.name {
	case "Bash":
		return commandPhase(t.str("command"), t.str("description"), extraTests)
	case "Edit", "Write", "MultiEdit":
		if testFile.MatchString(t.str("file_path")) {
			return "writing tests"
		}
		return "writing code"
	case "Read", "Grep", "Glob":
		return "reading"
	}
	return "working"
}

// scene is the phase, told apart further: what the pixel style shows.
func (a *Agent) scene(extraTests []string) string {
	phase := a.phase(extraTests)
	if phase == waitingForYou || phase == waitingForAgents || a.lastTool == nil {
		return phase
	}
	if a.lastTool.name == "Bash" && (phase == "working" || phase == "checking") {
		return commandActivity(a.lastTool.str("command"), phase)
	}
	return or(activityTools[a.lastTool.name], phase)
}

// status is running, idle or done; or for the main session, running or waiting.
func (a *Agent) status(now float64) string {
	quiet := 0.0
	if a.lastTS != 0 {
		quiet = now - a.lastTS
	}
	if a.main {
		rests := a.state == "idle" || a.state == "waiting" || a.state != "busy" && (a.endedTurn && quiet > 5 || quiet > 600)
		if rests && !(a.helpers && a.state != "waiting") { // a question of his own can't be answered by the subagents
			return "waiting"
		}
		return "running"
	}
	switch {
	case a.done || a.endedTurn && quiet > 5:
		return "done"
	case quiet > 600:
		return "idle"
	}
	return "running"
}

var skillName, skillArgs = regexp.MustCompile(`(?s)<command-name>(.*?)</command-name>`), regexp.MustCompile(`(?s)<command-args>(.*?)</command-args>`)

// asked is the text of a line if it is a prompt that the user typed, or "".
func asked(r *record) string {
	if r.Type != "user" || r.IsMeta || r.IsCompactSummary || r.Origin != nil && r.Origin.Kind != "" && r.Origin.Kind != "human" {
		return ""
	}
	text, blocks, isText := contents(r.Message.Content)
	if !isText {
		for _, b := range blocks {
			if b.Type == "tool_result" {
				return ""
			}
		}
		text = texts(blocks, false)
	}
	text = strings.TrimSpace(text)
	if strings.HasPrefix(text, "<command-message>") { // a skill, such as /ship
		var parts []string
		for _, re := range []*regexp.Regexp{skillName, skillArgs} {
			if m := re.FindStringSubmatch(text); m != nil {
				parts = append(parts, strings.TrimSpace(m[1]))
			}
		}
		return strings.TrimSpace(strings.Join(parts, " "))
	}
	for _, not := range []string{"[Request interrupted", "<command-", "<local-command", "<bash-", "<task-notification", "<system-reminder"} {
		if strings.HasPrefix(text, not) {
			return ""
		}
	}
	return text
}

func parseTime(s string) float64 {
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05.999999999"} {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return float64(t.UnixMicro()) / 1e6
		}
	}
	return 0
}

var worktree = regexp.MustCompile(`/\.claude/worktrees/[^/]+/(.+)$`)

func shortPath(p string) string {
	p = strings.ReplaceAll(p, home, "~")
	if m := worktree.FindStringSubmatch(p); m != nil {
		p = m[1]
	}
	if parts := strings.Split(p, "/"); len(parts) > 3 {
		return strings.Join(parts[len(parts)-3:], "/")
	}
	return p
}
