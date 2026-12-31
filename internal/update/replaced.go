package update

import (
	"crypto/sha256"
	"io"
	"os"
	"time"
)

// Program notices when the file of the running program is replaced, by an update or a new build.
type Program struct {
	path     string
	sum      [sha256.Size]byte // of the file at the start
	size     int64
	modified time.Time // when the file was last looked into
	pending  bool      // the file has changed since, but may still be being written
	replaced bool
}

// Running is the program as it is now, to be asked at the start. Without a file to watch it never says it was replaced.
func Running() *Program {
	path, err := os.Executable()
	if err != nil {
		return &Program{}
	}
	return watch(path)
}

func watch(path string) *Program {
	p := &Program{path: path}
	info, err := os.Stat(path)
	if err != nil {
		return &Program{}
	}
	p.size, p.modified = info.Size(), info.ModTime()
	if p.sum, err = checksum(path); err != nil {
		return &Program{}
	}
	return p
}

// Replaced says whether the file now holds another program. A change counts once the file is the same in two calls, so
// that a half-written one doesn't; a file that is gone or can't be read changes nothing.
func (p *Program) Replaced() bool {
	if p.path == "" {
		return false
	}
	info, err := os.Stat(p.path)
	if err != nil {
		return p.replaced
	}
	if info.Size() != p.size || !info.ModTime().Equal(p.modified) {
		p.size, p.modified, p.pending = info.Size(), info.ModTime(), true
		return p.replaced
	}
	if p.pending {
		if sum, err := checksum(p.path); err == nil {
			p.replaced, p.pending = sum != p.sum, false
		}
	}
	return p.replaced
}

func checksum(path string) (sum [sha256.Size]byte, err error) {
	f, err := os.Open(path)
	if err != nil {
		return sum, err
	}
	defer f.Close()
	h := sha256.New()
	if _, err = io.Copy(h, f); err == nil {
		h.Sum(sum[:0])
	}
	return sum, err
}
