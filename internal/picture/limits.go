// Package picture bounds bitmap allocation on both sides of the wire.
package picture

import (
	"bytes"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	_ "golang.org/x/image/webp"
)

const MaxBytes = 8 << 20

func format(ext string) string {
	switch ext {
	case ".jpg", ".jpeg":
		return "jpeg"
	case ".png":
		return "png"
	case ".gif":
		return "gif"
	case ".webp":
		return "webp"
	}
	return ""
}

// Supported reports whether a lower-case extension can be a comic page.
func Supported(ext string) bool { return format(ext) != "" }

func Valid(b []byte) bool {
	if len(b) == 0 || len(b) > MaxBytes {
		return false
	}
	c, kind, e := image.DecodeConfig(bytes.NewReader(b))
	if e != nil || c.Width <= 0 || c.Height <= 0 || c.Width > 8192 || c.Height > 8192 || c.Width*c.Height > 12_000_000 {
		return false
	}
	switch kind {
	case "png", "jpeg":
		return true
	case "gif":
		return singleGIF(b)
	case "webp":
		return singleWebP(b)
	}
	return false
}

// Matches verifies the extension and the compressed pixels. Bound dimensions
// and reject animations before running the full decoder.
func Matches(b []byte, ext string) bool {
	if !Supported(ext) || !Valid(b) {
		return false
	}
	_, kind, err := image.Decode(bytes.NewReader(b))
	return err == nil && kind == format(ext)
}
