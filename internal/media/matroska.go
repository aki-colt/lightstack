package media

import (
	"io"
	"math"
)

// This profile accepts one finite segment, without linked segments, ordered
// chapters, attachments or encoded tracks. It does not decode video frames.
type matroska struct {
	webm       bool
	duration   int64
	tracks     map[uint64]bool // Track number to whether the track carries video.
	videoBlock bool
}

func matroskaDuration(r io.ReaderAt, size int64, webm bool) int64 {
	file := ebmlElement{ebmlReader: &ebmlReader{src: r, remaining: 4_000_000}, end: size}
	m := matroska{webm: webm, tracks: make(map[uint64]bool)}
	doc := "matroska"
	if webm {
		doc = "webm"
	}
	header, segment := false, false
	ok := file.children(func(e ebmlElement) bool {
		switch e.id {
		case 0x1a45dfa3: // EBML
			if header || e.end-e.start > 4096 {
				return false
			}
			return e.children(func(h ebmlElement) bool {
				switch h.id {
				case 0x4282: // DocType
					if header || h.text() != doc {
						return false
					}
					header = true
				case 0x42f7, 0x42f2, 0x42f3, 0x4285:
					v, ok := h.number()
					if !ok || v == 0 {
						return false
					}
					switch h.id {
					case 0x42f7:
						return v == 1
					case 0x42f3:
						return v <= 8
					default:
						return v <= 4
					}
				}
				return true
			}) && header
		case 0x18538067: // Segment
			if !header || segment {
				return false
			}
			segment = true
			return e.children(m.segmentElement)
		default:
			return false
		}
	})
	if !ok || !m.videoBlock {
		return 0
	}
	return m.duration
}

func (m *matroska) segmentElement(e ebmlElement) bool {
	switch e.id {
	case 0xec, 0xbf, 0x114d9b74, 0x1c53bb6b, 0x1254c367: // Void, CRC, seek index, cues and tags.
		return true
	case 0x1549a966: // Info
		return m.duration == 0 && m.readInfo(e)
	case 0x1654ae6b: // Tracks
		if len(m.tracks) > 0 {
			return false
		}
		return e.children(func(t ebmlElement) bool {
			return t.id == 0xec || t.id == 0xbf || t.id == 0xae && m.readTrack(t)
		}) && len(m.tracks) > 0
	case 0x1f43b675: // Cluster
		if len(m.tracks) == 0 || m.duration == 0 {
			return false
		}
		timestamp := false
		return e.children(func(c ebmlElement) bool {
			switch c.id {
			case 0xe7:
				if timestamp {
					return false
				}
				_, timestamp = c.number()
				return timestamp
			case 0xa3:
				return m.block(c)
			case 0xa0:
				found := false
				return c.children(func(g ebmlElement) bool {
					switch g.id {
					case 0xa1:
						if found {
							return false
						}
						found = true
						return m.block(g)
					case 0x9b, 0xfb, 0xfa, 0x75a2, 0x9a, 0xbf, 0xec:
						return true
					default:
						return false
					}
				}) && found
			case 0xec, 0xbf, 0xa7, 0xab:
				return true
			default:
				return false
			}
		}) && timestamp
	default:
		return false
	}
}

func (m *matroska) readInfo(e ebmlElement) bool {
	scale := uint64(1_000_000)
	var ticks float64
	hasScale := false
	ok := e.children(func(c ebmlElement) bool {
		switch c.id {
		case 0x2ad7b1: // TimestampScale in nanoseconds.
			if hasScale {
				return false
			}
			scale, hasScale = c.number()
			return hasScale && scale != 0
		case 0x4489: // Duration in segment ticks.
			v, valid := c.number()
			if !valid || ticks != 0 {
				return false
			}
			switch c.end - c.start {
			case 4:
				ticks = float64(math.Float32frombits(uint32(v)))
			case 8:
				ticks = math.Float64frombits(v)
			default:
				return false
			}
			return ticks > 0
		case 0x3cb923, 0x3c83ab, 0x3eb923, 0x3e83bb, 0x4444, 0x6924: // Segment links and chapter translations.
			return false
		}
		return true
	})
	ms := ticks * float64(scale) / 1e6
	if !ok || !(ms >= 1 && ms <= 7*24*3600*1000) {
		return false
	}
	m.duration = int64(ms)
	return true
}

func (m *matroska) readTrack(e ebmlElement) bool {
	if len(m.tracks) >= 32 {
		return false
	}
	var number, kind uint64
	var codec string
	video := false
	ok := e.children(func(c ebmlElement) bool {
		switch c.id {
		case 0xd7, 0x83:
			v, valid := c.number()
			if !valid || v == 0 {
				return false
			}
			if c.id == 0xd7 {
				if number != 0 {
					return false
				}
				number = v
			} else {
				if kind != 0 {
					return false
				}
				kind = v
			}
		case 0x86:
			if codec != "" {
				return false
			}
			codec = c.text()
			return codec != ""
		case 0xe0:
			if video {
				return false
			}
			video = true
			return videoDimensions(c)
		case 0x6d80, 0xe2, 0x7446, 0x6624, 0xc0, 0xc1, 0xc4, 0xc6, 0xc7, 0x3a9697:
			// ContentEncodings includes encryption. Virtual tracks and links are unsupported.
			return false
		}
		return true
	})
	if _, duplicate := m.tracks[number]; !ok || duplicate || number == 0 || video != (kind == 1) {
		return false
	}
	switch kind {
	case 1:
		switch codec {
		case "V_VP8", "V_VP9", "V_AV1":
		case "V_MPEG4/ISO/AVC", "V_MPEGH/ISO/HEVC", "V_MPEG4/ISO/ASP", "V_MPEG2":
			if m.webm {
				return false
			}
		default:
			return false
		}
	case 2:
		switch codec {
		case "A_OPUS", "A_VORBIS":
		case "A_AAC", "A_AC3", "A_EAC3", "A_FLAC", "A_MPEG/L3", "A_DTS":
			if m.webm {
				return false
			}
		default:
			return false
		}
	case 17:
		if m.webm || codec != "S_TEXT/UTF8" && codec != "S_TEXT/ASS" {
			return false
		}
	default:
		return false
	}
	m.tracks[number] = video
	return true
}

func videoDimensions(e ebmlElement) bool {
	var width, height bool
	return e.children(func(c ebmlElement) bool {
		if c.id != 0xb0 && c.id != 0xba {
			return true
		}
		v, valid := c.number()
		if !valid || v == 0 || v > 16384 {
			return false
		}
		if c.id == 0xb0 {
			if width {
				return false
			}
			width = true
		} else {
			if height {
				return false
			}
			height = true
		}
		return true
	}) && width && height
}

func (m *matroska) block(e ebmlElement) bool {
	track, n := vint(e.prefix, false)
	video, known := m.tracks[track]
	// Track, signed timecode, flags, and at least one byte of frame data.
	// Laced blocks use a second framing format and are not accepted here.
	if !known || n == 0 || len(e.prefix) <= n+3 || e.prefix[n+2]&0x06 != 0 {
		return false
	}
	if video {
		m.videoBlock = true
	}
	return true
}
