package transcript

import (
	"regexp"
	"strings"

	"github.com/RenTheProgrammer/shellevision/internal/kit"
)

// ---------- test summaries ----------

type result struct{ failed, passed, skipped int }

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
		c[word] = kit.Atoi(m[1])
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
			r, ok = result{r.failed + kit.Atoi(m[2]), r.passed + kit.Atoi(m[1]), r.skipped + kit.Atoi(m[3])}, true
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
				bad := kit.Atoi(m[2]) + kit.Atoi(m[3])
				r = result{r.failed + bad, r.passed + kit.Atoi(m[1]) - bad - kit.Atoi(m[4]), r.skipped + kit.Atoi(m[4])}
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
