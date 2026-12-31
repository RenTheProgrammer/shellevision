package transcript

import (
	"regexp"
	"strings"
	"time"

	"github.com/RenTheProgrammer/shellevision/internal/kit"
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
	{"flashing a device", starts(
		`(?:esptool(?:\.py)?|espflash|west|idf\.py|picotool|probe-rs|nrfjprog)\s(?:.*\s)?(?:write[-_]flash|flash|download|load|--program)|(?:cargo|make)\s(?:.*\s)?(?:flash|embed|upload)` +
			`|arduino-cli\s(?:.*\s)?(?:upload|(?:-u|--upload))|(?:pio|platformio)\s(?:.*\s)?(?:-t|--target)[\s=]*upload` +
			`|avrdude|dfu-util|openocd|bossac|teensy_loader_cli|st-flash|JLinkExe|mpremote\s(?:.*\s)?cp` +
			`|adb\s(?:.*\s)?(?:install|push|sideload)|flutter` + flags + `install|xcrun\s+devicectl\s(?:.*\s)?install|balena` + flags + `push`)},
	{"deploying", starts(
		`(?:terraform|tofu|terragrunt)` + flags + `apply|pulumi` + flags + `(?:up|update)|(?:cdk|sam|serverless|sls|netlify|fly|flyctl|wrangler|firebase|eb|copilot|sst|vercel|make)\s(?:.*\s)?deploy` +
			`|vercel\s(?:.*\s)?--prod|wrangler\s(?:.*\s)?publish|railway` + flags + `up|kubectl` + flags + `(?:apply|rollout|set)|helm` + flags + `(?:install|upgrade)|ansible-playbook` +
			`|(?:gcloud|aws|az)\s(?:.*\s)?(?:deploy|deployment|create-deployment|update-function-code|update-service)|aws\s(?:.*\s)?s3\s+(?:sync|cp)\s+(?!s3://)\S+\s+s3://\S+` +
			`|docker` + flags + `push|(?:npm|pnpm|yarn|bun)` + flags + `(?:run\s+)?deploy|(?:(?:ba|z)?sh\s+(?:\S*/)?)?deploy(?:[-_.]\S+)?`)},
	{"building", starts(
		`(?:npm|pnpm|yarn|bun)` + flags + `(?:(?:run\s+)?build|install|ci|i|add)|(?:dotnet|cargo|go)` + flags + `(?:build|publish|restore|install)` +
			`|(?:pip3?|uv|poetry|bundle|composer|brew|apt|apt-get)` + flags + `(?:pip\s+)?(?:install|add|sync)` +
			`|docker(?:-compose|\s+compose)?` + flags + `(?:build|pull)|make(?!\s+\S*(?:test|check|lint))|cmake|ninja|webpack|rollup|esbuild|(?:vite|next)\s+build` +
			`|gradlew?\s(?:.*\s)?(?:build|assemble)|mvnw?\s(?:.*\s)?(?:package|install|compile)`)},
	{"watching checks", starts(`gh` + flags + `(?:pr` + flags + `checks|run` + flags + `(?:watch|view|list))`)},
	{"pushing", starts(`git` + flags + `push`)},
	{"committing", starts(`git` + flags + `commit`)},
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

var phases, scenes = kit.NewCache[[3]string, string](1024), kit.NewCache[[2]string, string](1024)

func commandPhase(command, description string, extraTests []string) string {
	return phases.Get([3]string{command, description, strings.Join(extraTests, "\x00")}, func() string {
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
	return scenes.Get([2]string{command, phase}, func() string {
		// the text of a heredoc is no command, and of a pipeline only the start says what it is for
		command = replace(heredoc, command, "${3}\n")
		command = replace(piped, unquoted(command), " ")
		for _, a := range activities {
			if (phase == "working" || kit.Among(a.name, "building", "watching checks", "deploying", "flashing a device")) && runs(a.tools, command) {
				return a.name
			}
		}
		return phase
	})
}
