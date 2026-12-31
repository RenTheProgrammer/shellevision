// Package testkit helps the tests: made-up transcripts and short checks.
package testkit

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/RenTheProgrammer/shellevision/internal/ansi"
	"github.com/RenTheProgrammer/shellevision/internal/clock"
)

// Swap replaces a variable for the length of a test.
func Swap[T any](t *testing.T, at *T, with T) {
	t.Helper()
	was := *at
	*at = with
	t.Cleanup(func() { *at = was })
}

// TestNow is the time at which most tests take place.
const TestNow = 1798000000.0

// At sets the clock.
func At(t *testing.T, when float64) { t.Helper(); Swap(t, &clock.Now, func() float64 { return when }) }

func stamp(when float64) string {
	return time.UnixMicro(int64(when * 1e6)).UTC().Format(time.RFC3339Nano)
}

// Fields is a JSON object.
type Fields = map[string]any

// LineOf is a line of a transcript.
func LineOf(kind string, when float64, content any, more Fields) string {
	line := Fields{"type": kind, "timestamp": stamp(when), "message": Fields{"content": content}}
	for k, v := range more {
		line[k] = v
	}
	data, _ := json.Marshal(line)
	return string(data)
}

// Used is a line in which a tool is used.
func Used(when float64, name string, input Fields) string {
	return LineOf("assistant", when, []any{Fields{"type": "tool_use", "name": name, "input": input}}, nil)
}

// Gave is a line with the result of a tool.
func Gave(when float64, text string) string {
	return LineOf("user", when, []any{Fields{"type": "tool_result", "content": text}}, nil)
}

// Typed is a line with a prompt of the user.
func Typed(when float64, text string) string {
	return LineOf("user", when, text, Fields{"origin": Fields{"kind": "human"}})
}

// Ended is a line that ends a turn.
func Ended(when float64) string {
	data, _ := json.Marshal(Fields{"type": "assistant", "timestamp": stamp(when), "message": Fields{"stop_reason": "end_turn", "content": []any{}}})
	return string(data)
}

// Tools bring an agent into each phase.
var Tools = map[string]func(float64) string{
	"reading":       func(t float64) string { return Used(t, "Read", Fields{"file_path": "/a/b.cs"}) },
	"working":       func(t float64) string { return Used(t, "Skill", Fields{"skill": "x"}) },
	"writing code":  func(t float64) string { return Used(t, "Edit", Fields{"file_path": "/a/b.cs"}) },
	"writing tests": func(t float64) string { return Used(t, "Edit", Fields{"file_path": "/a/FooTests.cs"}) },
	"running tests": func(t float64) string { return Used(t, "Bash", Fields{"command": "dotnet test"}) },
	"checking":      func(t float64) string { return Used(t, "Bash", Fields{"command": "npm run lint"}) },
}

// Strip removes the colours and marks.
func Strip(lines []string) string {
	text := strings.Join(lines, "\n")
	var out strings.Builder
	for len(text) > 0 {
		if e := ansi.Escape(text); e > 0 {
			text = text[e:]
			continue
		}
		out.WriteByte(text[0])
		text = text[1:]
	}
	return out.String()
}

// Captured runs f and returns what it wrote.
func Captured(t *testing.T, to **os.File, f func()) string {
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

// Write makes a file, with its folders.
func Write(t *testing.T, path, text string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// Words puts a space between all values, also between texts.
func Words(values ...any) string { return strings.TrimSpace(fmt.Sprintln(values...)) }

// Equal compares two values.
func Equal[T comparable](t *testing.T, what string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s: got %v, want %v", what, got, want)
	}
}

// Contains looks for parts of a text.
func Contains(t *testing.T, text string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(text, p) {
			t.Errorf("no %q in:\n%s", p, text)
		}
	}
}

// Lacks makes sure that parts are not in a text.
func Lacks(t *testing.T, text string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if strings.Contains(text, p) {
			t.Errorf("%q in:\n%s", p, text)
		}
	}
}

// StrangeLines are none that Claude Code writes, but nothing may stumble over them.
var StrangeLines = []string{``, `null`, `3`, `[]`, `{}`, `{"type":3}`, `{"type":"user","message":"x"}`, `{"type":"user","message":{"content":[3,null,{"type":"text"},{"type":"tool_result","content":[null,{"text":4}]}]}}`,
	`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"TodoWrite","input":{"todos":[3,{"status":4}]}},{"type":"tool_use","name":"Bash","input":[]}]}}`, `{"type":"user","origin":"x","message":{"content":"hi"}}`}
