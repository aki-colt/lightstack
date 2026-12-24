package picture

import "encoding/binary"

// Count image descriptors without expanding additional frames. GIF image
// data and extensions consist of length-prefixed blocks terminated by zero.
func singleGIF(b []byte) bool {
	if len(b) < 13 {
		return false
	}
	i := 13 + paletteBytes(b[10])
	seen := false
	for i < len(b) {
		switch b[i] {
		case 0x3b:
			return seen && i+1 == len(b)
		case 0x21:
			i += 2 // Extension introducer and label.
		case 0x2c:
			if seen || i+10 > len(b) {
				return false
			}
			seen = true
			i += 10 + paletteBytes(b[i+9]) + 1 // Descriptor, optional palette, LZW code size.
		default:
			return false
		}
		for i < len(b) {
			size := int(b[i])
			i += 1 + size
			if size == 0 {
				break
			}
		}
	}
	return false
}

func paletteBytes(flags byte) int {
	if flags&0x80 == 0 {
		return 0
	}
	return 6 << (flags & 7)
}

// Walk RIFF chunks because a static decoder can stop at the first image.
// The input is already bounded by MaxBytes and recognized as WebP.
func singleWebP(b []byte) bool {
	if len(b) < 12 || binary.LittleEndian.Uint32(b[4:]) != uint32(len(b)-8) {
		return false
	}
	b = b[12:]
	seen := false
	for len(b) > 0 {
		if len(b) < 8 {
			return false
		}
		n := binary.LittleEndian.Uint32(b[4:])
		if n > uint32(len(b)-8) {
			return false
		}
		switch string(b[:4]) {
		case "ANIM", "ANMF":
			return false
		case "VP8X":
			if n != 10 || b[8]&2 != 0 || seen {
				return false
			}
		case "VP8 ", "VP8L":
			if seen {
				return false
			}
			seen = true
		}
		size := 8 + int(n) + int(n&1)
		if size > len(b) {
			return false
		}
		b = b[size:]
	}
	return seen
}
