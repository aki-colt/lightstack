package main

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"testing"

	"github.com/aki-colt/lightstack/internal/wire"
)

func TestStaticBitmaps(t *testing.T) {
	// Hand-encoded 4x2 VP8L image.
	webp := []byte("RIFF\x18\x00\x00\x00WEBPVP8L\x0c\x00\x00\x00\x2f\x03\x40\x00\x00\xa8\x6f\x8d\x4a\xd6\xff\x00")
	tile := image.NewPaletted(image.Rect(0, 0, 4, 2), color.Palette{color.Black, color.White})
	var single, animated bytes.Buffer
	if err := gif.Encode(&single, tile, nil); err != nil {
		t.Fatal(err)
	}
	if err := gif.EncodeAll(&animated, &gif.GIF{Image: []*image.Paletted{tile, tile}, Delay: []int{1, 1}}); err != nil {
		t.Fatal(err)
	}
	for _, data := range [][]byte{webp, single.Bytes()} {
		bitmap, err := pageBitmap(wire.Reply{Detail: wire.Detail{Picture: data}})
		if err != nil {
			t.Fatal(err)
		}
		if w, h := bitmap.Size(); w != 4 || h != 2 {
			t.Fatal(w, h)
		}
	}
	if _, err := pageBitmap(wire.Reply{Detail: wire.Detail{Picture: animated.Bytes()}}); err == nil {
		t.Error("animation flattened")
	}
}
