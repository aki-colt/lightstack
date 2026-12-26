package media

import (
	"bufio"
	"encoding/binary"
	"io"
	"path/filepath"
	"strings"
)

// VideoMIME maps a supported lower-case extension to its streaming type.
func VideoMIME(ext string) string {
	switch ext {
	case ".webm":
		return "video/webm"
	case ".mkv":
		return "video/matroska"
	case ".mov":
		return "video/quicktime"
	case ".mp4", ".m4v":
		return "video/mp4"
	}
	return ""
}

// VideoContentType derives the type from the indexed filename, never a request parameter.
func (l *Library) VideoContentType(id string) string {
	if _, x, ok := l.lookup(id); ok {
		ext := strings.ToLower(filepath.Ext(x.name))
		switch x.item.Kind {
		case "video":
			return VideoMIME(ext)
		case "audio":
			return audioMIME(ext)
		}
	}
	return "application/octet-stream"
}

func movieDuration(r io.ReaderAt, size int64, ext string, strict bool) int64 {
	switch ext {
	case ".webm", ".mkv":
		return matroskaDuration(r, size, ext == ".webm")
	}
	ms := durationMS(r, size)
	if ms <= 0 || (strict || ext != ".mp4") && !validISO(r, size, ext == ".mov") {
		return 0
	}
	return ms
}

func validMovie(r io.ReaderAt, size int64) bool {
	return validISO(r, size, false)
}

// Protected, fragmented and reference movies are outside this profile.
func unsupportedBox(name string) bool {
	switch name {
	case "moof", "mvex", "pssh", "rmra", "rmda", "rdrf", "sinf", "senc", "cmov":
		return true
	}
	return false
}

// Require a unique child and inspect all siblings. A second data reference
// must never be able to override the one checked by the importer.
func uniqueChild(r *io.SectionReader, name string) *io.SectionReader {
	var out *io.SectionReader
	if r == nil || !scanBoxes(r, func(kind string, b *io.SectionReader) bool {
		if kind == name {
			if out != nil {
				return false
			}
			out = b
		}
		return !unsupportedBox(kind)
	}) {
		return nil
	}
	return out
}

// Require a self-contained movie and all declared video chunks inside mdat.
// Container validation does not guarantee codec support on every player.
func validISO(r io.ReaderAt, size int64, quickTime bool) bool {
	var movie, data *io.SectionReader
	first := true
	if !scanBoxes(io.NewSectionReader(r, 0, size), func(name string, b *io.SectionReader) bool {
		if first {
			first = false
			return name == "ftyp" && movieBrand(b, quickTime)
		}
		switch name {
		case "ftyp":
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
		return !unsupportedBox(name)
	}) || movie == nil || data == nil {
		return false
	}
	_, start, length := data.Outer()
	found, header := false, false
	tracks := 0
	ok := scanBoxes(movie, func(name string, body *io.SectionReader) bool {
		if unsupportedBox(name) {
			return false
		}
		if name == "mvhd" {
			if header {
				return false
			}
			header = true
			return true
		}
		if name != "trak" {
			return true
		}
		tracks++
		if tracks > 32 {
			return false
		}
		mdia := uniqueChild(body, "mdia")
		handler := uniqueChild(mdia, "hdlr")
		minf := uniqueChild(mdia, "minf")
		if handler == nil || minf == nil || !selfContained(minf) {
			return false
		}
		var kind [4]byte
		if _, err := handler.ReadAt(kind[:], 8); err != nil {
			return false
		}
		table := uniqueChild(minf, "stbl")
		if string(kind[:]) == "vide" {
			if !videoSamples(table, uint64(start), uint64(length)) {
				return false
			}
			found = true
		} else if !clearTrack(string(kind[:]), uniqueChild(table, "stsd")) {
			return false
		}
		return true
	})
	return ok && found && header
}

// Non-video sample descriptions can also carry encrypted data. Validate
// the sample entry type and its data-reference index for every such track.
func clearTrack(kind string, desc *io.SectionReader) bool {
	if desc == nil {
		return false
	}
	var b [8]byte
	if _, err := desc.ReadAt(b[:], 0); err != nil {
		return false
	}
	count := binary.BigEndian.Uint32(b[4:])
	if count == 0 || count > 32 {
		return false
	}
	return scanBoxes(io.NewSectionReader(desc, 8, desc.Size()-8), func(name string, body *io.SectionReader) bool {
		if count == 0 {
			return false
		}
		count--
		_, err := body.ReadAt(b[:], 0)
		if err != nil || binary.BigEndian.Uint16(b[6:]) != 1 {
			return false
		}
		switch kind {
		case "soun":
			return clearAudioEntry(name, body)
		case "text", "sbtl", "subt":
			if name == "tx3g" && body.Size() >= 38 {
				return clearExtensions(body, 38, false)
			}
			return name == "wvtt" && clearExtensions(body, 8, false)
		case "tmcd":
			return name == "tmcd" && body.Size() >= 26 && clearExtensions(body, 26, false)
		}
		return false
	}) && count == 0
}

// AudioSampleEntry has a 28-byte base. QuickTime adds a packet layout
// in version 1 and a 64-byte sound description body in version 2.
func clearAudioEntry(name string, body *io.SectionReader) bool {
	switch name {
	case "mp4a", "ac-3", "ec-3", "Opus", "fLaC", "alac", "lpcm", "sowt", "twos", "in24", "in32", "fl32", "fl64", ".mp3":
	default:
		return false
	}
	var b [2]byte
	if _, err := body.ReadAt(b[:], 8); err != nil {
		return false
	}
	var size int64
	switch binary.BigEndian.Uint16(b[:]) {
	case 0:
		size = 28
	case 1:
		size = 44
	case 2:
		var length [4]byte
		if _, err := body.ReadAt(length[:], 28); err != nil || binary.BigEndian.Uint32(length[:]) != 72 {
			return false
		}
		size = 64
	default:
		return false
	}
	return clearExtensions(body, size, true)
}

// QuickTime may wrap its audio codec configuration in one wave box.
func clearExtensions(body *io.SectionReader, start int64, allowWave bool) bool {
	if body.Size() < start {
		return false
	}
	return scanBoxes(io.NewSectionReader(body, start, body.Size()-start), func(name string, b *io.SectionReader) bool {
		if name == "wave" {
			return allowWave && clearExtensions(b, 0, false)
		}
		return !unsupportedBox(name)
	})
}

func movieBrand(r *io.SectionReader, quickTime bool) bool {
	if r.Size() < 8 || r.Size() > 1024 || r.Size()%4 != 0 {
		return false
	}
	var data [1024]byte
	if _, err := r.ReadAt(data[:r.Size()], 0); err != nil {
		return false
	}
	if quickTime || string(data[:4]) == "qt  " {
		return quickTime && string(data[:4]) == "qt  "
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
	dinf := uniqueChild(minf, "dinf")
	ref := uniqueChild(dinf, "dref")
	if ref == nil || ref.Size() != 20 {
		return false
	}
	var b [20]byte
	_, err := ref.ReadAt(b[:], 0)
	return err == nil && binary.BigEndian.Uint32(b[4:]) == 1 && binary.BigEndian.Uint32(b[8:]) == 12 &&
		string(b[12:16]) == "url " && binary.BigEndian.Uint32(b[16:]) == 1
}

func videoSamples(table *io.SectionReader, start, length uint64) bool {
	// Both offset representations share one slot. Reject duplicate boxes
	// even when a competing representation is also present.
	var desc, sizes, times, runs, offsets *io.SectionReader
	var width int
	if table == nil || !scanBoxes(table, func(name string, b *io.SectionReader) bool {
		var slot **io.SectionReader
		switch name {
		case "stsd":
			slot = &desc
		case "stsz":
			slot = &sizes
		case "stts":
			slot = &times
		case "stsc":
			slot = &runs
		case "stco":
			slot, width = &offsets, 4
		case "co64":
			slot, width = &offsets, 8
		case "stz2":
			return false
		default:
			return !unsupportedBox(name)
		}
		if *slot != nil {
			return false
		}
		*slot = b
		return true
	}) || desc == nil || sizes == nil || times == nil || runs == nil || offsets == nil {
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
	if !clearExtensions(desc, 94, false) {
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
	if !sampleTimes(times, count) {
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
	return s.validChunks(runs, chunks)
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
