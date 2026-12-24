// Package picture bounds bitmap allocation on both sides of the wire.
package picture

import (
	"bytes"
	"image"
	_ "image/jpeg"
	_ "image/png"
)

const MaxBytes = 8 << 20

func Valid(b []byte) bool {
	if len(b) == 0 || len(b) > MaxBytes {
		return false
	}
	c, kind, e := image.DecodeConfig(bytes.NewReader(b))
	return e == nil && (kind == "png" || kind == "jpeg") && c.Width > 0 && c.Height > 0 && c.Width <= 8192 && c.Height <= 8192 && c.Width*c.Height <= 12_000_000
}
