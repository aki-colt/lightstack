package app

import (
	"os"

	"golang.org/x/sys/unix"
)

const physicalSupported = true

func renameExclusive(src *os.File, from string, dst *os.File, to string) error {
	return unix.RenameatxNp(int(src.Fd()), from, int(dst.Fd()), to, unix.RENAME_EXCL)
}
