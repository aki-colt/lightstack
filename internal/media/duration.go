package media

import (
	"encoding/binary"
	"io"
)

// scanBoxes visits a bounded number of ISO BMFF headers, skipping payloads.
func scanBoxes(r *io.SectionReader, visit func(string, *io.SectionReader) bool) bool {
	var h [8]byte
	var offset int64
	for n := 0; n < 4096 && offset <= r.Size()-8; n++ {
		if _, e := r.ReadAt(h[:], offset); e != nil {
			return false
		}
		name := string(h[4:])
		size := int64(binary.BigEndian.Uint32(h[:4]))
		header := int64(8)
		switch size {
		case 0:
			size = r.Size() - offset
		case 1:
			if _, e := r.ReadAt(h[:], offset+8); e != nil {
				return false
			}
			size = int64(binary.BigEndian.Uint64(h[:]))
			header = 16
		}
		if size < header || size > r.Size()-offset {
			return false
		}
		if !visit(name, io.NewSectionReader(r, offset+header, size-header)) {
			return false
		}
		offset += size
	}
	return offset == r.Size()
}

func child(r *io.SectionReader, name string) (out *io.SectionReader) {
	if r == nil {
		return nil
	}
	scanBoxes(r, func(kind string, body *io.SectionReader) bool {
		if kind == name {
			out = body
			return false
		}
		return true
	})
	return out
}

// Unknown or unbounded durations do not authorize a named video location.
func durationMS(r io.ReaderAt, size int64) int64 {
	movie := child(io.NewSectionReader(r, 0, size), "moov")
	if movie == nil {
		return 0
	}
	h := child(movie, "mvhd")
	if h == nil {
		return 0
	}
	var b [32]byte
	n, _ := h.ReadAt(b[:], 0)
	var scale, ticks uint64
	switch {
	case n >= 20 && b[0] == 0:
		scale = uint64(binary.BigEndian.Uint32(b[12:]))
		ticks = uint64(binary.BigEndian.Uint32(b[16:]))
		if ticks == 0xffffffff {
			return 0
		}
	case n >= 32 && b[0] == 1:
		scale = uint64(binary.BigEndian.Uint32(b[20:]))
		ticks = binary.BigEndian.Uint64(b[24:])
	default:
		return 0
	}
	if scale == 0 || ticks > scale*7*24*3600 {
		return 0
	}
	return int64(ticks * 1000 / scale)
}
