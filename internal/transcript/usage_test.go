package transcript

import (
	"testing"

	"github.com/RenTheProgrammer/shellevision/internal/testkit"
)

func TestWindow(t *testing.T) {
	for model, want := range map[string]int{
		"claude-opus-5-6": 1_000_000, "claude-sonnet-5": 1_000_000, "claude-opus-4-6": 1_000_000, "us.anthropic.claude-haiku-5-5": 1_000_000,
		"claude-haiku-4-5-20251001": 200_000, "claude-sonnet-4-20250514": 200_000, "sonnet": 0, "": 0, "another-model-7": 0,
	} {
		testkit.Equal(t, model, window(model), want)
	}
}

func TestUsage(t *testing.T) {
	reply := func(id string, read, output int) string {
		return testkit.LineOf("assistant", testkit.TestNow, []any{}, testkit.Fields{"message": testkit.Fields{"id": id, "model": "claude-opus-5-6", "content": []any{},
			"usage": testkit.Fields{"input_tokens": 4, "cache_read_input_tokens": read, "cache_creation_input_tokens": 96, "output_tokens": output}}})
	}
	a := NewSession("/x/a.jsonl")
	for _, l := range []string{testkit.Typed(testkit.TestNow, "x"), reply("1", 1000, 50), reply("1", 1000, 50), reply("2", 2000, 7), reply("", -96-4, 9)} {
		a.Read([]byte(l))
	}
	testkit.Equal(t, "context of the last reply", a.Context, 2100)
	testkit.Equal(t, "each reply once", a.Written, 57)
	testkit.Equal(t, "window", a.Window, 1_000_000)
	a.Read([]byte(testkit.Typed(testkit.TestNow, "y")))
	testkit.Equal(t, "a new turn", a.Written, 0)
	testkit.Equal(t, "in the same context", a.Context, 2100)
}
