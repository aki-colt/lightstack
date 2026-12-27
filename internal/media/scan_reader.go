package media

import (
	"context"
	"io"
	"os"
	"time"
)

// Share one expensive read slot across roots. Quick video probes need no decoder.
var scanSlot = make(chan struct{}, 1)

func (l *Library) scanOne(ctx context.Context, name, ext string, info os.FileInfo, quick bool, n *scanMeter) (file, error) {
	if !quick || VideoMIME(ext) == "" {
		select {
		case scanSlot <- struct{}{}:
			defer func() { <-scanSlot }()
		case <-ctx.Done():
			return file{}, ctx.Err()
		}
	}
	return l.inspectMode(ctx, name, ext, info, "", quick, n)
}

type scanMeter struct {
	stats     *RefreshStats
	nextBytes int64
	report    func(RefreshStats)
	next      time.Time
	hashing   bool
}

func (m *scanMeter) tick() {
	if m.report != nil && !time.Now().Before(m.next) {
		m.report(*m.stats)
		m.next = time.Now().Add(30 * time.Second)
	}
}
func (m *scanMeter) endHash(start time.Time) {
	m.stats.VideoHashTime += time.Since(start)
	m.hashing = false
}

// Count successful bytes requested by the parser, including repeated reads.
// This measures logical reads, independent of the operating system page cache.
type scanReader struct {
	source io.ReaderAt
	meter  *scanMeter
	video  bool
}

func (r scanReader) ReadAt(p []byte, off int64) (int, error) {
	n, e := r.source.ReadAt(p, off)
	m := r.meter
	m.stats.ReadBytes += int64(n)
	if r.video {
		if m.hashing {
			m.stats.VideoHashBytes += int64(n)
		} else {
			m.stats.VideoProbeBytes += int64(n)
		}
	}
	if m.stats.ReadBytes >= m.nextBytes {
		m.nextBytes = m.stats.ReadBytes + 8<<20
		m.tick()
	}
	return n, e
}
