package main

import (
	"context"
	"errors"
	"github.com/aki-colt/lightstack/internal/locale"
	"slices"
	"time"

	"github.com/aki-colt/lightstack/internal/client"
	"github.com/aki-colt/lightstack/internal/wire"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type downloadPanel struct {
	*screen
	reply   *ui.Signal[*wire.Reply]
	message *ui.Signal[string]
	timer   func()
	cancel  context.CancelFunc
}

func (x *screen) downloads() {
	p := &downloadPanel{screen: x, reply: ui.NewSignal[*wire.Reply](nil), message: ui.NewSignal("")}
	line(func() {
		button(tr("common.back"), func() {
			if x.busy {
				return
			}
			p.stop()
			x.page.Set("loading")
			x.refresh()
		})
		x.heading(tr("nav.downloads"))
		if x.data.DownloadsEnabled {
			ui.Box().Style(s.Grow(1))
			button(tr("downloads.refreshDownloads"), p.refreshList)
		}
	})
	if !x.data.DownloadsEnabled {
		note(tr("downloads.downloadsUnavailableForThisAccount"))
		return
	}
	note(tr("downloads.onlyYouSeeThisListRestarting"))
	ui.Dynamic(func() {
		if msg := p.message.Get(); msg != "" {
			note(msg)
		}
	})
	ui.Dynamic(func() {
		r := p.reply.Get()
		if r == nil {
			return
		}
		if len(r.Downloads) == 0 {
			note(tr("downloads.noDownloadsOpenAResultIn"))
		}
		for _, job := range r.Downloads {
			p.row(job)
		}
	})
	ui.OnCleanup(p.stop)
	p.timer = x.context.After(time.Millisecond, p.refreshList)
}

func (p *downloadPanel) stop() {
	if p.timer != nil {
		p.timer()
		p.timer = nil
	}
	if p.cancel != nil {
		p.cancel()
		p.cancel = nil
	}
}

func (p *downloadPanel) refreshList() {
	if !p.busy {
		p.message.Set(tr("downloads.loadingDownloads"))
		p.poll()
	}
}

func activeDownload(status string) bool { return status == "queued" || status == "running" }

// Polling never blocks navigation. Superseded responses cannot overwrite
// a newer list or carry a previous account's jobs into another view.
func (p *downloadPanel) poll() {
	p.stop()
	ctx, cancel := context.WithCancel(context.Background())
	p.cancel = cancel
	generation := p.generation
	api, view := p.api, p.context
	go func() {
		r, err := api.Run(ctx, wire.Command{Op: "downloads.list"})
		view.Post(func() {
			if ctx.Err() != nil || generation != p.generation || p.page.Peek() != "downloads" {
				return
			}
			cancel()
			p.cancel = nil
			if err != nil {
				if errors.Is(err, client.ErrLogin) || errors.Is(err, client.ErrStale) {
					p.signedOut()
					p.notice.Set(err.Error())
					return
				}
				p.reply.Set(nil)
				p.message.Set(tr("downloads.canTLoadDownloadsCheckPermissions"))
				return
			}
			p.message.Set("")
			if old := p.reply.Peek(); old == nil || !slices.Equal(old.Downloads, r.Downloads) {
				p.reply.Set(&r)
			}
			for _, job := range r.Downloads {
				if activeDownload(job.Status) {
					p.timer = p.context.After(2*time.Second, p.poll)
					break
				}
			}
		})
	}()
}

func (p *downloadPanel) act(op, id string) {
	if p.busy || id == "" {
		return
	}
	p.stop()
	p.message.Set(tr("downloads.updatingDownloads"))
	p.withFeedback(func() (wire.Reply, error) {
		return p.api.Run(context.Background(), wire.Command{Op: op, Item: id})
	}, func(wire.Reply) { p.poll() }, func(error) {
		p.notice.Set(tr("downloads.actionUnconfirmedCheckTheLatestStatus"))
		p.poll()
	})
}

func downloadStatus(status string) string {
	switch status {
	case "queued":
		return tr("downloads.queued")
	case "running":
		return tr("downloads.downloading")
	case "done":
		return tr("downloads.imported")
	case "canceled":
		return tr("downloads.canceled")
	case "failed":
		return tr("downloads.downloadFailed")
	default:
		return tr("downloads.unknownStatus")
	}
}

func (p *downloadPanel) row(job wire.Download) {
	title := job.Title
	if title == "" {
		title = tr("downloads.untitled")
	}
	ui.Column().Style(full, s.Padding(14), s.Gap(8), s.Background(surface)).Children(func() {
		name := ui.Text(title).Style(full, s.FontSize(16), s.TextColor(ink), s.MaxLines(2)).TooltipTruncated()
		line(func() {
			ui.Text(downloadStatus(job.Status)).Style(s.TextColor(accent), s.FontSize(14))
			if job.Created > 0 {
				note(deviceTime(job.Created))
			}
		})
		note(tr("artwork.destination") + job.Destination)
		if job.Message != "" {
			note(locale.Builtin(locale.Builtin(job.Message, "downloads.error"), "downloads.busy"))
		}
		line(func() {
			if activeDownload(job.Status) {
				button(tr("downloads.cancelDownload"), func() { p.act("downloads.cancel", job.ID) }).DescribedBy(name)
				return
			}
			retry := job.Status == "failed" || job.Status == "canceled"
			if retry {
				button(tr("downloads.retry"), func() { p.act("downloads.retry", job.ID) }).DescribedBy(name)
			}
			if retry || job.Status == "done" {
				button(tr("downloads.clearHistory"), func() { p.act("downloads.clear", job.ID) }).DescribedBy(name)
			}
		})
	})
}
