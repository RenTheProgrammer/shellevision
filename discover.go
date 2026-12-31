package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
)

var (
	home, _  = os.UserHomeDir()
	projects = filepath.Join(home, ".claude", "projects")
	sessions = filepath.Join(home, ".claude", "sessions") // one small file per running session; internal to Claude Code, so it may change
)

func getwd() string { dir, _ := os.Getwd(); return dir }

func isDir(path string) bool { info, err := os.Stat(path); return err == nil && info.IsDir() }

func modified(path string) float64 {
	info, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return float64(info.ModTime().UnixMicro()) / 1e6
}

var notPlain = regexp.MustCompile(`[^A-Za-z0-9]`)

// slugs are the names Claude Code may have given the project directory of a path: every character that isn't a letter
// or a digit becomes "-" (older versions replaced only "/").
func slugs(path string) []string {
	return slices.Compact([]string{notPlain.ReplaceAllString(path, "-"), strings.ReplaceAll(path, "/", "-")})
}

// projectDirs is the project directory of a path, or with all, every one.
func projectDirs(all bool, path string) []string {
	if all {
		dirs, _ := filepath.Glob(filepath.Join(projects, "*"))
		return dirs
	}
	// a worktree's sessions belong to the main project: try the path, then its parents
	for p := path; p != "" && p != "/" && p != "."; p = filepath.Dir(p) {
		for _, s := range slugs(p) {
			if dir := filepath.Join(projects, s); isDir(dir) {
				return []string{dir}
			}
		}
	}
	return []string{filepath.Join(projects, slugs(path)[0])}
}

// discover brings agents, by transcript, up to date with what is on disk.
func discover(agents map[string]*Agent, dirs []string, hours float64) {
	cutoff := now() - hours*3600
	for _, d := range dirs {
		paths, _ := filepath.Glob(filepath.Join(d, "*", "subagents", "agent-*.jsonl"))
		for _, p := range paths {
			if agents[p] == nil && modified(p) >= cutoff {
				agents[p] = newAgent(p)
			}
		}
	}
	for p := range agents {
		if _, err := os.Stat(p); err != nil {
			delete(agents, p)
		}
	}
}

type sessionFile struct {
	PID       int
	SessionID string
	Status    string
	ProcStart any
}

// alive tells whether the process of a session file still runs, and isn't another one with its number.
func (s sessionFile) alive() bool {
	stat, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", s.PID))
	if err == nil {
		fields := strings.Fields(string(stat[strings.LastIndexByte(string(stat), ')')+1:]))
		return s.ProcStart == nil || len(fields) > 19 && fmt.Sprint(s.ProcStart) == fields[19]
	}
	if isDir("/proc/self") {
		return false
	}
	return !errors.Is(syscall.Kill(s.PID, 0), syscall.ESRCH) // no /proc, as on a Mac
}

// liveSessions are the Claude Code sessions that run now. known: whether it keeps such files at all.
func liveSessions() (live []sessionFile, known bool) {
	paths, _ := filepath.Glob(filepath.Join(sessions, "*.json"))
	for _, path := range paths {
		var s sessionFile
		data, err := os.ReadFile(path)
		if err != nil || json.Unmarshal(data, &s) != nil || s.SessionID == "" || s.PID == 0 {
			continue
		}
		known = true
		if s.alive() {
			live = append(live, s)
		}
	}
	return live, known
}

// findSessions brings found, by transcript, up to date: the session of the followed process, else all in these
// projects. Without session files: the project's latest transcript, while it is fresh.
func findSessions(found map[string]*Agent, dirs []string, pid int) {
	want := map[string]string{}
	if live, known := liveSessions(); !known {
		latest := ""
		for _, d := range dirs {
			paths, _ := filepath.Glob(filepath.Join(d, "*.jsonl"))
			for _, p := range paths {
				if latest == "" || modified(p) > modified(latest) {
					latest = p
				}
			}
		}
		if latest != "" && now()-modified(latest) < 1800 {
			want[latest] = ""
		}
	} else {
		follows := pid != 0 && slices.ContainsFunc(live, func(s sessionFile) bool { return s.PID == pid })
		for _, s := range live {
			if follows && s.PID != pid || strings.ContainsAny(s.SessionID, `/*?[\`) {
				continue
			}
			paths, _ := filepath.Glob(filepath.Join(projects, "*", s.SessionID+".jsonl"))
			for _, path := range paths {
				if follows || slices.Contains(dirs, filepath.Dir(path)) {
					want[path] = ""
					if slices.Contains([]string{"busy", "idle", "waiting"}, s.Status) {
						want[path] = s.Status
					}
				}
			}
		}
	}
	for path := range found {
		if _, ok := want[path]; !ok {
			delete(found, path)
		}
	}
	for path, state := range want {
		if found[path] == nil {
			found[path] = newSession(path)
		}
		found[path].state = state
	}
	updateAll(found)
}

// updateAll reads what is new in every transcript, several at a time.
func updateAll(agents map[string]*Agent) {
	var wait sync.WaitGroup
	free := make(chan struct{}, runtime.NumCPU())
	for _, a := range agents {
		free <- struct{}{}
		wait.Go(func() {
			a.update()
			<-free
		})
	}
	wait.Wait()
}

// byPath lists agents in a fixed order.
func byPath(agents map[string]*Agent) []*Agent {
	list := make([]*Agent, 0, len(agents))
	for _, a := range agents {
		list = append(list, a)
	}
	slices.SortFunc(list, func(a, b *Agent) int { return strings.Compare(a.path, b.path) })
	return list
}
