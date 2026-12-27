package app

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"time"

	"golang.org/x/sys/windows"
)

type directoryWatch struct {
	mu      sync.Mutex
	handles []windows.Handle
}

func newDirectoryWatch() *directoryWatch { return &directoryWatch{} }
func (w *directoryWatch) add(root *os.Root, name string, st os.FileInfo) {
	w.mu.Lock()
	defer w.mu.Unlock()
	// Stay below the Windows wait set limit. Never subscribe recursively to uninspected children.
	if len(w.handles) >= 60 {
		return
	}
	path := filepath.Join(root.Name(), name)
	if now, e := os.Lstat(path); e != nil || !now.IsDir() || !os.SameFile(now, st) {
		return
	}
	const mask = windows.FILE_NOTIFY_CHANGE_FILE_NAME | windows.FILE_NOTIFY_CHANGE_DIR_NAME | windows.FILE_NOTIFY_CHANGE_LAST_WRITE | windows.FILE_NOTIFY_CHANGE_SIZE
	h, e := windows.FindFirstChangeNotification(path, false, mask)
	if e != nil {
		return
	}
	if now, e := os.Lstat(path); e != nil || !os.SameFile(st, now) {
		windows.FindCloseChangeNotification(h)
		return
	}
	w.handles = append(w.handles, h)
}
func (w *directoryWatch) wait(ctx context.Context, d time.Duration) {
	defer func() {
		for _, h := range w.handles {
			windows.FindCloseChangeNotification(h)
		}
	}()
	deadline := time.Now().Add(d)
	for len(w.handles) > 0 && ctx.Err() == nil {
		left := time.Until(deadline)
		if left <= 0 {
			return
		}
		n, e := windows.WaitForMultipleObjects(w.handles, false, uint32(min(left, time.Second).Milliseconds())+1)
		if e != nil {
			break
		}
		if n < uint32(len(w.handles)) {
			waitScan(ctx, min(time.Until(deadline), 350*time.Millisecond))
			return
		}
	}
	waitScan(ctx, time.Until(deadline))
}
