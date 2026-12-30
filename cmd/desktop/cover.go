package main

import (
	"container/list"
	"context"
	"github.com/aki-colt/lightstack/internal/wire"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"strings"
)

// The UI thread owns both maps. At 160x160 RGBA this retains at most
// 12.5 MiB of decoded pixel data. Never retain full-size pages.
const maxCovers = 128

var coverSlots = make(chan struct{}, 3)

type cachedCover struct {
	id     string
	bitmap *ui.Bitmap
}
type coverFlight struct {
	ctx    context.Context
	cancel context.CancelFunc
	users  int
	value  *ui.Signal[*ui.Bitmap]
}
type coverCache struct {
	order   list.List
	entries map[string]*list.Element
	pending map[string]*coverFlight
}

func (c *coverCache) reset() {
	for _, f := range c.pending {
		f.cancel()
	}
	*c = coverCache{}
}
func (c *coverCache) get(id string) *ui.Bitmap {
	if el := c.entries[id]; el != nil {
		c.order.MoveToFront(el)
		return el.Value.(cachedCover).bitmap
	}
	return nil
}
func (c *coverCache) put(id string, b *ui.Bitmap) {
	w, h := b.Size()
	if w > 160 || h > 160 {
		return
	}
	if c.entries == nil {
		c.entries = map[string]*list.Element{}
	}
	if old := c.entries[id]; old != nil {
		c.order.Remove(old)
	}
	c.entries[id] = c.order.PushFront(cachedCover{id, b})
	if c.order.Len() > maxCovers {
		last := c.order.Remove(c.order.Back()).(cachedCover)
		delete(c.entries, last.id)
	}
}
func (c *coverCache) subscribe(id string) (*coverFlight, bool) {
	if f := c.pending[id]; f != nil {
		f.users++
		return f, false
	}
	if c.pending == nil {
		c.pending = map[string]*coverFlight{}
	}
	ctx, cancel := context.WithCancel(context.Background())
	f := &coverFlight{ctx, cancel, 1, ui.NewSignal[*ui.Bitmap](nil)}
	c.pending[id] = f
	return f, true
}
func (c *coverCache) release(id string, f *coverFlight) {
	f.users--
	if f.users == 0 && c.pending[id] == f {
		delete(c.pending, id)
		f.cancel()
	}
}
func (x *screen) workCover(it wire.Item) {
	id := it.CoverID
	if id == "" {
		return
	}
	show := func(b *ui.Bitmap) {
		ui.Image(b).Fit(ui.Contain).Style(x.styles().Cover()).Label(it.Title + tr("connections.cover"))
	}
	if b := x.covers.get(id); b != nil {
		show(b)
		return
	}
	f, start := x.covers.subscribe(id)
	ui.OnCleanup(func() { x.covers.release(id, f) })
	if start {
		api, owner := x.api, x.context
		go func() {
			select {
			case coverSlots <- struct{}{}:
			case <-f.ctx.Done():
				return
			}
			defer func() { <-coverSlots }()
			r, err := api.Run(f.ctx, wire.Command{Op: "thumbnail", Item: id})
			if f.ctx.Err() != nil {
				return
			}
			owner.Post(func() {
				if x.covers.pending[id] != f {
					return
				}
				delete(x.covers.pending, id)
				defer f.cancel()
				if err != nil {
					return
				}
				if b, e := pageBitmap(r); e == nil {
					x.covers.put(id, b)
					f.value.Set(b)
				}
			})
		}()
	}
	ui.Box().Style(s.Width(54), s.Height(68), s.Background(wash)).Children(func() {
		ui.Dynamic(func() {
			if b := f.value.Get(); b != nil {
				show(b)
			}
		})
	})
}
func (x *screen) workTitle(it wire.Item, label string) {
	x.workCover(it)
	ui.Column().Style(s.Grow(1), s.MinWidth(120), s.Gap(3)).Children(func() {
		ui.Text(it.Title).Style(x.styles().Title(false), s.TextColor(ink), s.MaxLines(2))
		line := []string{label}
		for _, part := range []string{it.Author, it.Tags} {
			if part != "" {
				line = append(line, part)
			}
		}
		ui.Text(strings.Join(line, "   ·   ")).Style(s.TextColor(accent), s.FontSize(13), s.MaxLines(2))
	})
}
