package media

import (
	"os"
	"syscall"
)

func changeTime(_ *os.File, st os.FileInfo) int64 {
	return st.Sys().(*syscall.Stat_t).Ctimespec.Nano()
}

func birth(st *syscall.Stat_t) int64 { return st.Birthtimespec.Nano() }
