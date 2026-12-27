//go:build !windows && !linux && !darwin

package media

import "os"

func identity(*os.File, os.FileInfo) string      { return "" }
func changeTime(_ *os.File, _ os.FileInfo) int64 { return 0 }
