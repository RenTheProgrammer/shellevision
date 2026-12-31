// Package clock tells the time, which tests can set.
package clock

import (
	"os"
	"time"
)

// Now is the time in seconds; tests replace it.
var Now = func() float64 { return float64(time.Now().UnixMicro()) / 1e6 }

// Modified is when a file was last changed, or 0.
func Modified(path string) float64 {
	info, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return float64(info.ModTime().UnixMicro()) / 1e6
}
