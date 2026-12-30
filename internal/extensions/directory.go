package extensions

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// CheckDirectory verifies the operator path before other startup code uses it.
// Opening a validator or watcher always repeats the check on its own handles.
func CheckDirectory(dir string) error {
	root, err := OpenDirectory(dir)
	if err != nil {
		return err
	}
	return root.Close()
}

// OpenDirectory opens the approved directory without traversing links.
func OpenDirectory(dir string) (*os.Root, error) {
	if dir == "" {
		return nil, errors.New("provide a local extension directory")
	}
	// Check the spelling before Abs or Clean can discard a parent traversal.
	for part := range strings.SplitSeq(filepath.ToSlash(dir), "/") {
		if part == ".." {
			return nil, errors.New("extension directory must not contain '..' components")
		}
	}
	anchor, parts, err := extensionPath(dir)
	if err != nil {
		return nil, err
	}
	return openExtensionTree(anchor, parts)
}
