package terminal

import (
	"fmt"
	"os"
	"testing"

	"github.com/RenTheProgrammer/shellevision/internal/testkit"
)

func TestDrawsImages(t *testing.T) {
	for answer, want := range map[string]bool{"\x1b_Gi=31;OK\x1b\\\x1b[?62;c": true, "\x1b[?1;2c": false} {
		r, w, _ := os.Pipe()
		_, _ = w.WriteString(answer)
		null, _ := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
		testkit.Equal(t, fmt.Sprintf("%q", answer), DrawsImages(int(r.Fd()), null), want)
	}
}
