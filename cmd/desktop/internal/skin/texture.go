package skin

import (
	"bytes"
	"image"
	"image/draw"
	"image/png"

	"github.com/aki-colt/lightstack/internal/addons"
	"github.com/egoist/mygo/ui"
)

type texture struct {
	spec   addons.Texture
	bitmap *ui.Bitmap
}

// Cache alpha-adjusted artwork for this installation only. A sheet has at
// most sixteen distinct fills, each decoded from a validated small PNG.
func (r Resolver) texture(spec addons.Texture) *texture {
	if t, ok := r.cache.textures[spec]; ok {
		return t
	}
	data := r.current.Sheet.Images[spec.Image]
	if data == nil {
		data = r.current.Icons[spec.Image]
	}
	src, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	dst := image.NewNRGBA(src.Bounds())
	draw.Draw(dst, dst.Bounds(), src, image.Point{}, draw.Src)
	for i := 3; i < len(dst.Pix); i += 4 {
		dst.Pix[i] = byte(int(dst.Pix[i]) * spec.Opacity / 100)
	}
	t := &texture{spec, ui.NewBitmap(dst)}
	r.cache.textures[spec] = t
	return t
}

func (t *texture) visible(box ui.Rect) bool {
	return box.W > 2 && box.H > 2 && box.W >= float32(t.spec.MinWidth)
}

func (t *texture) draw(p *ui.Painter, box ui.Rect, radius float32) {
	if !t.visible(box) {
		return
	}
	box.X++
	box.Y++
	box.W -= 2
	box.H -= 2
	dst := box
	if t.spec.Fit != "stretch" {
		w, h := t.bitmap.Size()
		sx, sy := box.W/float32(w), box.H/float32(h)
		scale := min(sx, sy)
		if t.spec.Fit == "cover" {
			scale = max(sx, sy)
		}
		dst.W, dst.H = scale*float32(w), scale*float32(h)
		dst.Y += (box.H - dst.H) / 2
		switch t.spec.Align {
		case "left":
		case "right":
			dst.X += box.W - dst.W
		default:
			dst.X += (box.W - dst.W) / 2
		}
	}
	p.Clip(box, radius, func() { p.Image(t.bitmap, dst, ui.FillBox) })
}
