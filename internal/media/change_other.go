//go:build !windows && !linux && !darwin

package media

import "os"

func changeTime(_ *os.File, _ os.FileInfo) int64 { return 0 }
