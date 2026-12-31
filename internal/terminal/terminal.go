// Package terminal asks the terminal for its size and abilities, and reads its keys.
package terminal

import (
	"os"
	"regexp"
	"strconv"
	"time"

	"golang.org/x/sys/unix"
)

// Window is a size in cells and in pixels.
type Window struct{ Rows, Cols, Width, Height int }

// IsTerminal tells whether a file is a terminal.
func IsTerminal(fd int) bool { _, err := unix.IoctlGetTermios(fd, getTermios); return err == nil }

// KeysAtOnce makes the terminal pass on every key as it is pressed, without showing it. nil: it isn't a terminal.
func KeysAtOnce(fd int) (restore func()) {
	old, err := unix.IoctlGetTermios(fd, getTermios)
	if err != nil {
		return nil
	}
	raw := *old
	raw.Lflag &^= unix.ECHO | unix.ICANON
	raw.Cc[unix.VMIN], raw.Cc[unix.VTIME] = 1, 0
	_ = unix.IoctlSetTermios(fd, setTermios, &raw)
	return func() { _ = unix.IoctlSetTermios(fd, setTermios, old) }
}

// Readable waits until there is something to read. A signal ends the wait early.
func Readable(fd int, wait time.Duration) bool {
	fds := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
	n, err := unix.Poll(fds, max(1, int(wait.Milliseconds())))
	return err == nil && n > 0
}

// WindowSize is that of the terminal at fd, in cells and pixels.
func WindowSize(fd int) Window {
	w, err := unix.IoctlGetWinsize(fd, unix.TIOCGWINSZ)
	if err != nil {
		return Window{}
	}
	return Window{int(w.Row), int(w.Col), int(w.Xpixel), int(w.Ypixel)}
}

// PaneSize is the size to draw at.
func PaneSize() (cols, rows int) {
	w := WindowSize(1)
	size := func(env string, measured, otherwise int) int {
		if n, err := strconv.Atoi(os.Getenv(env)); err == nil && n > 0 {
			return n
		}
		if measured > 0 {
			return measured
		}
		return otherwise
	}
	return size("COLUMNS", w.Cols, 80), size("LINES", w.Rows, 40)
}

var attributes = regexp.MustCompile(`\x1b\[\?[\d;]*c`)

// DrawsImages asks the terminal. Every terminal answers the second question, so no answer to the first one means no.
func DrawsImages(in int, out *os.File) bool {
	_, _ = out.WriteString("\x1b_Gi=31,s=1,v=1,a=q,t=d,f=24;AAAA\x1b\\\x1b[c")
	var got []byte
	buf := make([]byte, 1024)
	for end := time.Now().Add(2 * time.Second); time.Now().Before(end) && !attributes.Match(got); {
		if Readable(in, 100*time.Millisecond) {
			n, err := unix.Read(in, buf)
			if n <= 0 && err != unix.EINTR {
				break
			}
			got = append(got, buf[:max(0, n)]...)
		}
	}
	return regexp.MustCompile(`_Gi=31;OK`).Match(got)
}
