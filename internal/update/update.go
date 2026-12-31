// Package update looks for a newer release.
package update

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"strings"
	"time"

	"github.com/RenTheProgrammer/shellevision/internal/clock"
	"github.com/RenTheProgrammer/shellevision/internal/kit"
)

// Version is set by scripts/build.sh; a program built in another way is "dev", and doesn't look for updates.
var Version = "dev"

const installer = "curl -fsSL https://raw.githubusercontent.com/RenTheProgrammer/shellevision/main/install.sh | sh"

var releases = "https://github.com/RenTheProgrammer/shellevision/releases"

func init() {
	if info, ok := debug.ReadBuildInfo(); ok && Version == "dev" && isRelease(info.Main.Version) { // go install ...@v1.2.3
		Version = info.Main.Version
	}
}

var releaseTag = regexp.MustCompile(`\Av(\d+)\.(\d+)\.(\d+)\z`)

func isRelease(v string) bool { return releaseTag.MatchString(v) }

func newerThan(a, b string) bool {
	x, y := releaseTag.FindStringSubmatch(a), releaseTag.FindStringSubmatch(b)
	if x == nil || y == nil {
		return false
	}
	for i := 1; i < 4; i++ {
		if kit.Atoi(x[i]) != kit.Atoi(y[i]) {
			return kit.Atoi(x[i]) > kit.Atoi(y[i])
		}
	}
	return false
}

// latestRelease asks GitHub, whose page of the latest release forwards to the one with its name.
func latestRelease() (string, error) {
	client := http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	request, err := http.NewRequest(http.MethodHead, releases+"/latest", nil)
	if err != nil {
		return "", err
	}
	request.Header.Set("User-Agent", "shellevision")
	answer, err := client.Do(request)
	if err != nil {
		return "", err
	}
	_ = answer.Body.Close()
	if _, tag, ok := strings.Cut(answer.Header.Get("Location"), "/releases/tag/"); ok && isRelease(tag) {
		return tag, nil
	}
	return "", errors.New("no release found at " + releases)
}

// NewerRelease is the name of a newer release, or "". It asks at most once a day; the answer is kept in a file, so that
// panes opened in between know it too.
func NewerRelease() string {
	dir, err := os.UserCacheDir()
	if err != nil || !isRelease(Version) {
		return ""
	}
	file := filepath.Join(dir, "shellevision", "latest-release")
	known, _ := os.ReadFile(file)
	latest := strings.TrimSpace(string(known))
	if clock.Now()-clock.Modified(file) > 24*3600 {
		if tag, err := latestRelease(); err == nil {
			latest = tag
		}
		if os.MkdirAll(filepath.Dir(file), 0o755) == nil { // also when GitHub didn't answer, to leave it alone for a day
			_ = os.WriteFile(file, []byte(latest+"\n"), 0o644)
		}
	}
	if newerThan(latest, Version) {
		return latest
	}
	return ""
}

// AskNow says whether there is a newer release.
func AskNow() (string, error) {
	latest, err := latestRelease()
	switch {
	case err != nil:
		return "", kit.Failure("shellevision: can't check for updates: " + err.Error())
	case !isRelease(Version):
		return "This shellevision was built from source. The latest release is " + latest + ".", nil
	case newerThan(latest, Version):
		return latest + " is out, this is " + Version + ". What's new: " + releases + "/tag/" + latest + "\nTo update:\n    " + installer, nil
	}
	return "shellevision " + Version + " is the latest.", nil
}
