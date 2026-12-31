package terminal

import (
	"strings"
	"testing"

	"github.com/RenTheProgrammer/shellevision/internal/testkit"
)

func TestKeys(t *testing.T) {
	for typed, want := range map[string]string{
		"q": "q", "\x1b": "esc", "\x1b[A\x1b[B": "up down", "\x1bOC": "right", "\r": "enter", "\x1b[5~a": "a", "\x1b[1;5A": "", "\x1b\x1b": "esc esc", "\x1bx": "", "": "", "jj": "j j",
	} {
		testkit.Equal(t, typed, strings.Join(Keys([]byte(typed)), " "), want)
	}
}
