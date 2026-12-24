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
	root, err := openExtensionDirectory(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	var lastManifest, lastLogic [sha256.Size]byte
	var failed bool
	poll := func() (err error) {
		// Presence alone pins the known-good release, even during a partial
		// write. Never open a marker, symlink or device node.
		if _, err := root.Lstat("rollback"); !errors.Is(err, os.ErrNotExist) {
			h.pinBuiltin(true)
			lastManifest, lastLogic = [sha256.Size]byte{}, [sha256.Size]byte{}
			if err != nil {
				return ErrManifest
			}
			return nil
		}
		h.pinBuiltin(false)
		defer func() { err = errors.Join(err, h.pollDiscovery(root), h.pollTheme(root)) }()
		if _, e := root.Lstat("manifest.json"); errors.Is(e, os.ErrNotExist) {
			if _, e = root.Lstat("theme.json"); e == nil {
				return nil
			}
			if _, e = root.Lstat("discovery.json"); e == nil {
				return nil
			}
		}
		data, err := readFile(root, "manifest.json", maxManifest)
		if err != nil {
			return err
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
		manifest, code := sha256.Sum256(data), sha256.Sum256(logic)
		if manifest == lastManifest && code == lastLogic {
			return nil
		}
		// Never keep executing a failed package on each tick.
		lastManifest, lastLogic = manifest, code
		return h.Install(ctx, data, logic)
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
