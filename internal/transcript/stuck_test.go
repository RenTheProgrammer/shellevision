package transcript

import (
	"testing"

	"github.com/RenTheProgrammer/shellevision/internal/testkit"
)

func TestStuck(t *testing.T) {
	const no, yes = false, true
	type step struct {
		command string
		works   bool
		stuck   bool
	}
	refused := "The user doesn't want to proceed with this tool use."
	for name, steps := range map[string][]step{
		"the same again":            {{"make", no, no}, {"ls", yes, no}, {"make", no, yes}, {"ls", yes, yes}, {"make", yes, no}},
		"spaces don't matter":       {{"make  x", no, no}, {"make x", no, yes}},
		"three in a row":            {{"a", no, no}, {"b", no, no}, {"c", no, yes}, {"d", yes, yes}},
		"found another way":         {{"a", no, no}, {"a", no, yes}, {"b", yes, yes}, {"c", yes, yes}, {"d", yes, yes}, {"e", yes, yes}, {"f", yes, no}},
		"a success in between":      {{"a", no, no}, {"a", yes, no}, {"a", no, no}, {"b", no, no}, {"c", yes, no}, {"d", no, no}},
		"what the user turned down": {{"refused", no, no}, {"refused", no, no}, {"refused", no, no}},
	} {
		a := New("/x/agent-a.jsonl")
		a.Read([]byte(testkit.LineOf("user", 100, "go", nil)))
		for i, s := range steps {
			at, id := 101+float64(i), string(rune('A'+i))
			said := "Exit code 1"
			if s.command == "refused" {
				said = refused
			}
			a.Read([]byte(testkit.LineOf("assistant", at, []any{testkit.Fields{"type": "tool_use", "id": id, "name": "Bash", "input": testkit.Fields{"command": s.command}}}, nil)))
			a.Read([]byte(testkit.LineOf("user", at, []any{testkit.Fields{"type": "tool_result", "tool_use_id": id, "is_error": !s.works, "content": said}}, nil)))
			testkit.Equal(t, name+", "+s.command, a.Stuck != 0, s.stuck)
			if s.stuck && !s.works {
				testkit.Equal(t, name+", since", a.Stuck, at)
			}
		}
	}
}
