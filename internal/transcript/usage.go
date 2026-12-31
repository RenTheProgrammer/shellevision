package transcript

import (
	"regexp"

	"github.com/RenTheProgrammer/shellevision/internal/kit"
)

// usage is what one reply cost, in tokens.
type usage struct {
	Input      int `json:"input_tokens"`
	CacheRead  int `json:"cache_read_input_tokens"`
	CacheWrite int `json:"cache_creation_input_tokens"`
	Output     int `json:"output_tokens"`
}

// count takes in the usage of a reply. A reply has a line for each of its blocks, all with the same usage.
func (a *Agent) count(id, model string, u usage) {
	context := u.Input + u.CacheRead + u.CacheWrite
	if context == 0 || id != "" && id == a.counted { // Claude Code's own messages use nothing
		return
	}
	a.counted = id
	a.Context, a.Window = context, window(model)
	a.Written += u.Output
}

var modelVersion = regexp.MustCompile(`claude-[a-z]+-(\d+)(?:-(\d{1,2}))?(?:\D|\z)`)

// window is the size of a model's context window in tokens, or 0 if it isn't known.
func window(model string) int {
	m := modelVersion.FindStringSubmatch(model)
	if m == nil {
		return 0
	}
	if major, minor := kit.Atoi(m[1]), kit.Atoi(m[2]); major > 4 || major == 4 && minor >= 6 {
		return 1_000_000
	}
	return 200_000
}
