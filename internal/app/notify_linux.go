package app

import (
	"context"
	"os"
	"strconv"
	"sync"
	"time"

	"golang.org/x/sys/unix"
)

type directoryWatch struct {
	mu        sync.Mutex
	fd, count int
}

func newDirectoryWatch() *directoryWatch {
	fd, e := unix.InotifyInit1(unix.IN_CLOEXEC | unix.IN_NONBLOCK)
	if e != nil {
		fd = -1
	}
	return &directoryWatch{fd: fd}
}

func (w *directoryWatch) add(root *os.Root, name string, st os.FileInfo) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.fd < 0 || w.count >= 4096 {
		return
	}
	f, e := root.OpenFile(name, unix.O_DIRECTORY|unix.O_NOFOLLOW, 0)
	if e != nil {
		return
	}
	defer f.Close()
	if actual, e := f.Stat(); e != nil || !os.SameFile(st, actual) {
		return
	}
	// Pin the verified directory while inotify resolves the descriptor.
	const mask = unix.IN_CREATE | unix.IN_CLOSE_WRITE | unix.IN_DELETE | unix.IN_MOVED_FROM | unix.IN_MOVED_TO | unix.IN_DELETE_SELF | unix.IN_MOVE_SELF | unix.IN_ONLYDIR
	if _, e = unix.InotifyAddWatch(w.fd, "/proc/self/fd/"+strconv.Itoa(int(f.Fd())), mask); e == nil {
		w.count++
	}
}
func (w *directoryWatch) wait(ctx context.Context, d time.Duration) {
	if w.fd >= 0 {
		defer unix.Close(w.fd)
	}
	deadline := time.Now().Add(d)
	fds := []unix.PollFd{{Fd: int32(w.fd), Events: unix.POLLIN}}
	for w.count > 0 && ctx.Err() == nil {
		left := time.Until(deadline)
		if left <= 0 {
			return
		}
		n, e := unix.Poll(fds, int(min(left, time.Second).Milliseconds())+1)
		if e == unix.EINTR {
			continue
		}
		if e != nil {
			break
		}
		if n > 0 {
			waitScan(ctx, min(time.Until(deadline), 350*time.Millisecond))
			return
		}
	}
	waitScan(ctx, time.Until(deadline))
}
