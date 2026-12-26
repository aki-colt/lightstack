//go:build !darwin && !linux

package app

import "os"

const physicalSupported = false

func renameExclusive(src *os.File, from string, dst *os.File, to string) error { return os.ErrInvalid }
