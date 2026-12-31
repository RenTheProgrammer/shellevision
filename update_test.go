package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNewerThan(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{{"v1.2.3", "v1.2.2", true}, {"v1.10.0", "v1.9.9", true}, {"v2.0.0", "v1.9.9", true}, {"v1.2.3", "v1.2.3", false}, {"v1.2.2", "v1.2.3", false}, {"", "v1.0.0", false}, {"v1.0.1-beta", "v1.0.0", false}, {"v9.0.0", "dev", false}} {
		equal(t, c.a+" > "+c.b, newerThan(c.a, c.b), c.want)
	}
}

// github answers for the latest release, and counts the questions.
func github(t *testing.T, tag string) *int {
	asked := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked++
		if r.URL.Path != "/releases/latest" || r.UserAgent() != "agent-watch" {
			t.Error(r.URL, r.UserAgent())
		}
		if tag == "" {
			http.Redirect(w, r, "/releases", http.StatusFound)
			return
		}
		http.Redirect(w, r, "/releases/tag/"+tag, http.StatusFound)
	}))
	t.Cleanup(server.Close)
	swap(t, &releases, server.URL+"/releases")
	return &asked
}

func TestUpdateNote(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("HOME", cache)
	asked := github(t, "v1.3.0")
	equal(t, "built from source", updateNote(), "")
	equal(t, "asked", *asked, 0)
	swap(t, &version, "v1.2.0")
	equal(t, "older", updateNote(), "v1.3.0")
	equal(t, "again", updateNote(), "v1.3.0")
	equal(t, "asked once a day", *asked, 1)
	version = "v1.3.0"
	equal(t, "updated", updateNote(), "")
	dir, _ := os.UserCacheDir()
	file := filepath.Join(dir, "agent-watch", "latest-release")
	yesterday := time.Now().Add(-25 * time.Hour)
	if err := os.Chtimes(file, yesterday, yesterday); err != nil {
		t.Fatal(err)
	}
	version = "v1.2.0"
	asked = github(t, "") // no answer now: what was known stays, and it isn't asked again at once
	equal(t, "kept", updateNote(), "v1.3.0")
	equal(t, "kept", updateNote(), "v1.3.0")
	equal(t, "asked", *asked, 1)
}

func TestCheckUpdate(t *testing.T) {
	github(t, "v1.3.0")
	for v, want := range map[string]string{"dev": "built from source", "v1.2.0": "v1.3.0 is out, this is v1.2.0", "v1.3.0": "is the latest"} {
		swap(t, &version, v)
		text, err := checkUpdate()
		if err != nil {
			t.Error(err)
		}
		contains(t, text, want)
	}
	github(t, "")
	_, err := checkUpdate()
	contains(t, err.Error(), "can't check for updates", "no release found")
}

func TestHeaderTellsOfAnUpdate(t *testing.T) {
	o := testOptions(nil)
	o.newer = "v1.3.0"
	contains(t, strip(header(80, nil, testNow, false, o, "", false)), "q to quit  ·  v1.3.0 is out")
	lacks(t, strip(header(44, nil, testNow, false, o, "", false)), "v1.3.0")
}
