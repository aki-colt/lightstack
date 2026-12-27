package media

import (
	"context"
	"io"
	"os"
)

// Share one expensive read slot across roots. Quick video probes need no decoder.
var scanSlot = make(chan struct{}, 1)

func (l *Library) scanOne(ctx context.Context, name, ext string, info os.FileInfo, quick bool, n *int64) (file, error) {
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

// Count successful bytes requested by the parser, including repeated reads.
// This measures logical reads, independent of the operating system page cache.
type scanReader struct {
	source io.ReaderAt
	count  *int64
}

func (r scanReader) ReadAt(p []byte, off int64) (int, error) {
	n, e := r.source.ReadAt(p, off)
	*r.count += int64(n)
	return n, e
}
