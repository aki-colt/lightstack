package main

import (
	"strings"

	"github.com/aki-colt/lightstack/internal/subtitle"
	"github.com/aki-colt/lightstack/internal/wire"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type subtitleViewport struct{ x, y, w, h float32 }

func fitVideo(w, h float32, vw, vh int) subtitleViewport {
	if vw <= 0 || vh <= 0 {
		return subtitleViewport{0, 0, w, h}
	}
	scale := min(w/float32(vw), h/float32(vh))
	width, height := float32(vw)*scale, float32(vh)*scale
	return subtitleViewport{(w - width) / 2, (h - height) / 2, width, height}
}

func (p *subtitlePicker) overlay(pos int64, movie *ui.VideoPlayer, w, h float32, legacy []wire.Cue) {
	t := p.tracks.Get()
	if t != nil {
		legacy = t.Cues
		if t.Script != nil {
			vw, vh := movie.Size()
			drawASS(t.Script, pos, fitVideo(w, h, vw, vh))
			return
		}
	} else if p.warning.Get() == "" {
		return
	}
	for _, c := range legacy {
		if c.Start <= pos && pos < c.End {
			ui.Column().Style(s.Position(s.Absolute), s.Bottom(18), full, s.Align(s.Center)).Children(func() {
				ui.Text(c.Text).Style(s.TextColor(s.RGB(255, 255, 255)), s.FontSize(19), s.Padding(5), s.Background(s.RGBA(0, 0, 0, 0.75)))
			})
			break
		}
	}
}

func drawASS(script *subtitle.Script, ms int64, v subtitleViewport) {
	if v.h <= 0 || v.w <= 0 || script.Width <= 0 || script.Height <= 0 {
		return
	}
	sx, sy := v.w/float32(script.Width), v.h/float32(script.Height)
	var offsets [10]float32
	for _, l := range script.At(ms) {
		align := min(9, max(1, l.Align))
		col, row := (align-1)%3, (align-1)/3
		size := min(float32(104), max(float32(9), float32(l.Size)*sy))
		x := []float32{float32(l.Left) * sx, v.w / 2, v.w - float32(l.Right)*sx}[col]
		y := []float32{v.h - float32(l.Vertical)*sy, v.h / 2, float32(l.Vertical) * sy}[row]
		if l.Positioned {
			x = float32(l.X) * sx
			y = float32(l.Y) * sy
		} else {
			if row == 0 {
				y -= offsets[align]
			} else {
				y += offsets[align]
			}
			offsets[align] += float32(1+strings.Count(l.Text, "\n")) * size * 1.15
		}
		alpha := float32(1)
		if l.FadeIn > 0 {
			alpha = min(alpha, float32(ms-l.Start)/float32(l.FadeIn))
		}
		if l.FadeOut > 0 {
			alpha = min(alpha, float32(l.End-ms)/float32(l.FadeOut))
		}
		paint := func(dx, dy float32, rgb int) {
			tint := s.RGBA(uint8(rgb>>16), uint8(rgb>>8), uint8(rgb), alpha)
			el := ui.Text(l.Text).Style(s.Position(s.Absolute), s.Left(v.x+x+dx), s.Top(v.y+y+dy), s.TranslatePercent(float32(-50*col), float32(-100+50*row)), s.MaxWidth(v.w), s.FontSize(size), s.Italic(l.Italic), s.TextColor(tint), s.LineHeight(1.12))
			if col == 1 {
				el.Style(s.TextAlign(s.Center))
			} else if col == 2 {
				el.Style(s.TextAlign(s.End))
			}
			if l.Font != "" {
				el.Style(s.Font(l.Font))
			}
			if l.Bold {
				el.Style(s.FontWeight(s.Bold))
			}
		}
		if l.Shadow > 0 {
			d := min(8, float32(l.Shadow)*sy)
			paint(d, d, 0)
		}
		if l.Outline > 0 {
			b := min(6, max(0.75, float32(l.Outline)*sy))
			for _, d := range [][2]float32{{-1, 0}, {1, 0}, {0, -1}, {0, 1}, {-.7, -.7}, {-.7, .7}, {.7, -.7}, {.7, .7}} {
				paint(b*d[0], b*d[1], l.Border)
			}
		}
		paint(0, 0, l.Color)
	}
}
