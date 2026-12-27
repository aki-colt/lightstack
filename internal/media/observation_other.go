//go:build !darwin && !linux

package media

import (
	"io/fs"
	"os"
)

func identity(os.FileInfo) string { return "" }
func observe(root *os.Root, name string, info os.FileInfo) (observation, error) {
	f, e := root.Open(name)
	if e != nil {
		return observation{}, e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || !os.SameFile(info, st) {
		return observation{}, fs.ErrInvalid
	}
	return observation{info: st, changed: changeTime(f, st)}, nil
}
