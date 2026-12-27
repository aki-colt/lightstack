//go:build darwin || linux

package media

import (
	"fmt"
	"os"
	"syscall"
)

func identity(_ *os.File, st os.FileInfo) string {
	raw := st.Sys().(*syscall.Stat_t)
	return fmt.Sprintf("%x-%x-%x", raw.Dev, raw.Ino, birth(raw))
}
func observe(f *os.Root, name string, info os.FileInfo) (observation, error) {
	return observation{key: identity(nil, info), info: info, changed: changeTime(nil, info)}, nil
}
