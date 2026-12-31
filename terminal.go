package main

import (
	"os"
	"regexp"
	"strconv"
	"time"

	"golang.org/x/sys/unix"
)

func isTerminal(fd int) bool { _, err := unix.IoctlGetTermios(fd, getTermios); return err == nil }

// keysAtOnce makes the terminal pass on every key as it is pressed, without showing it. nil: it isn't a terminal.
func keysAtOnce(fd int) (restore func()) {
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

// readable waits until there is something to read. A signal ends the wait early.
func readable(fd int, wait time.Duration) bool {
	fds := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
	n, err := unix.Poll(fds, max(1, int(wait.Milliseconds())))
	return err == nil && n > 0
}

// windowSize is that of the terminal at fd, in cells and pixels.
func windowSize(fd int) window {
	w, err := unix.IoctlGetWinsize(fd, unix.TIOCGWINSZ)
	if err != nil {
		return window{}
	}
	return window{int(w.Row), int(w.Col), int(w.Xpixel), int(w.Ypixel)}
}

// paneSize is the size to draw at.
func paneSize() (cols, rows int) {
	w := windowSize(1)
	size := func(env string, real, otherwise int) int {
		if n, err := strconv.Atoi(os.Getenv(env)); err == nil && n > 0 {
			return n
		}
		if real > 0 {
			return real
		}
		return otherwise
	}
	return size("COLUMNS", w.cols, 80), size("LINES", w.rows, 40)
}

var attributes = regexp.MustCompile(`\x1b\[\?[\d;]*c`)

// drawsImages asks the terminal. Every terminal answers the second question, so no answer to the first one means no.
func drawsImages(in int, out *os.File) bool {
	_, _ = out.WriteString("\x1b_Gi=31,s=1,v=1,a=q,t=d,f=24;AAAA\x1b\\\x1b[c")
	var got []byte
	buf := make([]byte, 1024)
	for end := time.Now().Add(2 * time.Second); time.Now().Before(end) && !attributes.Match(got); {
		if readable(in, 100*time.Millisecond) {
			n, err := unix.Read(in, buf)
			if n <= 0 && err != unix.EINTR {
				break
			}
			got = append(got, buf[:max(0, n)]...)
		}
	}
	return regexp.MustCompile(`_Gi=31;OK`).Match(got)
}
