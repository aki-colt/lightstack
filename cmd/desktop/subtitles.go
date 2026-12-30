package main

import (
	"context"
	"errors"
	"time"

	"github.com/aki-colt/lightstack/internal/client"
	"github.com/aki-colt/lightstack/internal/wire"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type subtitlePicker struct {
	tracks  *ui.Signal[*wire.Subtitles]
	warning *ui.Signal[string]
	busy    bool
	load    func(string)
}

func (x *screen) subtitlePicker(item string) *subtitlePicker {
	p := &subtitlePicker{tracks: ui.NewSignal((*wire.Subtitles)(nil)), warning: ui.NewSignal("")}
	ctx, cancel := context.WithCancel(context.Background())
	ui.OnCleanup(cancel)
	api, host := x.api, x.context
	p.load = func(choice string) {
		if p.busy || ctx.Err() != nil {
			return
		}
		p.busy = true
		cmd := wire.Command{Op: "subtitles.list", Item: item}
		if choice != "" {
			cmd.Op = "subtitles.select"
			cmd.SubtitleID = choice
		}
		go func() {
			run, stop := context.WithTimeout(ctx, 15*time.Second)
			defer stop()
			r, err := api.Run(run, cmd)
			host.Post(func() {
				if ctx.Err() != nil {
					return
				}
				p.busy = false
				if errors.Is(err, client.ErrLogin) || errors.Is(err, client.ErrStale) {
					x.signedOut()
					return
				}
				if err != nil || r.Subtitles == nil {
					p.warning.Set(tr("subs.failed"))
					return
				}
				t := r.Subtitles
				p.tracks.Set(t)
				msg := ""
				if t.Unavailable {
					msg = tr("subs.unavailable")
				} else if t.Script != nil && t.Script.Partial {
					msg = tr("subs.partial")
				}
				p.warning.Set(msg)
			})
		}()
	}
	p.load("")
	return p
}

func (p *subtitlePicker) menu(m *ui.Menu) {
	t := p.tracks.Peek()
	if msg := p.warning.Peek(); msg != "" {
		m.Item(msg).Disabled(true)
	}
	if t != nil {
		add := func(menu *ui.Menu, label, key string) {
			menu.Item(label).Checked(t.Choice == key).OnClick(func() { p.load(key) })
		}
		add(m, tr("subs.auto"), "auto")
		add(m, tr("subs.off"), "off")
		if len(t.Tracks) > 0 {
			m.Separator()
		}
		var other []wire.SubtitleTrack
		for _, track := range t.Tracks {
			if track.Matched || track.ID == t.Active {
				add(m, track.Name, track.ID)
			} else {
				other = append(other, track)
			}
		}
		if len(other) > 0 {
			m.Submenu(tr("subs.more"), func(next *ui.Menu) {
				for _, track := range other {
					add(next, track.Name, track.ID)
				}
			})
		}
		if t.Truncated {
			m.Item(tr("subs.limited")).Disabled(true)
		}
		m.Separator()
	}
	m.Item(tr("nav.refresh")).OnClick(func() { p.load("") })
}

func (p *subtitlePicker) render(player bool) {
	ui.Dynamic(func() {
		t := p.tracks.Get()
		msg := p.warning.Get()
		label := tr("player.subtitles")
		if player && msg != "" {
			label += " !"
		}
		color := func() s.Color { return ink }
		if player {
			color = playerInk()
		}
		if t != nil {
			if t.Active != "" && player {
				color = playerHighlight()
			}
			if !player {
				name := tr("subs.off")
				if t.Choice != "off" {
					name = tr("subs.auto")
				}
				for _, v := range t.Tracks {
					if v.ID == t.Active {
						name = v.Name
					}
				}
				label += " · " + name
			}
		}
		b := ui.Button(label).Style(s.BorderWidth(0), s.Background(s.Transparent), s.TextColor(color), s.Hover(s.Background(wash)), s.Padding(8), s.MaxLines(1)).Style(control("menu")).PopoverMenuButton(p.menu)
		if msg != "" {
			b.Tooltip(msg)
			if !player {
				note(msg)
			}
		}
	})
}
