// Package notify tells the user what they would otherwise have to watch the pane for: Claude needs an answer, an agent is
// stuck, or agents are done.
package notify

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/RenTheProgrammer/shellevision/internal/transcript"
)

const (
	longTurn = 60 // seconds: after a shorter turn, the user is probably still looking
	settled  = 3  // seconds before a change counts, because a session may go on at once, and agents finish together
)

// Message is one notification.
type Message struct{ Title, Text string }

type state struct {
	stuck, done bool
	waiting     float64 // since when; 0: it isn't
	told        bool    // of this wait
}

// Watcher finds what is new.
type Watcher struct {
	kinds    []string
	known    map[string]*state
	finished []string // not told yet
	last     float64  // when the last one finished
}

// NewWatcher tells of these kinds, out of config.NotifyKinds.
func NewWatcher(kinds []string) *Watcher { return &Watcher{kinds: kinds, known: map[string]*state{}} }

// News compares the agents with the last time. What was so when it first saw an agent is no news.
func (w *Watcher) News(agents, sessions []*transcript.Agent, now float64) (news []Message) {
	tell := func(kind, title, text string) {
		if slices.Contains(w.kinds, kind) {
			news = append(news, Message{title, text})
		}
	}
	for _, a := range slices.Concat(sessions, agents) {
		s, seen := w.known[a.ID]
		if !seen {
			s = &state{}
			w.known[a.ID] = s
		}
		status, stuck := a.Status(now), a.Stuck != 0
		if seen && stuck && !s.stuck && status == "running" {
			tell("stuck", a.Title()+" is stuck", "It keeps failing: "+a.Action())
		}
		s.stuck = stuck
		if done := status == "done"; done != s.done {
			if s.done = done; done && seen {
				w.finished, w.last = append(w.finished, a.Title()), now
			}
		}
		if status != "waiting" {
			s.waiting, s.told = 0, false
			continue
		}
		if s.waiting == 0 {
			s.waiting, s.told = now, !seen
		}
		if s.told || now-s.waiting < settled {
			continue
		}
		s.told = true
		if a.NeedsAnswer() {
			tell("waiting", "Claude needs your answer", a.Title())
		} else if a.LastSeen-a.Started >= longTurn {
			tell("waiting", "Claude is done and waits for you", a.Title())
		}
	}
	if len(w.finished) > 0 && now-w.last >= settled {
		title := w.finished[0] + " is done"
		text := ""
		if n := len(w.finished); n > 1 {
			title, text = fmt.Sprintf("%d agents are done", n), strings.Join(w.finished, ", ")
		}
		tell("done", title, text)
		w.finished = nil
	}
	return news
}

// clean keeps a text from being taken for a command by the terminal.
func clean(s string) string {
	s = strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) || r == ' ' {
			return r
		}
		return ' '
	}, s)), " ")
	if r := []rune(s); len(r) > 200 {
		s = string(r[:199]) + "…"
	}
	return s
}

// Send shows a message. In kitty the terminal does it, and only when the pane can't be seen; elsewhere the desktop.
func Send(out io.Writer, m Message, inKitty bool) {
	m = Message{clean(m.Title), clean(m.Text)}
	switch name, args := desktop(m); {
	case inKitty:
		_, _ = io.WriteString(out, kitty(m, time.Now().UnixNano()))
	case name != "":
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = exec.CommandContext(ctx, name, args...).Run()
		}()
	case os.Getenv("TMUX") == "":
		_, _ = io.WriteString(out, "\x1b]9;"+strings.TrimSuffix(m.Title+": "+m.Text, ": ")+"\x1b\\") // many terminals know this one
	}
}

func kitty(m Message, id int64) string {
	part := func(kind, text string, last int) string {
		return fmt.Sprintf("\x1b]99;i=shellevision-%d:d=%d:o=invisible:e=1:p=%s;%s\x1b\\", id, last, kind, base64.StdEncoding.EncodeToString([]byte(text)))
	}
	if m.Text == "" {
		return part("title", m.Title, 1)
	}
	return part("title", m.Title, 0) + part("body", m.Text, 1)
}

// desktop is the program that shows a message on this computer, or "".
func desktop(m Message) (string, []string) {
	if runtime.GOOS == "darwin" {
		return "osascript", []string{"-e", "on run argv", "-e", "display notification (item 2 of argv) with title (item 1 of argv)", "-e", "end run", m.Title, m.Text}
	}
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return "", nil
	}
	path, err := exec.LookPath("notify-send")
	if err != nil {
		return "", nil
	}
	return path, []string{"--app-name=shellevision", "--", m.Title, m.Text}
}
