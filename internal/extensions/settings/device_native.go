//go:build !js

package settings

import (
	"io"
	"os"
	"path/filepath"
)

func directory() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "Lightstack", "preferences"), nil
}

func read(key string) string {
	return readLimited(key, 32)
}

func readLimited(key string, limit int64) string {
	dir, err := directory()
	if err != nil {
		return ""
	}
	f, err := os.Open(filepath.Join(dir, key))
	if err != nil {
		return ""
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, limit))
	if err != nil {
		return ""
	}
	return string(b)
}

func write(key, value string) error {
	dir, err := directory()
	if err != nil {
		return err
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".density-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.WriteString(value)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), filepath.Join(dir, key))
}
