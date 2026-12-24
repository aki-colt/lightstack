package media

import (
	"encoding/binary"
	"io"
	"math/bits"
)

// Only finite elements are supported. Each child is bounded by the parent's
// end, and only its header and a short prefix of its payload are needed.
type ebmlReader struct {
	src       io.ReaderAt
	remaining int
}
type ebmlElement struct {
	*ebmlReader
	id         uint64
	start, end int64
	prefix     []byte
}

// EBML IDs retain their marker bit. Sizes and track numbers omit it.
func vint(b []byte, id bool) (uint64, int) {
	if len(b) == 0 || b[0] == 0 {
		return 0, 0
	}
	n := bits.LeadingZeros8(b[0]) + 1
	if n > len(b) || id && n > 4 {
		return 0, 0
	}
	v := uint64(b[0])
	if !id {
		v &^= 1 << (8 - n)
	}
	for _, x := range b[1:n] {
		v = v<<8 | uint64(x)
	}
	if !id && v == 1<<(7*n)-1 {
		return 0, 0
	}
	return v, n
}

func (e ebmlElement) children(visit func(ebmlElement) bool) bool {
	var buf [48]byte
	for pos := e.start; pos < e.end; {
		e.remaining--
		if e.remaining < 0 {
			return false
		}
		b := buf[:min(int64(len(buf)), e.end-pos)]
		if _, err := e.src.ReadAt(b, pos); err != nil {
			return false
		}
		id, n := vint(b, true)
		size, m := vint(b[n:], false)
		if n == 0 || m == 0 {
			return false
		}
		pos += int64(n + m)
		if size > uint64(e.end-pos) {
			return false
		}
		stop := pos + int64(size)
		data := b[n+m:]
		child := ebmlElement{e.ebmlReader, id, pos, stop, data[:min(int64(len(data)), int64(size))]}
		if !visit(child) {
			return false
		}
		pos = stop
	}
	return true
}

func (e ebmlElement) number() (uint64, bool) {
	n := e.end - e.start
	if n == 0 || n > 8 {
		return 0, false
	}
	var b [8]byte
	copy(b[8-n:], e.prefix)
	return binary.BigEndian.Uint64(b[:]), true
}
func (e ebmlElement) text() string {
	if int64(len(e.prefix)) != e.end-e.start {
		return ""
	}
	return string(e.prefix)
}
