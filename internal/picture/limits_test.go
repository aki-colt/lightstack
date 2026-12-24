package picture

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/gif"
	"testing"
)

// Hand-encoded VP8L. Each channel has one Huffman symbol for a solid 4x2 tile.
const tileWebP = "RIFF\x18\x00\x00\x00WEBPVP8L\x0c\x00\x00\x00\x2f\x03\x40\x00\x00\xa8\x6f\x8d\x4a\xd6\xff\x00"

func TestStaticContainers(t *testing.T) {
	tile := image.NewPaletted(image.Rect(0, 0, 4, 2), color.Palette{color.Black, color.White})
	var single, animated bytes.Buffer
	if err := gif.Encode(&single, tile, nil); err != nil {
		t.Fatal(err)
	}
	if err := gif.EncodeAll(&animated, &gif.GIF{Image: []*image.Paletted{tile, tile}, Delay: []int{1, 1}}); err != nil {
		t.Fatal(err)
	}
	webp := []byte(tileWebP)
	// A valid VP8X header followed by the static image.
	extended := append([]byte("RIFF\x2a\x00\x00\x00WEBPVP8X\x0a\x00\x00\x00\x00\x00\x00\x00\x03\x00\x00\x01\x00\x00"), webp[12:]...)
	for _, b := range [][]byte{single.Bytes(), webp, extended} {
		ext := ".webp"
		if b[0] == 'G' {
			ext = ".gif"
		}
		if !Valid(b) || !Matches(b, ext) {
			t.Fatalf("invalid static picture %x", b)
		}
		for n := 0; n < len(b); n++ {
			if Matches(b[:n], ext) {
				t.Fatalf("accepted truncation at %d/%d", n, len(b))
			}
		}
	}
	animation := bytes.Clone(extended)
	animation[20] = 2
	chunk := append(bytes.Clone(webp), []byte("ANMF\x00\x00\x00\x00")...)
	binary.LittleEndian.PutUint32(chunk[4:], uint32(len(chunk)-8))
	huge := bytes.Clone(single.Bytes())
	binary.LittleEndian.PutUint16(huge[6:], 8193)
	for _, b := range [][]byte{animated.Bytes(), animation, chunk, huge} {
		if Valid(b) || Matches(b, ".gif") || Matches(b, ".webp") {
			t.Fatalf("accepted animated or oversized image %x", b)
		}
	}
}

func TestRejectInvalidGIFFrameOrTrailer(t *testing.T) {
	var out bytes.Buffer
	if err := gif.Encode(&out, image.NewPaletted(image.Rect(0, 0, 4, 2), color.Palette{color.Black, color.White}), nil); err != nil {
		t.Fatal(err)
	}
	b := out.Bytes()
	descriptor := bytes.IndexByte(b, 0x2c)
	if descriptor < 0 {
		t.Fatal("missing frame")
	}
	for _, off := range []int{5, 7} {
		empty := bytes.Clone(b)
		binary.LittleEndian.PutUint16(empty[descriptor+off:], 0)
		if Valid(empty) {
			t.Fatal("empty GIF frame")
		}
	}
	for _, suffix := range [][]byte{{0x21, 0xff, 0, 0x3b}, {0x21, 0xf9, 0, 0x3b}, {0x21, 0, 0, 0x3b}, {0x3b, 0}} {
		data := append(bytes.Clone(b[:len(b)-1]), suffix...)
		if Matches(data, ".gif") || Valid(data) {
			t.Fatalf("invalid GIF suffix %x", suffix)
		}
	}
}
