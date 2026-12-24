package media

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"slices"
	"strings"
)

// OpenScoped prepares a secondary index. The stable, nonempty scope is part
// of each version ID, including uploads registered after initial discovery.
func OpenScoped(ctx context.Context, dir, key string, private ...os.FileInfo) (*Library, error) {
	if key == "" || strings.ContainsRune(key, 0) {
		return nil, fs.ErrInvalid
	}
	return openIndex(ctx, dir, key, private)
}

// SameRoot checks an independent file identity against the pinned handle.
func (l *Library) SameRoot(info os.FileInfo) bool {
	st, err := l.root.Stat(".")
	return err == nil && info != nil && os.SameFile(st, info)
}

// Attach transfers ownership of a scanned index to a primary library.
// Only primary libraries can own children. Always lock the primary first.
func (l *Library) Attach(key string, child *Library) error {
	if l.scope != "" || key == "" || child == nil || child.scope != key {
		return fs.ErrInvalid
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	child.mu.Lock()
	defer child.mu.Unlock()
	if l.closed || child.closed {
		return fs.ErrClosed
	}
	if child.attached || l.childIndex(key) >= 0 {
		return fs.ErrExist
	}
	child.attached = true
	l.children = append(l.children, child)
	return nil
}

func (l *Library) childIndex(key string) int {
	return slices.IndexFunc(l.children, func(child *Library) bool { return child.scope == key })
}

// Detach hides the index immediately and returns ownership to the caller.
// The caller must close the returned library or attach it again.
func (l *Library) Detach(key string) *Library {
	l.mu.Lock()
	defer l.mu.Unlock()
	i := l.childIndex(key)
	if i < 0 {
		return nil
	}
	child := l.children[i]
	l.children = slices.Delete(l.children, i, i+1)
	child.mu.Lock()
	child.attached = false
	child.mu.Unlock()
	return child
}

func (l *Library) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.attached {
		return fs.ErrInvalid
	}
	if l.closed {
		return nil
	}
	l.closed = true
	err := l.root.Close()
	for _, child := range l.children {
		child.mu.Lock()
		child.closed = true
		child.attached = false
		err = errors.Join(err, child.root.Close())
		child.mu.Unlock()
	}
	l.children = nil
	return err
}

// Snapshot lists the primary directory followed by attached directories in
// attachment order. Each child retains its own mutable upload index.
func (l *Library) Snapshot() []Item {
	l.mu.RLock()
	defer l.mu.RUnlock()
	if l.closed {
		return nil
	}
	items := slices.Clone(l.Items)
	for _, child := range l.children {
		child.mu.RLock()
		items = append(items, child.Items...)
		child.mu.RUnlock()
	}
	return items
}

// Resolve once per read so a concurrent detach or reattach cannot pair a
// file with another directory's sidecars. No index lock spans media I/O.
func (l *Library) lookup(id string) (*Library, file, bool) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	if !l.closed {
		if x, ok := l.files[id]; ok {
			return l, x, true
		}
		for _, child := range l.children {
			child.mu.RLock()
			x, ok := child.files[id]
			child.mu.RUnlock()
			if ok {
				return child, x, true
			}
		}
	}
	return nil, file{}, false
}
