// Package kit holds small helpers that several packages need.
package kit

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// Among tells whether s is one of the list.
func Among(s string, list ...string) bool { return slices.Contains(list, s) }

// Atoi reads a number; anything else is 0.
func Atoi(s string) int { n, _ := strconv.Atoi(s); return n }

// Getwd is the current directory.
func Getwd() string { dir, _ := os.Getwd(); return dir }

// Failure is a message for the user; the program ends with it.
type Failure string

// Error makes it an error.
func (f Failure) Error() string { return string(f) }

// Round takes halves to the even number.
func Round(x float64) int { return int(math.RoundToEven(x)) }

// FloorDiv and Mod round down, also below zero.
func FloorDiv(a, b int) int {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

// Mod is the remainder that belongs to FloorDiv, so never below zero for a positive b.
func Mod(a, b int) int { return a - FloorDiv(a, b)*b }

// FloatMod is Mod for fractions.
func FloatMod(a, b float64) float64 {
	m := math.Mod(a, b)
	if m < 0 {
		m += b
	}
	return m
}

// Btoi is 1 for true and 0 for false.
func Btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// Digest is a number that depends only on the parts, so that everything derived from it stays the same.
func Digest(parts ...string) uint64 {
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return binary.BigEndian.Uint64(sum[:8])
}

// Pick chooses one of the options, always the same one for the same parts.
func Pick[T any](options []T, parts ...string) T {
	return options[Digest(parts...)%uint64(len(options))]
}

// Cache remembers a function's results, up to a limit.
type Cache[K comparable, V any] struct {
	sync.Mutex
	limit int
	m     map[K]V
}

// NewCache makes a cache that is emptied when it holds limit results.
func NewCache[K comparable, V any](limit int) *Cache[K, V] {
	return &Cache[K, V]{limit: limit, m: map[K]V{}}
}

// Get gives the result for a key, made on the first request.
func (c *Cache[K, V]) Get(key K, work func() V) V {
	c.Lock()
	defer c.Unlock()
	v, ok := c.m[key]
	if !ok {
		if len(c.m) >= c.limit {
			clear(c.m)
		}
		v = work()
		c.m[key] = v
	}
	return v
}
