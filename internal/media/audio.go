package media

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/aki-colt/lightstack/internal/metadata"
	"github.com/aki-colt/lightstack/internal/paths"
)

// AudioMIME returns the playback type for a supported lowercase extension.
func AudioMIME(ext string) string { return audioMIME(ext) }

func audioMIME(ext string) string {
	switch ext {
	case ".mp3":
		return "audio/mpeg"
	case ".flac":
		return "audio/flac"
	case ".wav":
		return "audio/wav"
	case ".m4a":
		return "audio/mp4"
	case ".aac":
		return "audio/aac"
	case ".ogg", ".oga", ".opus":
		return "audio/ogg"
	}
	return ""
}

func (l *Library) inspectAudio(ctx context.Context, name, ext string, info os.FileInfo) (file, error) {
	return l.inspectAudioMetered(ctx, name, ext, info, nil)
}
func (l *Library) inspectAudioMetered(ctx context.Context, name, ext string, info os.FileInfo, meter *scanMeter) (file, error) {
	if err := ctx.Err(); err != nil {
		return file{}, err
	}
	if audioMIME(ext) == "" || ext != strings.ToLower(filepath.Ext(name)) || info == nil || !info.Mode().IsRegular() || info.Size() == 0 {
		return file{}, nil
	}
	f, err := l.root.Open(name)
	if err != nil {
		return file{}, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return file{}, err
	}
	if !st.Mode().IsRegular() || !os.SameFile(info, st) || st.Size() != info.Size() || !st.ModTime().Equal(info.ModTime()) {
		return file{}, fs.ErrInvalid
	}
	if l.isPrivate(st) {
		return file{}, paths.ErrPrivate
	}
	changed := changeTime(f, st)
	// A scan-only version needs a change clock. Never fall back to reading the whole file.
	if changed == 0 {
		return file{}, nil
	}
	var source io.ReaderAt = checkedReader{ctx, f}
	if meter != nil {
		source = scanReader{source, meter, false}
	}
	ms, ok := audioHeader(source, st.Size(), ext)
	if !ok {
		return file{}, ctx.Err()
	}
	version := fmt.Sprintf("audio-v1\x00%s\x00%s\x00%d\x00%d\x00%d", l.scope, filepath.ToSlash(name), st.Size(), st.ModTime().UnixNano(), changed)
	meta := metadata.Parse(name)
	if meta.Title == "" {
		meta.Title = strings.TrimSuffix(filepath.Base(name), filepath.Ext(name))
	}
	item := Item{ID: versionID(version), Kind: "audio", Title: meta.Title, Year: meta.Year, DurationMS: ms}
	x := file{key: identity(f, st), item: item, name: name, info: st, changed: changed}
	if !x.matches(f) {
		return file{}, fs.ErrInvalid
	}
	return x, ctx.Err()
}

// Probe bounded headers only. Leave unknown duration to the player.
func audioHeader(r io.ReaderAt, size int64, ext string) (int64, bool) {
	var b [64]byte
	n, _ := r.ReadAt(b[:], 0)
	if n < 12 {
		return 0, false
	}
	be, le := binary.BigEndian, binary.LittleEndian
	switch ext {
	case ".mp3", ".aac":
		var offset int64
		if string(b[:3]) == "ID3" {
			if b[3] < 2 || b[3] > 4 {
				return 0, false
			}
			for _, v := range b[6:10] {
				if v >= 128 {
					return 0, false
				}
				offset = offset*128 + int64(v)
			}
			offset += 10
			if b[3] == 4 && b[5]&16 != 0 {
				offset += 10
			}
			if _, err := r.ReadAt(b[:7], offset); err != nil {
				return 0, false
			}
		}
		if ext == ".aac" {
			frame := int64(b[3]&3)<<11 | int64(b[4])<<3 | int64(b[5]>>5)
			return 0, b[0] == 255 && b[1]&0xf6 == 0xf0 && (b[2]>>2)&15 < 13 && frame > 7 && frame <= size-offset
		}
		version, rate, bitrate := b[1]>>3&3, b[2]>>2&3, b[2]>>4
		if b[0] != 255 || b[1]&0xe6 != 0xe2 || version == 1 || rate == 3 || bitrate == 0 || bitrate == 15 {
			return 0, false
		}
		hz := [3]int64{44100, 48000, 32000}[rate]
		kbps := [15]int64{0, 32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320}[bitrate]
		if version != 3 {
			kbps = [15]int64{0, 8, 16, 24, 32, 40, 48, 56, 64, 80, 96, 112, 128, 144, 160}[bitrate]
			if version == 0 {
				hz /= 2
			}
		}
		return 0, 144000*kbps/hz+int64(b[2]>>1&1) <= size-offset
	case ".flac":
		if size <= 42 || string(b[:4]) != "fLaC" || be.Uint32(b[4:])&0x7fffffff != 34 || be.Uint16(b[8:]) < 16 {
			return 0, false
		}
		samples := be.Uint64(b[18:])
		hz := samples >> 44
		if hz == 0 {
			return 0, false
		}
		return int64((samples & 0xfffffffff) * 1000 / hz), true
	case ".wav":
		if string(b[:4]) != "RIFF" || string(b[8:12]) != "WAVE" || int64(le.Uint32(b[4:]))+8 != size {
			return 0, false
		}
		return waveHeader(r, size)
	case ".ogg", ".oga", ".opus":
		if n < 28 || string(b[:6]) != "OggS\x00\x02" || b[26] == 0 || b[27] < 8 {
			return 0, false
		}
		off := 27 + int64(b[26])
		if off+int64(b[27]) > size {
			return 0, false
		}
		length := b[27]
		if _, err := r.ReadAt(b[:13], off); err != nil {
			return 0, false
		}
		if string(b[:8]) == "OpusHead" {
			return 0, length >= 19 && b[9] != 0
		}
		if ext == ".opus" {
			return 0, false
		}
		vorbis := length >= 30 && string(b[:7]) == "\x01vorbis" && b[11] != 0
		flac := length >= 51 && string(b[:7]) == "\x7fFLAC\x01\x00" && string(b[9:13]) == "fLaC"
		return 0, vorbis || flac
	case ".m4a":
		if string(b[4:8]) != "ftyp" {
			return 0, false
		}
		return audioMP4(r, size)
	}
	return 0, false
}

func waveHeader(r io.ReaderAt, size int64) (int64, bool) {
	var b [16]byte
	var bytesPerSecond int64
	le := binary.LittleEndian
	off := int64(12)
	for range 64 {
		if _, err := r.ReadAt(b[:8], off); err != nil {
			break
		}
		length := int64(le.Uint32(b[4:]))
		off += 8
		if length > size-off {
			break
		}
		switch string(b[:4]) {
		case "fmt ":
			if bytesPerSecond != 0 || length < 16 {
				return 0, false
			}
			if _, err := r.ReadAt(b[:], off); err != nil || le.Uint16(b[2:]) == 0 || le.Uint32(b[4:]) == 0 {
				return 0, false
			}
			switch le.Uint16(b[:]) {
			case 1, 3, 0xfffe:
				bytesPerSecond = int64(le.Uint32(b[8:]))
			default:
				return 0, false
			}
		case "data":
			if bytesPerSecond == 0 || length == 0 {
				return 0, false
			}
			return length * 1000 / bytesPerSecond, true
		}
		off += length + length%2
	}
	return 0, false
}

// Reuse the movie validator's checks for self-contained, unencrypted audio tracks.
func audioMP4(r io.ReaderAt, size int64) (int64, bool) {
	root := io.NewSectionReader(r, 0, size)
	data := uniqueChild(root, "mdat")
	movie := uniqueChild(root, "moov")
	if data == nil || data.Size() == 0 || movie == nil {
		return 0, false
	}
	tracks := 0
	ok := scanBoxes(movie, func(kind string, body *io.SectionReader) bool {
		if kind != "trak" {
			return !unsupportedBox(kind)
		}
		tracks++
		if tracks > 16 {
			return false
		}
		mdia := uniqueChild(body, "mdia")
		handler := uniqueChild(mdia, "hdlr")
		minf := uniqueChild(mdia, "minf")
		if handler == nil || minf == nil || !selfContained(minf) {
			return false
		}
		var id [4]byte
		if _, err := handler.ReadAt(id[:], 8); err != nil || string(id[:]) != "soun" {
			return false
		}
		return clearTrack("soun", uniqueChild(uniqueChild(minf, "stbl"), "stsd"))
	})
	if !ok || tracks == 0 {
		return 0, false
	}
	return durationMS(r, size), true
}
