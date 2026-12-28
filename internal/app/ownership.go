package app

import (
	"os"

	"github.com/aki-colt/lightstack/internal/paths"
)

// Use a persistent sibling file. On macOS a flock on SQLite itself can
// conflict with the driver's byte-range locks. Never unlink a held lock.
func openOwner(state string) (*os.File, error) {
	path := state + ".owner"
	if info, err := os.Lstat(path); err == nil && !info.Mode().IsRegular() {
		return nil, paths.ErrPrivate
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	a, e := f.Stat()
	b, err := os.Lstat(path)
	if e != nil || err != nil || !a.Mode().IsRegular() || !os.SameFile(a, b) {
		f.Close()
		return nil, paths.ErrPrivate
	}
	return f, nil
}
