package update

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/RenTheProgrammer/shellevision/internal/testkit"
)

func TestReplaced(t *testing.T) {
	file := filepath.Join(t.TempDir(), "shellevision")
	put := func(text string) { // as install.sh does it
		if err := os.WriteFile(file+".new", []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(file+".new", file); err != nil {
			t.Fatal(err)
		}
	}
	put("one")
	p := watch(file)
	testkit.Equal(t, "unchanged", p.Replaced(), false)
	put("another")
	testkit.Equal(t, "maybe still being written", p.Replaced(), false)
	testkit.Equal(t, "replaced", p.Replaced(), true)
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	testkit.Equal(t, "gone, during the next build", p.Replaced(), true)
	put("one")
	p.Replaced()
	testkit.Equal(t, "the same program again", p.Replaced(), false)
	testkit.Equal(t, "no file", watch(file+".none").Replaced(), false)
}
