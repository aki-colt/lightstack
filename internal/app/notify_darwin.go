package app

import (
	"context"
	"os"
	"sync"
	"time"

	"golang.org/x/sys/unix"
)

// Notification loss and descriptor limits are normal. The periodic pass is
// authoritative. Keep event-only handles for a bounded set of visited folders.
type directoryWatch struct {
	mu      sync.Mutex
	fd      int
	handles []*os.File
}

func newDirectoryWatch() *directoryWatch {
	fd, e := unix.Kqueue()
	if e != nil {
		fd = -1
	} else {
		unix.CloseOnExec(fd)
	}
	return &directoryWatch{fd: fd}
}
func (w *directoryWatch) add(root *os.Root, name string, st os.FileInfo) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.fd < 0 || len(w.handles) >= 48 {
		return
	}
	f, e := root.OpenFile(name, unix.O_EVTONLY|unix.O_NOFOLLOW, 0)
	if e != nil {
		return
	}
	actual, e := f.Stat()
	if e != nil || !actual.IsDir() || !os.SameFile(actual, st) {
		f.Close()
		return
	}
	var event unix.Kevent_t
	unix.SetKevent(&event, int(f.Fd()), unix.EVFILT_VNODE, unix.EV_ADD|unix.EV_CLEAR)
	event.Fflags = unix.NOTE_WRITE | unix.NOTE_DELETE | unix.NOTE_RENAME | unix.NOTE_REVOKE
	if _, e = unix.Kevent(w.fd, []unix.Kevent_t{event}, nil, nil); e != nil {
		f.Close()
		return
	}
	w.handles = append(w.handles, f)
}
func (w *directoryWatch) wait(ctx context.Context, delay time.Duration) {
	defer func() {
		if w.fd >= 0 {
			unix.Close(w.fd)
		}
		for _, f := range w.handles {
			f.Close()
		}
	}()
	deadline := time.Now().Add(delay)
	for len(w.handles) > 0 && ctx.Err() == nil {
		left := time.Until(deadline)
		if left <= 0 {
			return
		}
		timeout := unix.NsecToTimespec(min(left, time.Second).Nanoseconds())
		var events [4]unix.Kevent_t
		n, e := unix.Kevent(w.fd, nil, events[:], &timeout)
		if e == unix.EINTR {
			continue
		}
		if e != nil {
			break
		}
		if n > 0 {
			// Coalesce bursts from Finder or SMB, including moves between roots.
			waitScan(ctx, min(time.Until(deadline), 350*time.Millisecond))
			return
		}
	}
	waitScan(ctx, time.Until(deadline))
}
