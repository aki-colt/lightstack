//go:build !windows

package app

import "os"

func publishExclusive(tmp, target string) error { return os.Link(tmp, target) }
