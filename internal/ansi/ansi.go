// Package ansi writes coloured text for the terminal, and measures and cuts it.
package ansi

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/RenTheProgrammer/shellevision/internal/kit"
)

// RGB is a colour, each part from 0 to 255.
type RGB [3]int

const (
	Reset = "\x1b[0m"
	Bold  = "\x1b[1m"
	Ital  = "\x1b[3m"
)

var (
	Ink    = RGB{230, 228, 220}
	Muted  = RGB{140, 138, 130}
	Faint  = RGB{80, 79, 75}
	Edge   = RGB{62, 61, 58}
	Green  = RGB{76, 195, 138}
	Amber  = RGB{245, 183, 0}
	Red    = RGB{235, 95, 85}
	Black  = RGB{0, 0, 0}
	Orange = RGB{217, 119, 87}
)

// Foreground starts text in a colour.
func Foreground(c RGB) string { return colourCode("\x1b[38;2;", c) }

// Background starts a coloured background.
func Background(c RGB) string { return colourCode("\x1b[48;2;", c) }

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

// Lerp mixes two colours: t = 0 gives a, 1 gives b.
func Lerp(a, b RGB, t float64) RGB {
	var c RGB
	for i := range c {
		c[i] = int(float64(a[i]) + float64(b[i]-a[i])*t)
	}
	return c
}

// Hsl takes the hue in degrees.
func Hsl(hue, saturation, lightness float64) RGB {
	h := kit.FloatMod(hue, 360) / 360
	b := lightness + saturation - lightness*saturation
	if lightness <= 0.5 {
		b = lightness * (1 + saturation)
	}
	a := 2*lightness - b
	third := 1.0 / 3.0
	var c RGB
	for i, x := range [3]float64{h + third, h, h - third} {
		x = kit.FloatMod(x, 1)
		v := a
		switch {
		case x < 1.0/6.0:
			v = a + (b-a)*x*6
		case x < 0.5:
			v = b
		case x < 2.0/3.0:
			v = a + (b-a)*(2.0/3.0-x)*6
		}
		c[i] = kit.Round(v * 255)
	}
	return c
}

// Length is the number of characters.
func Length(s string) int { return utf8.RuneCountInString(s) }

// Escape is the length of what takes no room at the start of s: a colour, or the place of an image. 0: neither.
func Escape(s string) int {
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

// VisibleLen is the number of visible characters.
func VisibleLen(s string) int {
	n := 0
	for len(s) > 0 {
		if e := Escape(s); e > 0 {
			s = s[e:]
			continue
		}
		_, size := utf8.DecodeRuneInString(s)
		s = s[size:]
		n++
	}
	return n
}

// Head is the first n characters.
func Head(s string, n int) string {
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

// Trunc puts a plain text on one line of at most n characters.
func Trunc(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if Length(s) <= n {
		return s
	}
	return Head(s, n-1) + "…"
}

// Clip cuts a coloured text to n visible characters.
func Clip(s string, n int) string {
	if VisibleLen(s) <= n {
		return s
	}
	var out strings.Builder
	left := max(0, n-1)
	for len(s) > 0 {
		if e := Escape(s); e > 0 {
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
	return out.String() + Reset
}

// Spaces is n spaces, or none.
func Spaces(n int) string { return strings.Repeat(" ", max(0, n)) }

// Wrap breaks a text into at most maxLines lines.
func Wrap(text string, width, maxLines int) []string {
	var out []string
	cur := ""
	for _, w := range strings.Fields(text) {
		if Length(cur)+Length(w)+kit.Btoi(cur != "") > width {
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
	if len(out) == maxLines && Length(strings.Join(out, " ")) < Length(text) {
		out[len(out)-1] = Trunc(out[len(out)-1]+" …", width)
	}
	return out
}

// Ago writes a duration.
func Ago(seconds float64) string {
	s := max(0, int(seconds))
	switch {
	case s < 60:
		return fmt.Sprintf("%ds", s)
	case s < 3600:
		return fmt.Sprintf("%dm %02ds", s/60, s%60)
	}
	return fmt.Sprintf("%dh %02dm", s/3600, s%3600/60)
}
