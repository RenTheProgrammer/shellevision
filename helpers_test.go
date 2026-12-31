package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// swap replaces a variable for the length of a test.
func swap[T any](t *testing.T, at *T, with T) {
	t.Helper()
	was := *at
	*at = with
	t.Cleanup(func() { *at = was })
}

const testNow = 1798000000.0

func at(t *testing.T, when float64) { t.Helper(); swap(t, &now, func() float64 { return when }) }

func stamp(when float64) string {
	return time.UnixMicro(int64(when * 1e6)).UTC().Format(time.RFC3339Nano)
}

type fields = map[string]any

func lineOf(kind string, when float64, content any, more fields) string {
	line := fields{"type": kind, "timestamp": stamp(when), "message": fields{"content": content}}
	for k, v := range more {
		line[k] = v
	}
	data, _ := json.Marshal(line)
	return string(data)
}

func used(when float64, name string, input fields) string {
	return lineOf("assistant", when, []any{fields{"type": "tool_use", "name": name, "input": input}}, nil)
}
func gave(when float64, text string) string {
	return lineOf("user", when, []any{fields{"type": "tool_result", "content": text}}, nil)
}
func typed(when float64, text string) string {
	return lineOf("user", when, text, fields{"origin": fields{"kind": "human"}})
}
func ended(when float64) string {
	data, _ := json.Marshal(fields{"type": "assistant", "timestamp": stamp(when), "message": fields{"stop_reason": "end_turn", "content": []any{}}})
	return string(data)
}

// tools bring an agent into each phase.
var tools = map[string]func(float64) string{
	"reading":       func(t float64) string { return used(t, "Read", fields{"file_path": "/a/b.cs"}) },
	"working":       func(t float64) string { return used(t, "Skill", fields{"skill": "x"}) },
	"writing code":  func(t float64) string { return used(t, "Edit", fields{"file_path": "/a/b.cs"}) },
	"writing tests": func(t float64) string { return used(t, "Edit", fields{"file_path": "/a/FooTests.cs"}) },
	"running tests": func(t float64) string { return used(t, "Bash", fields{"command": "dotnet test"}) },
	"checking":      func(t float64) string { return used(t, "Bash", fields{"command": "npm run lint"}) },
}

// worker is a subagent that started 754 seconds before its last action, which was age seconds ago.
func worker(name, phase string, age float64) *Agent {
	a := newAgent("/x/projects/-p/abc/subagents/agent-" + name + ".jsonl")
	a.kindName, a.titleName = "backend-developer", name
	return feed(a, lineOf("user", testNow-age-754, "x\n## Goal\nDo it", nil), tools[phase](testNow-age))
}

func feed(a *Agent, lines ...string) *Agent {
	for _, l := range lines {
		a.read([]byte(l))
	}
	return a
}

func mainSession(state string, lines ...string) *Agent {
	a := newSession("/x/projects/-p/abc.jsonl")
	a.state = state
	return feed(a, lines...)
}

func pixels() *Sprites {
	s := newSprites()
	s.cellW, s.cellH = 10, 20
	return s
}

func testOptions(s *Sprites) *Options {
	o := defaults()
	o.rareRate, o.sprites = 0, s
	return &o
}

// strip removes the colours and marks.
func strip(lines []string) string {
	text := strings.Join(lines, "\n")
	var out strings.Builder
	for len(text) > 0 {
		if e := escape(text); e > 0 {
			text = text[e:]
			continue
		}
		out.WriteByte(text[0])
		text = text[1:]
	}
	return out.String()
}

// captured runs f and returns what it wrote.
func captured(t *testing.T, to **os.File, f func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	was := *to
	*to = w
	f()
	*to = was
	_ = w.Close()
	data, _ := io.ReadAll(r)
	return string(data)
}

func write(t *testing.T, path, text string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// words puts a space between all values, also between texts.
func words(values ...any) string { return strings.TrimSpace(fmt.Sprintln(values...)) }

func equal[T comparable](t *testing.T, what string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s: got %v, want %v", what, got, want)
	}
}

func contains(t *testing.T, text string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(text, p) {
			t.Errorf("no %q in:\n%s", p, text)
		}
	}
}

func lacks(t *testing.T, text string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if strings.Contains(text, p) {
			t.Errorf("%q in:\n%s", p, text)
		}
	}
}
