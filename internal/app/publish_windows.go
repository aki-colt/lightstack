package app

import "golang.org/x/sys/windows"

// Move on the same volume without MOVEFILE_REPLACE_EXISTING.
func publishExclusive(tmp, target string) error {
	from, e := windows.UTF16PtrFromString(tmp)
	if e != nil {
		return e
	}
	to, e := windows.UTF16PtrFromString(target)
	if e != nil {
		return e
	}
	return windows.MoveFileEx(from, to, windows.MOVEFILE_WRITE_THROUGH)
}
