// Package transcript finds and reads the transcripts of Claude Code, and tells what each agent is doing.
package transcript

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/RenTheProgrammer/shellevision/internal/ansi"
	"github.com/RenTheProgrammer/shellevision/internal/clock"
	"github.com/RenTheProgrammer/shellevision/internal/kit"
	names "github.com/RenTheProgrammer/shellevision/internal/phase"
)

type todo struct{ Status, Content, activeForm string }

// Did is something an agent did.
type Did struct {
	At     float64
	What   string
	Failed bool
	id     string
}

const recent = 100 // actions that are kept

type toolUse struct {
	name  string
	input map[string]any
}

func (t toolUse) str(key string) string { s, _ := t.input[key].(string); return s }

type verdict struct {
	At     float64 // when the test run ended
	Passed bool
}

// Agent is a subagent, or the main session, as its transcript tells.
type Agent struct {
	Path, ID                  string
	KindName, TitleName       string
	Model                     string
	offset                    int64
	brief                     string // the task; of the main session, the user's last prompt
	briefed                   bool
	Todos                     []todo
	lastTool                  *toolUse
	Tools                     int
	Recent                    []Did   // the last ones, the newest at the end
	Started, LastSeen, Ticked float64 // 0: not yet. ticked: when he last completed a to-do
	done, endedTurn           bool
	cwd                       string
	Tests                     string  // the latest summary
	Stuck                     float64 // since when he keeps failing; 0: he doesn't
	failures                  failures
	Verdict                   *verdict
	Context, Window           int    // the tokens in his context, and how many fit; 0: not known
	Written                   int    // tokens, by a main session in this turn
	counted                   string // the last reply whose usage is in there

	// the main session only
	Main    bool
	named   bool   // the user chose its title
	State   string // "busy", "idle" or "waiting", from Claude Code's session file; "": only the transcript tells
	Helpers bool   // whether subagents of his are running
}

// New is a subagent, by its transcript.
func New(path string) *Agent {
	return &Agent{Path: path, ID: strings.TrimSuffix(strings.TrimPrefix(filepath.Base(path), "agent-"), ".jsonl")}
}

// NewSession is a main session, by its transcript.
func NewSession(path string) *Agent {
	return &Agent{Path: path, ID: strings.TrimSuffix(filepath.Base(path), ".jsonl"), Main: true, KindName: "main session"}
}

func (a *Agent) loadMeta() {
	data, err := os.ReadFile(strings.TrimSuffix(a.Path, ".jsonl") + ".meta.json")
	if err != nil {
		return
	}
	var meta struct{ AgentType, Description, Model string }
	if err := json.Unmarshal(data, &meta); err == nil || isTypeError(err) {
		a.KindName, a.TitleName, a.Model = meta.AgentType, meta.Description, meta.Model
	}
}

func isTypeError(err error) bool {
	var wrong *json.UnmarshalTypeError
	return errors.As(err, &wrong)
}

// update reads what was added to the transcript since the last time.
func (a *Agent) update() {
	info, err := os.Stat(a.Path)
	if err != nil {
		return
	}
	if info.Size() < a.offset { // it was rewritten
		fresh := New(a.Path)
		if a.Main {
			fresh = NewSession(a.Path)
			fresh.State, fresh.Helpers = a.State, a.Helpers
		}
		*a = *fresh
	}
	if info.Size() == a.offset {
		return
	}
	if !a.Main && a.KindName == "" && a.TitleName == "" {
		a.loadMeta()
	}
	f, err := os.Open(a.Path)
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
		a.Read(line)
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
		ID, Model  string
		Usage      usage
	}
}

type block struct {
	Type, Text, Name string
	ID, ToolUseID    string
	IsError          bool
	Input            map[string]any
	Content          any
}

// Read takes in one line of the transcript.
func (a *Agent) Read(line []byte) {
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
			b.ID, _ = fields["id"].(string)
			b.ToolUseID, _ = fields["tool_use_id"].(string)
			b.IsError, _ = fields["is_error"].(bool)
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
	if !a.Main {
		a.consumeLine(r)
		return
	}
	if r.IsSidechain { // older versions kept the subagents in here too
		return
	}
	if r.Type == "ai-title" || r.Type == "custom-title" {
		if r.CustomTitle != "" {
			a.TitleName, a.named = r.CustomTitle, true
		} else if r.AiTitle != "" && !a.named {
			a.TitleName = r.AiTitle
		}
	}
	if prompt := asked(r); prompt != "" { // a new turn
		a.brief, a.briefed, a.Started, a.Tools, a.lastTool, a.endedTurn = prompt, true, parseTime(r.Timestamp), 0, nil, false
		a.Tests, a.Verdict, a.Written = "", nil, 0
		a.Stuck, a.failures = 0, failures{}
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
		a.Model = m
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
		if a.Started == 0 {
			a.Started = t
		}
		a.LastSeen = t
	}
	if r.Type == "user" {
		for _, b := range blocks {
			if b.Type == "tool_result" {
				a.readResult(b)
				for i := range a.Recent {
					if b.IsError && b.ToolUseID != "" && a.Recent[i].id == b.ToolUseID {
						a.Recent[i].Failed = true
					}
				}
				switch a.failures.answered(b) {
				case 1:
					a.Stuck = a.LastSeen
				case -1:
					a.Stuck = 0
				}
			}
		}
	}
	if r.Type != "assistant" {
		return
	}
	a.count(r.Message.ID, r.Message.Model, r.Message.Usage)
	a.endedTurn = r.Message.StopReason == "end_turn"
	for _, b := range blocks {
		if b.Type != "tool_use" {
			continue
		}
		a.Tools++
		a.endedTurn = false
		a.lastTool = &toolUse{b.Name, b.Input}
		if len(a.Recent) >= recent {
			a.Recent = slices.Delete(a.Recent, 0, len(a.Recent)-recent+1)
		}
		a.Recent = append(a.Recent, Did{At: a.LastSeen, What: a.lastTool.action(), id: b.ID})
		a.failures.called(b.ID, b.Name, b.Input)
		if list, ok := b.Input["todos"].([]any); ok && b.Name == "TodoWrite" {
			before, had := a.Completed(), len(a.Todos) > 0
			a.Todos = nil
			for _, item := range list {
				t := toolUse{input: nil}
				t.input, _ = item.(map[string]any)
				a.Todos = append(a.Todos, todo{t.str("status"), t.str("content"), t.str("activeForm")})
			}
			if had && a.Completed() > before {
				a.Ticked = a.LastSeen
			}
		}
		if b.Name == "SubagentHandback" {
			a.done = true
		}
	}
}

// Completed is the number of to-dos that are done.
func (a *Agent) Completed() int {
	n := 0
	for _, t := range a.Todos {
		n += kit.Btoi(t.Status == "completed")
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
		a.Tests = line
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
		found(result{kit.Atoi(m[1]), kit.Atoi(m[2]), 0}, fmt.Sprintf("dotnet  ✗%s ✓%s ⊘%s", m[1], m[2], m[3]))
	}
	if m := vitestLine.FindStringSubmatch(text); m != nil {
		found(result{kit.Atoi(m[1]), kit.Atoi(m[2]), 0}, fmt.Sprintf("vitest  ✗%s ✓%s", cmp.Or(m[1], "0"), m[2]))
	}
	if failed > 0 || passed > 0 {
		a.Verdict = &verdict{a.LastSeen, failed == 0}
	}
}

// ---------- derived ----------

// Kind is the agent's type.
func (a *Agent) Kind() string { return cmp.Or(a.KindName, "agent") }

// Title is what the agent is called.
func (a *Agent) Title() string {
	if a.Main && a.TitleName == "" && a.cwd != "" {
		return filepath.Base(a.cwd)
	}
	return cmp.Or(a.TitleName, ansi.Head(a.ID, 8))
}

var goalLine, marks = regexp.MustCompile(`##\s*Goal\s*\n+(.+)`), strings.NewReplacer("`", "", "*", "", "_", "")

// Goal is its task, in one line.
func (a *Agent) Goal() string {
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

// Current is the to-do it is working on, or "".
func (a *Agent) Current() string {
	for _, t := range a.Todos {
		if t.Status == "in_progress" {
			return cmp.Or(t.activeForm, t.Content)
		}
	}
	return ""
}

// Task is all that he was asked.
func (a *Agent) Task() string { return a.brief }

// Action is its latest action, in words.
func (a *Agent) Action() string {
	if a.lastTool == nil {
		return "Starting"
	}
	return a.lastTool.action()
}

func (t toolUse) action() string {
	switch t.name {
	case "Bash":
		return cmp.Or(t.str("description"), ansi.Trunc(t.str("command"), 80))
	case "Read", "Edit", "Write", "MultiEdit":
		verb := map[string]string{"Read": "Reading", "Write": "Writing"}[t.name]
		return cmp.Or(verb, "Editing") + " " + shortPath(t.str("file_path"))
	case "Grep":
		return "Searching for “" + t.str("pattern") + "”"
	case "Glob":
		return "Listing " + t.str("pattern")
	case "TodoWrite":
		return "Updating its plan"
	case "Skill":
		return "Using skill " + cmp.Or(t.str("skill"), t.str("name"))
	case "SubagentHandback":
		return "Handed back its report"
	}
	return t.name
}

var testFile = regexp.MustCompile(`(Tests?/|\.test\.|Tests\.cs)`)

// Phase is what he is doing, as the text style shows it.
func (a *Agent) Phase(extraTests []string) string {
	if a.Main {
		if a.Status(clock.Now()) == "waiting" {
			return names.WaitingForYou
		}
		if a.Helpers && (a.endedTurn || a.State == "idle") {
			return names.WaitingForAgents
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

// Scene is the phase, told apart further: what the pixel style shows.
func (a *Agent) Scene(extraTests []string) string {
	phase := a.Phase(extraTests)
	if phase == names.WaitingForYou && a.NeedsAnswer() {
		return names.NeedsAnswer
	}
	if phase == names.WaitingForYou || phase == names.WaitingForAgents || a.lastTool == nil {
		return phase
	}
	if a.lastTool.name == "Bash" && (phase == "working" || phase == "checking") {
		phase = commandActivity(a.lastTool.str("command"), phase)
	} else {
		phase = cmp.Or(activityTools[a.lastTool.name], phase)
	}
	if phase == "writing code" && docsFile.MatchString(a.lastTool.str("file_path")) {
		return "writing docs"
	}
	if phase == "writing code" && designFile.MatchString(a.lastTool.str("file_path")) {
		return "designing"
	}
	if a.lastTool.name == "Monitor" && commandActivity(a.lastTool.str("command"), "working") == "watching checks" {
		return "watching checks"
	}
	if phase == "working" && strings.HasPrefix(a.lastTool.name, "mcp__") {
		if designTool.MatchString(a.lastTool.name) {
			return "designing"
		}
		return "calling"
	}
	if !a.Main {
		for _, s := range specialists {
			if slices.Contains(s.instead, phase) && s.kind.MatchString(a.Kind()) {
				return s.scene
			}
		}
	}
	return phase
}

// docsFile is a file for people to read. CLAUDE.md and the like are too, near enough.
var docsFile = regexp.MustCompile(`(?i)\.(?:md|mdx|markdown|rst|adoc|asciidoc|tex)\z`)

// designFile and designTool: styles and drawings, and MCP tools for them.
var designFile, designTool = regexp.MustCompile(`(?i)\.(?:css|scss|sass|less|svg)\z`), regexp.MustCompile(`(?i)figma|penpot`)

// specialists are the types of agents that have a scene of their own, and what they do it instead of.
var specialists = []struct {
	kind    *regexp.Regexp
	scene   string
	instead []string
}{
	{regexp.MustCompile(`(?i)\bdocs?\b|document|\bwriter\b`), "writing docs", []string{"writing code"}},
	{regexp.MustCompile(`(?i)(?:\A|[^a-z])(?:u[ix]|uiux)(?:[^a-z]|\z)|(?:\A|:)designer|(?:web|visual|graphic|product|interface)[-_ ]design`), "designing", []string{"writing code"}},
	{regexp.MustCompile(`(?i)review`), "reviewing", []string{"reading", "git"}},
	{regexp.MustCompile(`(?i)\bplan|architect`), "planning", []string{"reading", "searching code"}},
	{regexp.MustCompile(`(?i)explor`), "investigating", []string{"reading", "searching code"}},
}

// NeedsAnswer tells whether Claude stopped in the middle of a turn to ask something, such as for a permission.
func (a *Agent) NeedsAnswer() bool { return a.State == "waiting" }

// Status is running, idle or done; or for the main session, running or waiting.
func (a *Agent) Status(now float64) string {
	quiet := 0.0
	if a.LastSeen != 0 {
		quiet = now - a.LastSeen
	}
	if a.Main {
		rests := a.State == "idle" || a.State == "waiting" || a.State != "busy" && (a.endedTurn && quiet > 5 || quiet > 600)
		if rests && !(a.Helpers && a.State != "waiting") { // a question of his own can't be answered by the subagents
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
	p = strings.ReplaceAll(p, Home, "~")
	if m := worktree.FindStringSubmatch(p); m != nil {
		p = m[1]
	}
	if parts := strings.Split(p, "/"); len(parts) > 3 {
		return strings.Join(parts[len(parts)-3:], "/")
	}
	return p
}
