//go:build linux || darwin

package app

import (
	"os"

	"golang.org/x/sys/unix"
)

// Closing the owner descriptor releases the lock, including on process exit.
func lockProfile(f *os.File) error {
	return unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB)
}
