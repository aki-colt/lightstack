package app

import (
	"os"

	"golang.org/x/sys/unix"
)

const physicalSupported = true

func renameExclusive(src *os.File, from string, dst *os.File, to string) error {
	return unix.Renameat2(int(src.Fd()), from, int(dst.Fd()), to, unix.RENAME_NOREPLACE)
}
