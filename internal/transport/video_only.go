package transport

import (
	"io"

	"github.com/aki-colt/lightstack/internal/media"
)

// Replacing only the type of each audio track preserves the MP4 box sizes,
// all sample offsets, and the meaning of HTTP byte ranges.
type audioMask struct {
	io.ReaderAt
	tracks []media.AudioRange
}

func (m audioMask) ReadAt(dst []byte, off int64) (int, error) {
	n, err := m.ReaderAt.ReadAt(dst, off)
	for _, track := range m.tracks {
		lo, hi := max(off, track.Start), min(off+int64(n), track.End)
		if lo < hi {
			copy(dst[lo-off:hi-off], "free"[lo-track.Start:hi-track.Start])
		}
	}
	return n, err
}

func videoOnly(src io.ReaderAt, size int64) (io.ReadSeeker, bool) {
	tracks, risk := media.MP4AudioRisk(src, size)
	if risk == "" || len(tracks) == 0 {
		return nil, false
	}
	return io.NewSectionReader(audioMask{src, tracks}, 0, size), true
}
