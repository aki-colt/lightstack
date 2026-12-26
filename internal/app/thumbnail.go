package app

import (
	"bytes"
	"context"
	"image"
	"image/jpeg"

	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
	"golang.org/x/image/draw"
)

func (a *App) thumbnail(ctx context.Context, it wire.Item) (wire.Reply, error) {
	var r wire.Reply
	if it.Kind != "image" && it.Kind != "comic" {
		return r, store.ErrInvalid
	}
	if e := reserveMedia(ctx); e != nil {
		return r, e
	}
	defer func() { <-mediaSlots }()
	d, e := a.Media.Detail(it.ID, 0)
	if e != nil {
		return r, e
	}
	src, _, e := image.Decode(bytes.NewReader(d.Picture))
	if e != nil {
		return r, store.ErrInvalid
	}
	b := src.Bounds()
	scale := max(1, max(b.Dx(), b.Dy()))
	dst := image.NewRGBA(image.Rect(0, 0, max(1, b.Dx()*160/scale), max(1, b.Dy()*160/scale)))
	draw.ApproxBiLinear.Scale(dst, dst.Bounds(), src, b, draw.Src, nil)
	var buf bytes.Buffer
	if e = jpeg.Encode(&buf, dst, nil); e != nil {
		return r, e
	}
	r.Picture = buf.Bytes()
	return r, ctx.Err()
}
