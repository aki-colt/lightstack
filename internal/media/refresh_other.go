//go:build !darwin && !linux

package media

import "os"

func multipleLinks(st os.FileInfo) bool { return false }
func SameVolume(a, b os.FileInfo) bool  { return true }
