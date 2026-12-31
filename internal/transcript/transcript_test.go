package transcript

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	names "github.com/RenTheProgrammer/shellevision/internal/phase"
	"github.com/RenTheProgrammer/shellevision/internal/testkit"
)

func sessionOf(state string, lines ...string) *Agent {
	a := NewSession("/x/projects/-p/abc.jsonl")
	a.State = state
	for _, l := range lines {
		a.Read([]byte(l))
	}
	return a
}

func TestReadsWhatWasAdded(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agent-a1.jsonl")
	testkit.Write(t, strings.TrimSuffix(path, ".jsonl")+".meta.json", `{"agentType":"Explore","description":"look","model":3}`)
	first := testkit.LineOf("attachment", 5, nil, nil) + "\n" + testkit.LineOf("user", 100, "x\n## Goal\nGo", nil) + "\nnot json\n"
	testkit.Write(t, path, first+`{"type":"assis`)
	a := New(path)
	a.update()
	testkit.Equal(t, "first part", fmt.Sprint(a.Kind(), a.Title(), a.Goal(), a.Started, a.Tools), fmt.Sprint("Explore", "look", "Go", 100.0, 0))
	testkit.Write(t, path, first+testkit.Used(130, "Read", nil)+"\n")
	a.update()
	testkit.Equal(t, "second part", fmt.Sprint(a.Tools, a.Started, a.LastSeen), fmt.Sprint(1, 100.0, 130.0))
	testkit.Write(t, path, testkit.LineOf("user", 200, "again", nil)+"\n")
	a.update()
	testkit.Equal(t, "rewritten", fmt.Sprint(a.Goal(), a.Tools, a.Started), fmt.Sprint("again", 0, 200.0))
	_ = os.Remove(path)
	a.update()
}

func TestStrangeLines(t *testing.T) {
	a := New("/x/agent-a.jsonl")
	for _, l := range testkit.StrangeLines {
		a.Read([]byte(l))
		NewSession("/x/s.jsonl").Read([]byte(l))
	}
	testkit.Equal(t, "brief", a.brief, "hi")
}

func TestPrompts(t *testing.T) {
	origin := func(kind string) testkit.Fields { return testkit.Fields{"origin": testkit.Fields{"kind": kind}} }
	text := func(s string) []any {
		return []any{testkit.Fields{"type": "image"}, testkit.Fields{"type": "text", "text": s}}
	}
	for _, c := range []struct{ line, want string }{
		{testkit.LineOf("user", 1, "hook", testkit.Fields{"isMeta": true}), ""}, {testkit.LineOf("user", 1, "x", origin("task-notification")), ""}, {testkit.LineOf("user", 1, "x", origin("peer")), ""},
		{testkit.Gave(1, "x"), ""}, {testkit.LineOf("user", 1, "<command-name>/model</command-name>", nil), ""}, {testkit.LineOf("user", 1, text("[Request interrupted by user]"), nil), ""},
		{testkit.LineOf("assistant", 1, "x", nil), ""}, {testkit.LineOf("user", 1, nil, nil), ""}, {testkit.Typed(1, "fix it"), "fix it"}, {testkit.LineOf("user", 1, "old", nil), "old"}, {testkit.LineOf("user", 1, text("look"), nil), "look"},
		{testkit.Typed(1, "<command-message>ship</command-message>\n<command-name>/ship</command-name>\n<command-args>now</command-args>"), "/ship now"},
	} {
		var r record
		if err := json.Unmarshal([]byte(c.line), &r); err != nil {
			t.Fatal(err)
		}
		testkit.Equal(t, c.line, asked(&r), c.want)
	}
}

func TestSessionStatus(t *testing.T) {
	testkit.At(t, testkit.TestNow)
	busy := []string{testkit.Typed(testkit.TestNow-60, "x"), testkit.Used(testkit.TestNow-20, "WebFetch", nil)}
	over := append(slices.Clone(busy), testkit.Ended(testkit.TestNow-10))
	for _, c := range []struct {
		lines         []string
		state         string
		helpers       bool
		status, scene string
	}{
		{busy, "busy", false, "running", "searching the web"}, {over, "idle", false, "waiting", names.WaitingForYou}, {over, "", false, "waiting", names.WaitingForYou}, {busy, "", false, "running", "searching the web"},
		{busy, "waiting", false, "waiting", names.NeedsAnswer}, {busy, "waiting", true, "waiting", names.NeedsAnswer}, {over, "idle", true, "running", names.WaitingForAgents}, {over, "", true, "running", names.WaitingForAgents},
		{busy, "idle", false, "waiting", names.WaitingForYou}, {[]string{testkit.Typed(testkit.TestNow-900, "x"), testkit.Used(testkit.TestNow-800, "Read", nil)}, "busy", false, "running", "reading"},
	} {
		a := sessionOf(c.state, c.lines...)
		a.Helpers = c.helpers
		testkit.Equal(t, fmt.Sprintf("%s %v", c.state, c.helpers), a.Status(testkit.TestNow)+", "+a.Scene(nil), c.status+", "+c.scene)
	}
}

func TestATurnStartsAgain(t *testing.T) {
	a := sessionOf("", testkit.Typed(testkit.TestNow-500, "first"), testkit.Used(testkit.TestNow-400, "Read", nil), testkit.Gave(testkit.TestNow-390, "== 3 passed in 0.1s =="), testkit.Ended(testkit.TestNow-380),
		`{"type":"ai-title","aiTitle":"a-title"}`, testkit.Typed(testkit.TestNow-60, "second"), testkit.LineOf("user", testkit.TestNow-50, "side", testkit.Fields{"isSidechain": true}), testkit.Used(testkit.TestNow-2, "Bash", testkit.Fields{"command": "git status"}))
	testkit.Equal(t, "session", fmt.Sprint(a.ID, a.Title(), a.Goal(), a.Tools, a.Tests, a.Verdict, a.Started), fmt.Sprint("abc", "a-title", "second", 1, "", a.Verdict, testkit.TestNow-60))
	if a.Verdict != nil {
		t.Error("old test result")
	}
	a.Read([]byte(`{"type":"custom-title","customTitle":"mine"}`))
	a.Read([]byte(`{"type":"ai-title","aiTitle":"b"}`))
	testkit.Equal(t, "title", a.Title(), "mine")
}

func TestFindsTheSessions(t *testing.T) {
	dir := t.TempDir()
	testkit.Swap(t, &projects, filepath.Join(dir, "projects"))
	testkit.Swap(t, &sessions, filepath.Join(dir, "sessions"))
	p, q := filepath.Join(projects, "-p"), filepath.Join(projects, "-q")
	put := func(name, folder string, pid int, more string) string {
		if pid != 0 {
			testkit.Write(t, filepath.Join(sessions, name+".json"), fmt.Sprintf(`{"pid":%d,"sessionId":%q%s}`, pid, name, more))
		}
		return testkit.Write(t, filepath.Join(folder, name+".jsonl"), testkit.Typed(1, name)+"\n")
	}
	found := func(pid int, dirs ...string) string {
		into := map[string]*Agent{}
		FindSessions(into, dirs, pid)
		var out []string
		for _, a := range ByPath(into) {
			out = append(out, a.ID+"="+a.State+"="+a.brief)
		}
		return strings.Join(out, " ")
	}
	// no session files: the latest transcript, while it is fresh
	old, latest := put("old", p, 0, ""), put("new", p, 0, "")
	_ = os.Chtimes(old, time.Now(), time.Now().Add(-time.Minute))
	testkit.Equal(t, "latest", found(0, p), "new==new")
	_ = os.Chtimes(latest, time.Now(), time.Now().Add(-time.Hour))
	_ = os.Chtimes(old, time.Now(), time.Now().Add(-2*time.Hour))
	testkit.Equal(t, "stale", found(0, p), "")
	me, parent := os.Getpid(), os.Getppid()
	put("mine", p, me, `,"status":"busy"`)
	put("elsewhere", q, parent, `,"status":"idle"`)
	put("ended", p, 1<<30, "")
	put("reused", p, me, `,"procStart":"1"`)
	testkit.Write(t, filepath.Join(sessions, "bad.json"), "{")
	testkit.Equal(t, "project", found(0, p), "mine=busy=mine")
	testkit.Equal(t, "both", found(0, p, q), "mine=busy=mine elsewhere=idle=elsewhere")
	testkit.Equal(t, "followed", found(parent, p), "elsewhere=idle=elsewhere")
	put("mine", p, me, `,"status":"new-word"`)
	testkit.Equal(t, "unknown status", found(0, p), "mine==mine")
	kept := map[string]*Agent{}
	FindSessions(kept, []string{p}, 0)
	_ = os.Remove(filepath.Join(sessions, "mine.json"))
	FindSessions(kept, []string{p}, 0)
	testkit.Equal(t, "ended", len(kept), 0)
}

func TestProjectDirs(t *testing.T) {
	testkit.Swap(t, &projects, t.TempDir())
	for _, d := range []string{"-home-u-Projects-marble-mobile", "-home-u-Projects"} {
		_ = os.Mkdir(filepath.Join(projects, d), 0o755)
	}
	for path, want := range map[string]string{"/home/u/Projects/marble_mobile": "-home-u-Projects-marble-mobile", "/home/u/Projects/my.site": "-home-u-Projects", "/other/x": "-other-x"} {
		testkit.Equal(t, path, fmt.Sprint(ProjectDirs(false, path)), fmt.Sprint([]string{filepath.Join(projects, want)}))
	}
	testkit.Equal(t, "all", len(ProjectDirs(true, "")), 2)
}

func TestDiscover(t *testing.T) {
	dir := t.TempDir()
	fresh := testkit.Write(t, filepath.Join(dir, "s1", "subagents", "agent-a.jsonl"), "")
	old := testkit.Write(t, filepath.Join(dir, "s1", "subagents", "agent-b.jsonl"), "")
	_ = os.Chtimes(old, time.Now(), time.Now().Add(-4*time.Hour))
	agents := map[string]*Agent{}
	Discover(agents, []string{dir}, 3)
	testkit.Equal(t, "found", len(agents), 1)
	kept := agents[fresh]
	Discover(agents, []string{dir}, 5)
	testkit.Equal(t, "found", len(agents), 2)
	testkit.Equal(t, "same one", agents[fresh], kept)
	_ = os.Remove(fresh)
	Discover(agents, []string{dir}, 5)
	testkit.Equal(t, "left", len(agents), 1)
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

func TestScenesOfTheirOwn(t *testing.T) {
	bash := func(command string) string {
		return testkit.Used(testkit.TestNow, "Bash", map[string]any{"command": command})
	}
	read := testkit.Used(testkit.TestNow, "Read", map[string]any{"file_path": "a.go"})
	edit := func(file string) string {
		return testkit.Used(testkit.TestNow, "Edit", testkit.Fields{"file_path": file})
	}
	for _, c := range []struct{ kind, line, scene string }{
		{"code-reviewer", read, "reviewing"}, {"feature-dev:code-reviewer", bash("git diff main"), "reviewing"}, {"Security-Review", bash("cat a.go"), "reviewing"},
		{"code-reviewer", bash("go test ./..."), "running tests"}, {"code-reviewer", bash("rg TODO"), "searching code"}, {"backend-developer", read, "reading"}, {"backend-developer", bash("git diff"), "git"},
		{"Plan", read, "planning"}, {"feature-dev:code-architect", bash("rg TODO"), "planning"}, {"Plan", bash("git log"), "git"}, {"explanation-writer", read, "reading"},
		{"Explore", read, "investigating"}, {"feature-dev:code-explorer", bash("rg TODO"), "investigating"}, {"Explore", bash("go test ./..."), "running tests"},
		{"agent", bash("git add -A && git commit -m 'x: git push'"), "committing"}, {"code-reviewer", bash("git -C /a commit -m x"), "committing"},
		{"agent", bash("git commit -qm x && git push"), "pushing"}, {"agent", bash("git stash push"), "git"}, {"agent", bash("git log --grep commit"), "git"},
		{"agent", testkit.Used(testkit.TestNow, "mcp__docs__search", nil), "calling"},
		{"agent", edit("README.md"), "writing docs"}, {"agent", edit("docs/guide.rst"), "writing docs"}, {"agent", edit("main.go"), "writing code"},
		{"docs-writer", edit("site/index.html"), "writing docs"}, {"code-documenter", edit("main.go"), "writing docs"}, {"docs-writer", read, "reading"},
		{"docs-writer", edit("tests/a.test.ts"), "writing tests"}, {"docker-expert", edit("main.go"), "writing code"},
		{"ui-designer", edit("src/Button.tsx"), "designing"}, {"team:ui_ux_designer", edit("a.html"), "designing"}, {"designer", edit("a.html"), "designing"}, {"agent", edit("src/site.css"), "designing"},
		{"ui-designer", edit("spec.md"), "writing docs"}, {"ui-designer", read, "reading"}, {"api-designer", edit("api.go"), "writing code"}, {"build-fixer", edit("a.go"), "writing code"},
		{"agent", testkit.Used(testkit.TestNow, "mcp__claude_ai_Figma__use_figma", nil), "designing"},
		{"agent", bash("gh pr checks 12 --watch"), "watching checks"}, {"code-reviewer", bash("sleep 8; gh pr checks -R a/b"), "watching checks"},
		{"agent", bash("git push && gh run watch 53 --exit-status"), "watching checks"}, {"agent", bash("gh pr checks # lint and build"), "watching checks"},
		{"agent", bash("gh pr view 12"), "git"}, {"agent", bash("gh pr create --title checks"), "git"},
		{"agent", testkit.Used(testkit.TestNow, "Monitor", testkit.Fields{"command": "until gh pr checks 12; do sleep 30; done"}), "watching checks"},
		{"agent", testkit.Used(testkit.TestNow, "Monitor", testkit.Fields{"command": "tail -f log"}), "waiting"},
	} {
		a := New("/x/agent-a.jsonl")
		a.KindName = c.kind
		a.Read([]byte(c.line))
		testkit.Equal(t, c.kind+" "+c.line, a.Scene(nil), c.scene)
	}
}

func TestDeployments(t *testing.T) {
	for scene, commands := range map[string][]string{
		"deploying": {"terraform -chdir=infra apply -auto-approve", "cdk deploy --all", "npx cdk deploy", "npm run build && vercel deploy --prod", "vercel --prod", "kubectl apply -f k8s/", "kubectl -n web rollout status deploy/api",
			"helm upgrade --install api ./chart", "gcloud run deploy api --source .", "aws s3 sync dist s3://bucket", "aws lambda update-function-code --function-name x", "docker push a/b:1", "npm run deploy", "./scripts/deploy.sh prod", "bash scripts/deploy-api.sh", "make deploy", "fly deploy"},
		"flashing a device": {"esptool.py --port /dev/ttyUSB0 write_flash 0x0 a.bin", "python -m esptool write_flash 0x0 a.bin", "arduino-cli upload -p /dev/ttyACM0 .", "pio run -t upload", "idf.py -p /dev/ttyUSB0 flash monitor", "west flash", "avrdude -p m328p -U flash:w:a.hex",
			"cargo flash --chip x", "make flash", "adb install app.apk", "cargo build && probe-rs download a.elf"},
		"building":       {"cargo build", "make all", "make download", "docker build ."},
		"working":        {"terraform plan", "terraform destroy", "aws s3 cp s3://bucket/a .", "kubectl get pods", "aws s3 ls", "adb logcat", "arduino-cli board list", "esptool.py chip_id"},
		"reading":        {"cat deploy.sh", "ls deploy"},
		"git":            {"git checkout deploy", "git diff -- deploy.sh"},
		"committing":     {"git commit -m 'make flash; cdk deploy'"},
		"searching code": {"rg 'terraform apply'", "grep -rn deploy ."},
	} {
		for _, command := range commands {
			testkit.Equal(t, command, commandActivity(command, "working"), scene)
		}
	}
	testkit.Equal(t, "described as a build", commandActivity("cdk deploy", "checking"), "deploying")
}
