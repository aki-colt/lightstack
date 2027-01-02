package media

import (
	"encoding/binary"
	"io"
)

// AudioRange is a half-open byte interval containing one audio track's box type.
type AudioRange struct{ Start, End int64 }

type mp4Probe struct {
	io.ReaderAt
	reads, bytes int
}

func (p *mp4Probe) ReadAt(b []byte, off int64) (int, error) {
	if p.reads <= 0 || len(b) > p.bytes {
		return 0, io.ErrUnexpectedEOF
	}
	p.reads--
	p.bytes -= len(b)
	return p.ReaderAt.ReadAt(b, off)
}

// MP4AudioRisk inspects only box headers and codec metadata. A video-only
// response can replace each returned "trak" with "free" without shifting
// chunk offsets. Unknown, malformed and protected layouts yield no mask.
func MP4AudioRisk(r io.ReaderAt, size int64) (ranges []AudioRange, risk string) {
	if r == nil || size < 8 {
		return nil, ""
	}
	root := io.NewSectionReader(&mp4Probe{r, 1024, 128 << 10}, 0, size)
	var movie *io.SectionReader
	brand, media := false, false
	ok := scanBoxes(root, func(name string, body *io.SectionReader) bool {
		if !brand {
			brand = name == "ftyp" && movieBrand(body, false)
			return brand
		}
		switch name {
		case "ftyp":
			return false
		case "moov":
			if movie != nil {
				return false
			}
			movie = body
		case "mdat":
			media = media || body.Size() > 0
		}
		return !unsupportedBox(name)
	})
	if !ok || movie == nil || !media {
		return nil, ""
	}
	if header := uniqueChild(movie, "mvhd"); header == nil || header.Size() < 20 {
		return nil, ""
	}
	_, base, _ := movie.Outer()
	var next int64
	video, risky := false, false
	tracks := 0
	ok = scanBoxes(movie, func(name string, body *io.SectionReader) bool {
		// The previous sibling's end is the box start for both 8- and
		// 16-byte headers. In both cases the type starts at byte four.
		start := base + next + 4
		_, offset, length := body.Outer()
		next = offset + length
		if name != "trak" {
			return true
		}
		tracks++
		if tracks > 32 {
			return false
		}
		mdia := uniqueChild(body, "mdia")
		handler := uniqueChild(mdia, "hdlr")
		var kind [4]byte
		if handler == nil {
			return false
		}
		if _, err := handler.ReadAt(kind[:], 8); err != nil {
			return false
		}
		desc := uniqueChild(uniqueChild(uniqueChild(mdia, "minf"), "stbl"), "stsd")
		if desc == nil || desc.Size() < 16 {
			return false
		}
		switch string(kind[:]) {
		case "vide":
			if !scanBoxes(io.NewSectionReader(desc, 8, desc.Size()-8), func(name string, body *io.SectionReader) bool {
				return name != "encv" && clearExtensions(body, 78, false)
			}) {
				return false
			}
			video = true
		case "soun":
			match, valid := aacSurround(desc)
			if !valid {
				return false
			}
			risky = risky || match
			ranges = append(ranges, AudioRange{start, start + 4})
		}
		return true
	})
	if !ok || !video || !risky {
		return nil, ""
	}
	return ranges, "aac-multichannel"
}

func aacSurround(desc *io.SectionReader) (match, valid bool) {
	if !clearTrack("soun", desc) {
		return false, false
	}
	valid = scanBoxes(io.NewSectionReader(desc, 8, desc.Size()-8), func(name string, body *io.SectionReader) bool {
		if name != "mp4a" {
			return true
		}
		var version [2]byte
		if _, err := body.ReadAt(version[:], 8); err != nil || binary.BigEndian.Uint16(version[:]) != 0 {
			return false
		}
		esds := uniqueChild(io.NewSectionReader(body, 28, body.Size()-28), "esds")
		if esds == nil || esds.Size() < 6 || esds.Size() > 4096 {
			return false
		}
		data := make([]byte, esds.Size())
		if _, err := esds.ReadAt(data, 0); err != nil || binary.BigEndian.Uint32(data) != 0 {
			return false
		}
		surround, ok := aacConfig(data[4:])
		match = match || surround
		return ok
	})
	return match, valid
}

// ISO 14496-1 uses one to four base-128 length bytes, including padded
// encodings. Never search for descriptor tags inside unrelated payloads.
func mp4Descriptor(b []byte, tag byte) []byte {
	if len(b) < 2 || b[0] != tag {
		return nil
	}
	n := 0
	for i := 1; i <= 4 && i < len(b); i++ {
		n = n<<7 | int(b[i]&127)
		if b[i]&128 == 0 {
			if n > len(b)-i-1 {
				return nil
			}
			return b[i+1 : i+1+n]
		}
	}
	return nil
}

func aacConfig(b []byte) (match, valid bool) {
	es := mp4Descriptor(b, 3)
	if len(es) < 3 {
		return false, false
	}
	offset := 3
	if es[2]&128 != 0 {
		offset += 2
	}
	if es[2]&64 != 0 {
		if offset >= len(es) {
			return false, false
		}
		offset += 1 + int(es[offset])
	}
	if es[2]&32 != 0 {
		offset += 2
	}
	if offset >= len(es) {
		return false, false
	}
	decoder := mp4Descriptor(es[offset:], 4)
	if len(decoder) < 13 {
		return false, false
	}
	if decoder[0] != 0x40 || decoder[1]>>2 != 5 {
		return false, true
	}
	asc := mp4Descriptor(decoder[13:], 5)
	if len(asc) < 2 {
		return false, false
	}
	// Common 7.1 configurations (7 and 12) are not affected. Only a
	// Program Config Element can trigger this targeted compatibility path.
	if asc[0]>>3 != 2 || asc[1]>>3&15 != 0 {
		return false, true
	}
	rate := (asc[0]&7)<<1 | asc[1]>>7
	if rate > 12 || asc[1]&3 != 0 {
		return false, false
	}
	return pce71(asc[2:])
}

// pce71 counts actual program channels instead of trusting the sample
// entry, which sometimes reports stereo even for an eight-channel stream.
func pce71(data []byte) (match, valid bool) {
	if len(data) < 5 {
		return false, false
	}
	bit := 0
	read := func(n int) int {
		var value int
		for range n {
			if bit >= len(data)*8 {
				return 0
			}
			value = value<<1 | int(data[bit/8]>>(7-bit%8)&1)
			bit++
		}
		return value
	}
	bit += 4 // element_instance_tag
	// The outer ASC identifies LC. Keep detecting eight-channel layouts
	// when the PCE repeats object type 2 instead of LC profile index 1.
	profile := read(2)
	if (profile != 1 && profile != 2) || read(4) > 12 {
		return false, false
	}
	elements := read(4) + read(4) + read(4) // front, side and back
	lfe, assoc, coupled := read(2), read(3), read(4)
	for _, width := range []int{4, 4, 3} { // optional mono, stereo and matrix mixdowns
		if read(1) != 0 {
			bit += width
		}
	}
	channels := 0
	for range elements {
		channels += 1 + read(1) // single channel or pair
		bit += 4                // element_tag_select
	}
	bit += 4*(lfe+assoc) + 5*coupled
	comment := (bit + 7) / 8
	if comment >= len(data) || int(data[comment]) > len(data)-comment-1 {
		return false, false
	}
	return channels == 7 && lfe == 1, true
}
