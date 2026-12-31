package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestReadsWhatWasAdded(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agent-a1.jsonl")
	write(t, strings.TrimSuffix(path, ".jsonl")+".meta.json", `{"agentType":"Explore","description":"look","model":3}`)
	first := lineOf("attachment", 5, nil, nil) + "\n" + lineOf("user", 100, "x\n## Goal\nGo", nil) + "\nnot json\n"
	write(t, path, first+`{"type":"assis`)
	a := newAgent(path)
	a.update()
	equal(t, "first part", fmt.Sprint(a.kind(), a.title(), a.goal(), a.started, a.tools), fmt.Sprint("Explore", "look", "Go", 100.0, 0))
	write(t, path, first+used(130, "Read", nil)+"\n")
	a.update()
	equal(t, "second part", fmt.Sprint(a.tools, a.started, a.lastTS), fmt.Sprint(1, 100.0, 130.0))
	write(t, path, lineOf("user", 200, "again", nil)+"\n")
	a.update()
	equal(t, "rewritten", fmt.Sprint(a.goal(), a.tools, a.started), fmt.Sprint("again", 0, 200.0))
	_ = os.Remove(path)
	a.update()
}

func TestStrangeLines(t *testing.T) {
	a := newAgent("/x/agent-a.jsonl")
	for _, l := range []string{``, `null`, `3`, `[]`, `{}`, `{"type":3}`, `{"type":"user","message":"x"}`, `{"type":"user","message":{"content":[3,null,{"type":"text"},{"type":"tool_result","content":[null,{"text":4}]}]}}`,
		`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"TodoWrite","input":{"todos":[3,{"status":4}]}},{"type":"tool_use","name":"Bash","input":[]}]}}`, `{"type":"user","origin":"x","message":{"content":"hi"}}`} {
		a.read([]byte(l))
		newSession("/x/s.jsonl").read([]byte(l))
	}
	at(t, testNow)
	for level := range 5 {
		card(a, 60, testNow, 3, testOptions(nil), level)
	}
	equal(t, "brief", a.brief, "hi")
}

func TestPrompts(t *testing.T) {
	origin := func(kind string) fields { return fields{"origin": fields{"kind": kind}} }
	text := func(s string) []any { return []any{fields{"type": "image"}, fields{"type": "text", "text": s}} }
	for _, c := range []struct{ line, want string }{
		{lineOf("user", 1, "hook", fields{"isMeta": true}), ""}, {lineOf("user", 1, "x", origin("task-notification")), ""}, {lineOf("user", 1, "x", origin("peer")), ""},
		{gave(1, "x"), ""}, {lineOf("user", 1, "<command-name>/model</command-name>", nil), ""}, {lineOf("user", 1, text("[Request interrupted by user]"), nil), ""},
		{lineOf("assistant", 1, "x", nil), ""}, {lineOf("user", 1, nil, nil), ""}, {typed(1, "fix it"), "fix it"}, {lineOf("user", 1, "old", nil), "old"}, {lineOf("user", 1, text("look"), nil), "look"},
		{typed(1, "<command-message>ship</command-message>\n<command-name>/ship</command-name>\n<command-args>now</command-args>"), "/ship now"},
	} {
		var r record
		if err := json.Unmarshal([]byte(c.line), &r); err != nil {
			t.Fatal(err)
		}
		equal(t, c.line, asked(&r), c.want)
	}
}

func TestSessionStatus(t *testing.T) {
	at(t, testNow)
	busy := []string{typed(testNow-60, "x"), used(testNow-20, "WebFetch", nil)}
	over := append(slices.Clone(busy), ended(testNow-10))
	for _, c := range []struct {
		lines         []string
		state         string
		helpers       bool
		status, scene string
	}{
		{busy, "busy", false, "running", "searching the web"}, {over, "idle", false, "waiting", waitingForYou}, {over, "", false, "waiting", waitingForYou}, {busy, "", false, "running", "searching the web"},
		{busy, "waiting", false, "waiting", waitingForYou}, {busy, "waiting", true, "waiting", waitingForYou}, {over, "idle", true, "running", waitingForAgents}, {over, "", true, "running", waitingForAgents},
		{busy, "idle", false, "waiting", waitingForYou}, {[]string{typed(testNow-900, "x"), used(testNow-800, "Read", nil)}, "busy", false, "running", "reading"},
	} {
		a := mainSession(c.state, c.lines...)
		a.helpers = c.helpers
		equal(t, fmt.Sprintf("%s %v", c.state, c.helpers), a.status(testNow)+", "+a.scene(nil), c.status+", "+c.scene)
	}
}

func TestATurnStartsAgain(t *testing.T) {
	a := mainSession("", typed(testNow-500, "first"), used(testNow-400, "Read", nil), gave(testNow-390, "== 3 passed in 0.1s =="), ended(testNow-380),
		`{"type":"ai-title","aiTitle":"a-title"}`, typed(testNow-60, "second"), lineOf("user", testNow-50, "side", fields{"isSidechain": true}), used(testNow-2, "Bash", fields{"command": "git status"}))
	equal(t, "session", fmt.Sprint(a.id, a.title(), a.goal(), a.tools, a.tests, a.verdict, a.started), fmt.Sprint("abc", "a-title", "second", 1, "", a.verdict, testNow-60))
	if a.verdict != nil {
		t.Error("old test result")
	}
	feed(a, `{"type":"custom-title","customTitle":"mine"}`, `{"type":"ai-title","aiTitle":"b"}`)
	equal(t, "title", a.title(), "mine")
}

func TestFindsTheSessions(t *testing.T) {
	dir := t.TempDir()
	swap(t, &projects, filepath.Join(dir, "projects"))
	swap(t, &sessions, filepath.Join(dir, "sessions"))
	p, q := filepath.Join(projects, "-p"), filepath.Join(projects, "-q")
	put := func(name, folder string, pid int, more string) string {
		if pid != 0 {
			write(t, filepath.Join(sessions, name+".json"), fmt.Sprintf(`{"pid":%d,"sessionId":%q%s}`, pid, name, more))
		}
		return write(t, filepath.Join(folder, name+".jsonl"), typed(1, name)+"\n")
	}
	found := func(pid int, dirs ...string) string {
		into := map[string]*Agent{}
		findSessions(into, dirs, pid)
		var out []string
		for _, a := range byPath(into) {
			out = append(out, a.id+"="+a.state+"="+a.brief)
		}
		return strings.Join(out, " ")
	}
	// no session files: the latest transcript, while it is fresh
	old, latest := put("old", p, 0, ""), put("new", p, 0, "")
	_ = os.Chtimes(old, time.Now(), time.Now().Add(-time.Minute))
	equal(t, "latest", found(0, p), "new==new")
	_ = os.Chtimes(latest, time.Now(), time.Now().Add(-time.Hour))
	_ = os.Chtimes(old, time.Now(), time.Now().Add(-2*time.Hour))
	equal(t, "stale", found(0, p), "")
	me, parent := os.Getpid(), os.Getppid()
	put("mine", p, me, `,"status":"busy"`)
	put("elsewhere", q, parent, `,"status":"idle"`)
	put("ended", p, 1<<30, "")
	put("reused", p, me, `,"procStart":"1"`)
	write(t, filepath.Join(sessions, "bad.json"), "{")
	equal(t, "project", found(0, p), "mine=busy=mine")
	equal(t, "both", found(0, p, q), "mine=busy=mine elsewhere=idle=elsewhere")
	equal(t, "followed", found(parent, p), "elsewhere=idle=elsewhere")
	put("mine", p, me, `,"status":"new-word"`)
	equal(t, "unknown status", found(0, p), "mine==mine")
	kept := map[string]*Agent{}
	findSessions(kept, []string{p}, 0)
	_ = os.Remove(filepath.Join(sessions, "mine.json"))
	findSessions(kept, []string{p}, 0)
	equal(t, "ended", len(kept), 0)
}

func TestProjectDirs(t *testing.T) {
	swap(t, &projects, t.TempDir())
	for _, d := range []string{"-home-u-Projects-marble-mobile", "-home-u-Projects"} {
		_ = os.Mkdir(filepath.Join(projects, d), 0o755)
	}
	for path, want := range map[string]string{"/home/u/Projects/marble_mobile": "-home-u-Projects-marble-mobile", "/home/u/Projects/my.site": "-home-u-Projects", "/other/x": "-other-x"} {
		equal(t, path, fmt.Sprint(projectDirs(false, path)), fmt.Sprint([]string{filepath.Join(projects, want)}))
	}
	equal(t, "all", len(projectDirs(true, "")), 2)
}

func TestDiscover(t *testing.T) {
	dir := t.TempDir()
	fresh := write(t, filepath.Join(dir, "s1", "subagents", "agent-a.jsonl"), "")
	old := write(t, filepath.Join(dir, "s1", "subagents", "agent-b.jsonl"), "")
	_ = os.Chtimes(old, time.Now(), time.Now().Add(-4*time.Hour))
	agents := map[string]*Agent{}
	discover(agents, []string{dir}, 3)
	equal(t, "found", len(agents), 1)
	kept := agents[fresh]
	discover(agents, []string{dir}, 5)
	equal(t, "found", len(agents), 2)
	equal(t, "same one", agents[fresh], kept)
	_ = os.Remove(fresh)
	discover(agents, []string{dir}, 5)
	equal(t, "left", len(agents), 1)
}

func TestLongCommandsAreQuick(t *testing.T) {
	start := time.Now()
	for _, c := range []string{strings.Repeat("grep a | ", 5000), strings.Repeat("cat <<A\n", 2000), "x <<EOF\n" + strings.Repeat("git\n", 50000), "sed " + strings.Repeat("a ", 20000), "mvn " + strings.Repeat("a ", 5000), strings.Repeat("npm -x ", 3000)} {
		commandActivity(c, commandPhase(c, "", nil))
	}
	if took := time.Since(start); took > 5*time.Second {
		t.Error(took)
	}
}
