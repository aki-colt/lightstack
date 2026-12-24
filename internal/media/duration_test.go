package media

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func box(name string, data []byte) []byte {
	b := make([]byte, 8)
	binary.BigEndian.PutUint32(b, uint32(len(data)+8))
	copy(b[4:], name)
	return append(b, data...)
}
func TestMovieDuration(t *testing.T) {
	for _, v := range []byte{0, 1} {
		b := make([]byte, 32)
		b[0] = v
		off := 12 + int(v)*8
		binary.BigEndian.PutUint32(b[off:], 90000)
		if v == 0 {
			binary.BigEndian.PutUint32(b[off+4:], 225000)
		} else {
			binary.BigEndian.PutUint64(b[off+4:], 225000)
		}
		sample := append(box("mdat", make([]byte, 400)), box("moov", box("mvhd", b))...)
		if got := durationMS(bytes.NewReader(sample), int64(len(sample))); got != 2500 {
			t.Fatal(got)
		}
		for _, bad := range [][]byte{sample[:len(sample)-1], box("moov", box("mvhd", b[:10])), box("moov", box("mvhd", make([]byte, 32))), {0, 0, 0, 1, 1, 1, 1, 1}} {
			if durationMS(bytes.NewReader(bad), int64(len(bad))) != 0 {
				t.Fatal("invalid duration")
			}
		}
	}
}
