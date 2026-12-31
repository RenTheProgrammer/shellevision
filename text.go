package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"
)

// RGB is a colour, each part from 0 to 255.
type RGB [3]int

const (
	reset = "\x1b[0m"
	bold  = "\x1b[1m"
	ital  = "\x1b[3m"
)

var (
	ink    = RGB{230, 228, 220}
	muted  = RGB{140, 138, 130}
	faint  = RGB{80, 79, 75}
	edgeC  = RGB{62, 61, 58}
	green  = RGB{76, 195, 138}
	amber  = RGB{245, 183, 0}
	red    = RGB{235, 95, 85}
	black  = RGB{0, 0, 0}
	orange = RGB{217, 119, 87}
)

func fg(c RGB) string { return colourCode("\x1b[38;2;", c) }
func bg(c RGB) string { return colourCode("\x1b[48;2;", c) }

// colourCode is written out by hand, because every frame has thousands.
func colourCode(start string, c RGB) string {
	b := append(make([]byte, 0, 24), start...)
	for i, v := range c {
		if i > 0 {
			b = append(b, ';')
		}
		b = strconv.AppendInt(b, int64(v), 10)
	}
	return string(append(b, 'm'))
}

func lerp(a, b RGB, t float64) RGB {
	var c RGB
	for i := range c {
		c[i] = int(float64(a[i]) + float64(b[i]-a[i])*t)
	}
	return c
}

// hsl takes the hue in degrees.
func hsl(hue, saturation, lightness float64) RGB {
	h := pmod(hue, 360) / 360
	b := lightness + saturation - lightness*saturation
	if lightness <= 0.5 {
		b = lightness * (1 + saturation)
	}
	a := 2*lightness - b
	third := 1.0 / 3.0
	var c RGB
	for i, x := range [3]float64{h + third, h, h - third} {
		x = pmod(x, 1)
		v := a
		switch {
		case x < 1.0/6.0:
			v = a + (b-a)*x*6
		case x < 0.5:
			v = b
		case x < 2.0/3.0:
			v = a + (b-a)*(2.0/3.0-x)*6
		}
		c[i] = round(v * 255)
	}
	return c
}

// round takes halves to the even number.
func round(x float64) int { return int(math.RoundToEven(x)) }

// fdiv and mod round down, also below zero.
func fdiv(a, b int) int {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}
func mod(a, b int) int { return a - fdiv(a, b)*b }

func pmod(a, b float64) float64 {
	m := math.Mod(a, b)
	if m < 0 {
		m += b
	}
	return m
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// digest is a number that depends only on the parts, so that everything derived from it stays the same.
func digest(parts ...string) uint64 {
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return binary.BigEndian.Uint64(sum[:8])
}

func pick[T any](options []T, parts ...string) T {
	return options[digest(parts...)%uint64(len(options))]
}

// cache remembers a function's results, up to a limit.
type cache[K comparable, V any] struct {
	sync.Mutex
	limit int
	m     map[K]V
}

func newCache[K comparable, V any](limit int) *cache[K, V] {
	return &cache[K, V]{limit: limit, m: map[K]V{}}
}

func (c *cache[K, V]) get(key K, make func() V) V {
	c.Lock()
	defer c.Unlock()
	v, ok := c.m[key]
	if !ok {
		if len(c.m) >= c.limit {
			clear(c.m)
		}
		v = make()
		c.m[key] = v
	}
	return v
}

func length(s string) int { return utf8.RuneCountInString(s) }

// escape is the length of what takes no room at the start of s: a colour, or the place of an image. 0: neither.
func escape(s string) int {
	if len(s) < 3 || s[0] != '\x1b' {
		return 0
	}
	if s[1] == '[' {
		i := 2
		for i < len(s) && (s[i] >= '0' && s[i] <= '9' || s[i] == ';') {
			i++
		}
		if i < len(s) && s[i] == 'm' {
			return i + 1
		}
	} else if s[1] == '_' && s[2] == 'G' {
		if i := strings.IndexByte(s[3:], '\x1b'); i >= 0 && 3+i+1 < len(s) && s[3+i+1] == '\\' {
			return 3 + i + 2
		}
	}
	return 0
}

// visLen is the number of visible characters.
func visLen(s string) int {
	n := 0
	for len(s) > 0 {
		if e := escape(s); e > 0 {
			s = s[e:]
			continue
		}
		_, size := utf8.DecodeRuneInString(s)
		s = s[size:]
		n++
	}
	return n
}

func head(s string, n int) string {
	if n <= 0 {
		return ""
	}
	for i := range s {
		if n == 0 {
			return s[:i]
		}
		n--
	}
	return s
}

// trunc puts a plain text on one line of at most n characters.
func trunc(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if length(s) <= n {
		return s
	}
	return head(s, n-1) + "…"
}

// clip cuts a coloured text to n visible characters.
func clip(s string, n int) string {
	if visLen(s) <= n {
		return s
	}
	var out strings.Builder
	left := max(0, n-1)
	for len(s) > 0 {
		if e := escape(s); e > 0 {
			out.WriteString(s[:e])
			s = s[e:]
			continue
		}
		_, size := utf8.DecodeRuneInString(s)
		if left > 0 {
			out.WriteString(s[:size])
			left--
		}
		s = s[size:]
	}
	if n > 0 {
		out.WriteString("…")
	}
	return out.String() + reset
}

func spaces(n int) string { return strings.Repeat(" ", max(0, n)) }

func wrap(text string, width, maxLines int) []string {
	var out []string
	cur := ""
	for _, w := range strings.Fields(text) {
		if length(cur)+length(w)+b2i(cur != "") > width {
			out = append(out, cur)
			cur = w
			if len(out) == maxLines {
				break
			}
		} else if cur != "" {
			cur += " " + w
		} else {
			cur = w
		}
	}
	if len(out) < maxLines && cur != "" {
		out = append(out, cur)
	}
	if len(out) == maxLines && length(strings.Join(out, " ")) < length(text) {
		out[len(out)-1] = trunc(out[len(out)-1]+" …", width)
	}
	return out
}

// ago writes a duration.
func ago(seconds float64) string {
	s := max(0, int(seconds))
	switch {
	case s < 60:
		return fmt.Sprintf("%ds", s)
	case s < 3600:
		return fmt.Sprintf("%dm %02ds", s/60, s%60)
	}
	return fmt.Sprintf("%dh %02dm", s/3600, s%3600/60)
}
