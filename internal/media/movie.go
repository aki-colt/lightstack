package media

import (
	"bufio"
	"encoding/binary"
	"io"
)

// Accept ordinary self-contained MP4s with a nonempty media payload, a
// video sample description and all declared video chunks inside the media data.
// Container validation does not guarantee codec support on every player.
func validMovie(r io.ReaderAt, size int64) bool {
	var movie, data *io.SectionReader
	first := true
	if !scanBoxes(io.NewSectionReader(r, 0, size), func(name string, b *io.SectionReader) bool {
		if first {
			first = false
			return name == "ftyp" && mp4Brand(b)
		}
		switch name {
		case "ftyp", "moof", "pssh":
			return false
		case "moov":
			if movie != nil {
				return false
			}
			movie = b
		case "mdat":
			if data != nil || b.Size() == 0 {
				return false
			}
			data = b
		}
		return true
	}) || movie == nil || data == nil {
		return false
	}
	_, start, length := data.Outer()
	found := false
	tracks := 0
	ok := scanBoxes(movie, func(name string, body *io.SectionReader) bool {
		if name == "pssh" {
			return false
		}
		if name != "trak" {
			return true
		}
		tracks++
		if tracks > 32 {
			return false
		}
		mdia := child(body, "mdia")
		handler := child(mdia, "hdlr")
		minf := child(mdia, "minf")
		if handler == nil || minf == nil || !selfContained(minf) {
			return false
		}
		var kind [4]byte
		if _, err := handler.ReadAt(kind[:], 8); err != nil {
			return false
		}
		if string(kind[:]) == "vide" {
			if !videoSamples(child(minf, "stbl"), uint64(start), uint64(length)) {
				return false
			}
			found = true
		}
		return true
	})
	return ok && found
}

func mp4Brand(r *io.SectionReader) bool {
	if r.Size() < 8 || r.Size() > 1024 || r.Size()%4 != 0 {
		return false
	}
	var data [1024]byte
	if _, err := r.ReadAt(data[:r.Size()], 0); err != nil {
		return false
	}
	for i := 0; i < int(r.Size()); i += 4 {
		if i == 4 {
			continue
		}
		switch string(data[i : i+4]) {
		case "isom", "iso2", "iso3", "iso4", "iso5", "iso6", "iso7", "iso8", "iso9", "mp41", "mp42", "avc1", "M4V ":
			return true
		}
	}
	return false
}

func selfContained(minf *io.SectionReader) bool {
	dinf := child(minf, "dinf")
	ref := child(dinf, "dref")
	if ref == nil || ref.Size() != 20 {
		return false
	}
	var b [20]byte
	_, err := ref.ReadAt(b[:], 0)
	return err == nil && binary.BigEndian.Uint32(b[4:]) == 1 && binary.BigEndian.Uint32(b[8:]) == 12 &&
		string(b[12:16]) == "url " && binary.BigEndian.Uint32(b[16:]) == 1
}

func videoSamples(table *io.SectionReader, start, length uint64) bool {
	desc := child(table, "stsd")
	sizes := child(table, "stsz")
	if desc == nil || sizes == nil {
		return false
	}
	var entry [94]byte
	if _, err := desc.ReadAt(entry[:], 0); err != nil {
		return false
	}
	be := binary.BigEndian
	if be.Uint32(entry[4:]) != 1 || int64(be.Uint32(entry[8:])) != desc.Size()-8 ||
		be.Uint16(entry[22:]) != 1 || be.Uint16(entry[40:]) == 0 || be.Uint16(entry[42:]) == 0 {
		return false
	}
	switch string(entry[12:16]) {
	case "avc1", "avc3", "hvc1", "hev1", "av01", "vp09", "mp4v", "jpeg":
	default:
		return false
	}
	var info [16]byte
	if _, err := sizes.ReadAt(info[:12], 0); err != nil {
		return false
	}
	fixed, count := be.Uint32(info[4:]), be.Uint32(info[8:])
	if count == 0 || count > 16_000_000 || uint64(count) > length {
		return false
	}
	if fixed == 0 {
		if sizes.Size() != 12+4*int64(count) {
			return false
		}
	} else if sizes.Size() != 12 || uint64(count)*uint64(fixed) > length {
		return false
	}
	if !sampleTimes(child(table, "stts"), count) {
		return false
	}
	offsets, width := child(table, "stco"), 4
	if offsets == nil {
		offsets, width = child(table, "co64"), 8
	}
	if offsets == nil {
		return false
	}
	if _, err := offsets.ReadAt(info[:8+width], 0); err != nil {
		return false
	}
	chunks := be.Uint32(info[4:])
	if chunks == 0 || chunks > count || offsets.Size() != 8+int64(width)*int64(chunks) {
		return false
	}
	s := sampleTable{
		offsets: bufio.NewReader(io.NewSectionReader(offsets, 8, offsets.Size()-8)),
		sizes:   bufio.NewReader(io.NewSectionReader(sizes, 12, sizes.Size()-12)),
		low:     start, high: start + length, width: width, remaining: count, fixed: fixed,
	}
	return s.validChunks(child(table, "stsc"), chunks)
}

func sampleTimes(r *io.SectionReader, count uint32) bool {
	if r == nil {
		return false
	}
	var b [8]byte
	src := bufio.NewReader(r)
	if _, err := io.ReadFull(src, b[:]); err != nil {
		return false
	}
	entries := binary.BigEndian.Uint32(b[4:])
	if entries > count || r.Size() != 8+int64(entries)*8 {
		return false
	}
	for range entries {
		if _, err := io.ReadFull(src, b[:]); err != nil {
			return false
		}
		n := binary.BigEndian.Uint32(b[:])
		if n == 0 || n > count || binary.BigEndian.Uint32(b[4:]) == 0 {
			return false
		}
		count -= n
	}
	return count == 0
}

type sampleTable struct {
	offsets, sizes   *bufio.Reader
	width            int
	low, high        uint64
	remaining, fixed uint32
}

// Each run in stsc defines the samples per chunk up to the next run.
func (s *sampleTable) validChunks(r *io.SectionReader, chunks uint32) bool {
	if r == nil {
		return false
	}
	var b [12]byte
	src := bufio.NewReader(r)
	if _, err := io.ReadFull(src, b[:8]); err != nil {
		return false
	}
	be := binary.BigEndian
	entries := be.Uint32(b[4:])
	if entries == 0 || entries > chunks || r.Size() != 8+int64(entries)*12 {
		return false
	}
	var current, perChunk uint32
	for range entries {
		if _, err := io.ReadFull(src, b[:]); err != nil {
			return false
		}
		next, per := be.Uint32(b[:]), be.Uint32(b[4:])
		if next <= current || next > chunks || per == 0 || be.Uint32(b[8:]) != 1 || current == 0 && next != 1 {
			return false
		}
		for current != 0 && current < next {
			if !s.chunk(perChunk) {
				return false
			}
			current++
		}
		current, perChunk = next, per
	}
	for ; current <= chunks; current++ {
		if !s.chunk(perChunk) {
			return false
		}
	}
	return s.remaining == 0
}

func (s *sampleTable) chunk(n uint32) bool {
	var b [8]byte
	if n > s.remaining {
		return false
	}
	s.remaining -= n
	if _, err := io.ReadFull(s.offsets, b[8-s.width:]); err != nil {
		return false
	}
	offset := binary.BigEndian.Uint64(b[:])
	if offset < s.low || offset >= s.high {
		return false
	}
	size := uint64(n) * uint64(s.fixed)
	if s.fixed == 0 {
		for range n {
			if _, err := io.ReadFull(s.sizes, b[:4]); err != nil {
				return false
			}
			bytes := binary.BigEndian.Uint32(b[:])
			if bytes == 0 {
				return false
			}
			size += uint64(bytes)
		}
	}
	if size > s.high-offset {
		return false
	}
	s.low = offset + size
	return true
}
