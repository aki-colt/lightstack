package extensions

import (
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"os"
	"time"
)

// Watch reads a trusted local administrator's package directory. The manifest
// acts as the publication marker. Logic upgrades must match the declared hash.
// An unchanged file will not undo a manual rollback.
func (h *Host) Watch(ctx context.Context, dir string, interval time.Duration, onError func(error)) error {
	if interval <= 0 {
		return errors.New("invalid extension watch interval")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	var seen [sha256.Size]byte
	var failed bool
	poll := func() error {
		data, err := readFile(root, "manifest.json", maxManifest)
		if err != nil {
			return err
		}
		digest := sha256.Sum256(data)
		if seen == digest {
			return nil
		}
		var logic []byte
		if _, err := root.Lstat("logic.wasm"); err == nil {
			logic, err = readFile(root, "logic.wasm", maxLogic)
			if err != nil {
				return err
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return ErrLogic
		}
		if err := h.Install(ctx, data, logic); err != nil {
			return err
		}
		seen = digest
		return nil
	}
	for ctx.Err() == nil {
		err := poll()
		if err != nil && !failed && onError != nil {
			onError(err)
		}
		failed = err != nil
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
	return ctx.Err()
}

func readFile(root *os.Root, name string, limit int64) ([]byte, error) {
	st, err := root.Lstat(name)
	if err != nil || !st.Mode().IsRegular() || st.Size() > limit {
		return nil, ErrManifest
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, ErrManifest
	}
	defer f.Close()
	current, err := f.Stat()
	if err != nil || !os.SameFile(st, current) {
		return nil, ErrManifest
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || len(data) == 0 || int64(len(data)) > limit {
		return nil, ErrManifest
	}
	return data, nil
}
