package media

import "io"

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
