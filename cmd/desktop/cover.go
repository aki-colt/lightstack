package main

import (
	"context"
	"github.com/aki-colt/lightstack/internal/wire"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"strings"
)

var coverSlots = make(chan struct{}, 3)

func (x *screen) workCover(it wire.Item) {
	if it.CoverID != "" {
		bitmap := ui.NewSignal[*ui.Bitmap](nil)
		ctx, stop := context.WithCancel(context.Background())
		ui.OnCleanup(stop)
		api := x.api
		go func() {
			select {
			case coverSlots <- struct{}{}:
			case <-ctx.Done():
				return
			}
			defer func() { <-coverSlots }()
			r, err := api.Run(ctx, wire.Command{Op: "thumbnail", Item: it.CoverID})
			if err != nil || ctx.Err() != nil {
				return
			}
			x.context.Post(func() {
				if ctx.Err() == nil {
					if b, e := pageBitmap(r); e == nil {
						bitmap.Set(b)
					}
				}
			})
		}()
		ui.Dynamic(func() {
			if b := bitmap.Get(); b != nil {
				ui.Image(b).Fit(ui.Contain).Style(s.Width(54), s.Height(68)).Label(it.Title + " 封面")
			}
		})
	}
}
func (x *screen) workTitle(it wire.Item, label string) {
	x.workCover(it)
	ui.Column().Style(s.Grow(1), s.MinWidth(120), s.Gap(3)).Children(func() {
		ui.Text(it.Title).Style(s.FontSize(17), s.TextColor(ink), s.MaxLines(2))
		line := []string{label}
		for _, part := range []string{it.Author, it.Tags} {
			if part != "" {
				line = append(line, part)
			}
		}
		ui.Text(strings.Join(line, "   ·   ")).Style(s.TextColor(accent), s.FontSize(13), s.MaxLines(2))
	})
}
