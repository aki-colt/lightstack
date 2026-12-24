//go:build !linux

package legacy

import "os"

func inode(os.FileInfo) uint64 { return 0 }
