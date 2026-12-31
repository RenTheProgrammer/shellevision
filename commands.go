package main

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/dlclark/regexp2"
)

// What a shell command is for. These patterns look ahead and behind, which the standard library's regexp can't.

func pattern(p string, options regexp2.RegexOptions) *regexp2.Regexp {
	re := regexp2.MustCompile(p, options)
	re.MatchTimeout = time.Second
	return re
}

// tool compiles a pattern for the start of a command.
func tool(p string) *regexp2.Regexp { return pattern(`\A(?:`+p+`)`, regexp2.None) }

const flags = `(?:\s+[-+]\S+(?:\s+[^-+\s]\S*)?)*?\s+` // options between a tool and its subcommand

var (
	wrapper = tool( // what may stand in front of the tool that does the work
		`\s*(?:[({]\s*|\w+=\S*\s+|(?:sudo|time|env|command|exec|nice|npx|bunx|xvfb-run|php)\s+(?:-\S+\s+)*` +
			`|timeout\s+(?:-\S+\s+)*\S+\s+|(?:pnpm|yarn|npm|bun)\s+(?:exec|dlx|x)\s+(?:--\s+)?` +
			`|(?:uv|poetry|pipenv|hatch|pdm|rye)\s+run\s+|bundle\s+exec\s+|(?:\S*/)?python[\d.]*\s+-m\s+` +
			`|docker(?:-compose|\s+compose)?\s+(?:exec|run)\s+(?:-\S+\s+)*\S+\s+)`)
	testRun = tool(
		`(?:\S*/)?(?:(?:pytest|py\.test|jest|vitest|rspec|phpunit)(?=[\s)]|$)` +
			`|(?:npm|yarn|pnpm|bun)` + flags + `(?:run\s+)?test(?=[\s:)]|$)|(?:dotnet|go|cargo|mix)` + flags + `test(?=[\s)]|$)` +
			`|mvnw?(?!.*\s-D(?:skipTests|maven\.test\.skip))\s(?:.*\s)?(?:test|verify)(?=[\s)]|$)` +
			`|gradlew?\s(?:.*\s)?(?<!-x )(?:\S*:)?test(?=[\s)]|$))`)
	checkRun = tool(
		`(?:\S*/)?(?:(?:ruff|mypy|pyright|flake8|eslint|tsc|golangci-lint|rubocop|phpstan)(?=[\s)]|$)` +
			`|cargo` + flags + `(?:check|clippy)(?=[\s)]|$)|go` + flags + `vet(?=[\s)]|$))`)
	testWords  = regexp.MustCompile(`dotnet test|npm (run )?test|vitest`)
	checkWords = regexp.MustCompile(`typecheck|lint|build`)
	shellC     = pattern(`(\s-\w*c\s+)(['"])(.*?)\2`, regexp2.Singleline)
	quoted     = regexp.MustCompile(`'[^']*'|"[^"]*"`)
	separators = regexp.MustCompile(`[;&|\n]+`)
	heredoc    = pattern(`(?<!<)<<-?\s*(['"]?)(\w+)\1([^\n]*)\n.*?(?:^\s*\2\s*$|\z)`, regexp2.Singleline|regexp2.Multiline)
	piped      = pattern(`(?<!\|)\|(?!\|)[^;&|\n]*`, regexp2.None)
)

func starts(tools string) *regexp2.Regexp {
	return tool(`(?:(?:do|then|else|if|while|until|!)\s+)*(?:\S*/)?(?:` + tools + `)(?=[\s):]|$)`)
}

// activities are what else a command can be, for the scenes of the pixel style; the first match counts.
var activities = []struct {
	name  string
	tools *regexp2.Regexp
}{
	{"building", starts(
		`(?:npm|pnpm|yarn|bun)` + flags + `(?:(?:run\s+)?build|install|ci|i|add)|(?:dotnet|cargo|go)` + flags + `(?:build|publish|restore|install)` +
			`|(?:pip3?|uv|poetry|bundle|composer|brew|apt|apt-get)` + flags + `(?:pip\s+)?(?:install|add|sync)` +
			`|docker(?:-compose|\s+compose)?` + flags + `(?:build|pull)|make(?!\s+\S*(?:test|check|lint))|cmake|ninja|webpack|rollup|esbuild|(?:vite|next)\s+build` +
			`|gradlew?\s(?:.*\s)?(?:build|assemble)|mvnw?\s(?:.*\s)?(?:package|install|compile)`)},
	{"git", starts(`git|gh`)},
	{"waiting", starts(`sleep|wait|tail\s(?:.*\s)?-(?:\w*[fF]\w*|-follow)`)},
	{"searching code", starts(`[ef]?grep|rg|ag|ack|fd|find`)},
	{"reading", starts(`cat(?!\s*>)|head|tail|sed(?!\s(?:.*\s)?(?:-\w*i|--in-place))|less|bat|ls|tree|wc|jq`)},
}

var activityTools = map[string]string{
	"WebFetch": "searching the web", "WebSearch": "searching the web", "Grep": "searching code", "Glob": "searching code",
	"Agent": "waiting", "TaskOutput": "waiting", "Monitor": "waiting",
}

func replace(re *regexp2.Regexp, s, with string) string {
	if out, err := re.Replace(s, with, -1, -1); err == nil {
		return out
	}
	return s
}

// unquoted empties the quotes, except for the script of sh -c '...'.
func unquoted(command string) string {
	return quoted.ReplaceAllString(replace(shellC, command, "${1}; ${3}"), "''")
}

// runs tells whether one of the command's parts starts with the tool, so that merely naming it doesn't count.
func runs(re *regexp2.Regexp, command string) bool {
	for _, part := range separators.Split(unquoted(command), -1) {
		for {
			m, err := wrapper.FindStringMatch(part)
			if err != nil || m == nil || m.Length == 0 {
				break
			}
			part = part[len(m.String()):]
		}
		if ok, err := re.MatchString(strings.TrimSpace(part)); ok && err == nil {
			return true
		}
	}
	return false
}

func mentions(command, extra string) bool {
	if strings.Contains(command, extra) {
		return true
	}
	re, err := regexp2.Compile(extra, regexp2.None)
	if err != nil {
		return false
	}
	re.MatchTimeout = time.Second
	ok, err := re.MatchString(command)
	return ok && err == nil
}

var phases, scenes = newCache[[3]string, string](1024), newCache[[2]string, string](1024)

func commandPhase(command, description string, extraTests []string) string {
	return phases.get([3]string{command, description, strings.Join(extraTests, "\x00")}, func() string {
		both := command + " " + description
		if testWords.MatchString(both) || runs(testRun, command) {
			return "running tests"
		}
		for _, extra := range extraTests {
			if mentions(command, extra) {
				return "running tests"
			}
		}
		if checkWords.MatchString(both) || runs(checkRun, command) {
			return "checking"
		}
		return "working"
	})
}

// commandActivity is a finer answer than the phase "working" or "checking".
func commandActivity(command, phase string) string {
	return scenes.get([2]string{command, phase}, func() string {
		// the text of a heredoc is no command, and of a pipeline only the start says what it is for
		command = replace(heredoc, command, "${3}\n")
		command = replace(piped, unquoted(command), " ")
		for _, a := range activities {
			if (phase == "working" || a.name == "building") && runs(a.tools, command) {
				return a.name
			}
		}
		return phase
	})
}

// ---------- test summaries ----------

type result struct{ failed, passed, skipped int }

func atoi(s string) int { n, _ := strconv.Atoi(s); return n }

var (
	countWords  = regexp.MustCompile(`(\d+) (\w+)`)
	pytestLine  = regexp.MustCompile(`(?m)^(?:=+ )?(\d+ \w+(?:, \d+ \w+)*) in [\d.]+s`)
	jestLine    = regexp.MustCompile(`(?m)^\s*Tests:\s+(.*\d+ total)`)
	goFailed    = regexp.MustCompile(`(?m)^FAIL\s+\S+\s+(?:[\d.]+s|\[\w+ failed\])`)
	goPassed    = regexp.MustCompile(`(?m)^ok\s+\S+\s+(?:[\d.]+s|\(cached\))`)
	goSkipped   = regexp.MustCompile(`(?m)^\?\s+\S+\s+\[no test files\]`)
	cargoLine   = regexp.MustCompile(`(?m)^test result: \w+\. (\d+) passed; (\d+) failed; (\d+) ignored`)
	mavenLine   = regexp.MustCompile(`Tests run:\s*(\d+), Failures:\s*(\d+), Errors:\s*(\d+), Skipped:\s*(\d+)(, Time elapsed)?`)
	dotnetLine  = regexp.MustCompile(`Passed!\s*-\s*Failed:\s*(\d+),\s*Passed:\s*(\d+),\s*Skipped:\s*(\d+)`)
	vitestLine  = regexp.MustCompile(`Tests\s+(?:(\d+) failed \| )?(\d+) passed`)
	colourCodes = regexp.MustCompile(`\x1b\[[0-9;]*m`)
)

// counts reads "3 passed, 1 failed".
func counts(text string) map[string]int {
	c := map[string]int{}
	for _, m := range countWords.FindAllStringSubmatch(text, -1) {
		word := m[2]
		if word == "errors" {
			word = "error"
		}
		c[word] = atoi(m[1])
	}
	return c
}

func last(re *regexp.Regexp, text string) (string, bool) {
	found := re.FindAllStringSubmatch(text, -1)
	if len(found) == 0 {
		return "", false
	}
	return found[len(found)-1][1], true
}

// summaries find the outcome of a test run in its output. needs: a text without it has none, and that is quick to see.
var summaries = []struct {
	name, needs string
	read        func(string) (result, bool)
}{
	{"pytest", " in ", func(text string) (result, bool) {
		line, _ := last(pytestLine, text)
		c := counts(line)
		for _, word := range []string{"passed", "failed", "skipped", "error"} {
			if _, ok := c[word]; ok {
				return result{c["failed"] + c["error"], c["passed"], c["skipped"]}, true
			}
		}
		return result{}, false
	}},
	{"jest", "Tests:", func(text string) (result, bool) {
		line, ok := last(jestLine, text)
		c := counts(line)
		return result{c["failed"], c["passed"], c["skipped"]}, ok
	}},
	{"go", "", func(text string) (result, bool) {
		if !strings.Contains(text, "FAIL") && !strings.Contains(text, "\nok") && !strings.HasPrefix(text, "ok") {
			return result{}, false
		}
		return goSummary(text)
	}},
	{"cargo", "test result:", func(text string) (r result, ok bool) { // adds up the unit, integration and doc tests
		for _, m := range cargoLine.FindAllStringSubmatch(text, -1) {
			r, ok = result{r.failed + atoi(m[2]), r.passed + atoi(m[1]), r.skipped + atoi(m[3])}, true
		}
		return r, ok
	}},
	{"maven", "Tests run:", func(text string) (r result, ok bool) { // the modules' totals, or the classes without a total
		found := mavenLine.FindAllStringSubmatch(text, -1)
		totals := false
		for _, m := range found {
			totals = totals || m[5] == ""
		}
		for _, m := range found {
			if !totals || m[5] == "" {
				bad := atoi(m[2]) + atoi(m[3])
				r = result{r.failed + bad, r.passed + atoi(m[1]) - bad - atoi(m[4]), r.skipped + atoi(m[4])}
			}
		}
		return r, len(found) > 0
	}},
}

// goSummary counts packages.
func goSummary(text string) (result, bool) {
	r := result{len(goFailed.FindAllString(text, -1)), len(goPassed.FindAllString(text, -1)), len(goSkipped.FindAllString(text, -1))}
	return r, r.failed > 0 || r.passed > 0
}
