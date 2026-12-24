//go:build !windows

package app

import (
	"fmt"
	"os"
	"syscall"
)

func directoryID(f *os.File, info os.FileInfo) (string, error) {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return "", os.ErrInvalid
	}
	return fmt.Sprintf("%x-%x", st.Dev, st.Ino), nil
}
