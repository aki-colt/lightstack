// Package paths keeps operator files out of the media library.
package paths

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

var ErrPrivate = errors.New("use regular private files outside the media directory")

// State accepts a plain SQLite filename. URI options could change the file
// actually opened by the driver after path validation.
func State(root, name string) (string, error) {
	if name == ":memory:" {
		return name, nil
	}
	if strings.TrimSpace(name) == "" || strings.HasPrefix(strings.ToLower(name), "file:") || strings.ContainsAny(name, "?\x00") {
		return "", ErrPrivate
	}
	path, err := outside(root, name, true)
	if err != nil || strings.Contains(path, "?") {
		return "", ErrPrivate
	}
	return path, nil
}

// StateFiles collects identities before opening SQLite, including any
// preexisting journal files that SQLite may update or remove on open.
func StateFiles(name string) ([]os.FileInfo, error) {
	if name == ":memory:" {
		return nil, nil
	}
	var files []os.FileInfo
	for _, suffix := range []string{"", "-journal", "-wal", "-shm"} {
		info, err := os.Lstat(name + suffix)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil || !info.Mode().IsRegular() {
			return nil, ErrPrivate
		}
		files = append(files, info)
	}
	return files, nil
}

func Private(root, name string) (string, error) {
	return outside(root, name, false)
}

func outside(root, name string, allowNew bool) (string, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return "", ErrPrivate
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return "", ErrPrivate
	}
	path, err := filepath.Abs(name)
	if err != nil {
		return "", ErrPrivate
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err != nil {
		return "", ErrPrivate
	}
	path = filepath.Join(parent, filepath.Base(path))
	if inside(root, path) {
		return "", ErrPrivate
	}
	if _, err := os.Lstat(path); allowNew && os.IsNotExist(err) {
		return path, nil
	}
	path, err = filepath.EvalSymlinks(path)
	if err != nil || inside(root, path) {
		return "", ErrPrivate
	}
	st, err := os.Stat(path)
	if err != nil || !st.Mode().IsRegular() {
		return "", ErrPrivate
	}
	return path, nil
}

func inside(root, path string) bool {
	if !strings.EqualFold(filepath.VolumeName(root), filepath.VolumeName(path)) {
		return false
	}
	rel, err := filepath.Rel(root, path)
	return err != nil || filepath.IsLocal(rel)
}
