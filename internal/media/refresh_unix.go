//go:build darwin || linux

package media

import (
	"os"
	"syscall"
)

func multipleLinks(st os.FileInfo) bool { return st.Sys().(*syscall.Stat_t).Nlink > 1 }

func SameVolume(a, b os.FileInfo) bool {
	return a.Sys().(*syscall.Stat_t).Dev == b.Sys().(*syscall.Stat_t).Dev
}
