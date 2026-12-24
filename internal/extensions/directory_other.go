//go:build !windows

package extensions

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func extensionPath(dir string) (string, []string, error) {
	path, err := filepath.Abs(dir)
	if err != nil {
		return "", nil, err
	}
	return "/", strings.FieldsFunc(path, func(r rune) bool { return r == '/' }), nil
}

func openExtensionTree(anchor string, parts []string) (*os.Root, error) {
	root, err := os.OpenRoot(anchor)
	if err != nil {
		return nil, errors.New("cannot open the root of the extension path")
	}
	// macOS places temporary files under /var and /tmp. Only accept the
	// system aliases at filesystem root and walk their physical targets below.
	if runtime.GOOS == "darwin" && len(parts) > 0 && (parts[0] == "var" || parts[0] == "tmp" || parts[0] == "etc") {
		if target, e := root.Readlink(parts[0]); e == nil && (target == "private/"+parts[0] || target == "/private/"+parts[0]) {
			parts = append([]string{"private"}, parts...)
		}
	}
	for _, part := range parts {
		child, err := openExtensionChild(root, part)
		root.Close()
		if err != nil {
			return nil, err
		}
		root = child
	}
	return root, nil
}

func openExtensionChild(parent *os.Root, name string) (*os.Root, error) {
	info, err := parent.Lstat(name)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("expected an existing extension directory without symlinks or junctions in its path")
	}
	next, err := parent.OpenRoot(name)
	if err != nil {
		return nil, errors.New("cannot open extension directory component")
	}
	opened, err := next.Stat(".")
	if err != nil || !os.SameFile(info, opened) {
		next.Close()
		return nil, errors.New("extension directory changed during validation")
	}
	return next, nil
}
