package main

import (
	"context"
	"errors"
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
		button("返回", func() {
			if x.busy {
				return
			}
			p.stop()
			x.page.Set("loading")
			x.refresh()
		})
		heading("下载任务")
		if x.data.DownloadsEnabled {
			ui.Box().Style(s.Grow(1))
			button("刷新任务", p.refreshList)
		}
	})
	if !x.data.DownloadsEnabled {
		note("此账号当前无法使用下载任务。")
		return
	}
	note("任务记录仅本账号可见，重启服务后清空。移除记录会保留作品文件。")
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
			note("暂无下载任务。在发现页打开作品详情后可选择下载入库。")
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
		p.message.Set("正在读取任务…")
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
				p.message.Set("无法读取下载任务，请检查权限与连接后刷新。")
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
	p.message.Set("正在更新任务…")
	p.withFeedback(func() (wire.Reply, error) {
		return p.api.Run(context.Background(), wire.Command{Op: op, Item: id})
	}, func(wire.Reply) { p.poll() }, func(error) {
		p.notice.Set("操作未确认，请核对最新任务状态。")
		p.poll()
	})
}

func downloadStatus(status string) string {
	switch status {
	case "queued":
		return "排队中"
	case "running":
		return "下载中"
	case "done":
		return "已入库"
	case "canceled":
		return "已取消"
	case "failed":
		return "下载失败"
	default:
		return "状态未知"
	}
}

func (p *downloadPanel) row(job wire.Download) {
	title := job.Title
	if title == "" {
		title = "未命名作品"
	}
	ui.Column().Style(full, s.Padding(14), s.Gap(8), s.Background(surface)).Children(func() {
		name := ui.Text(title).Style(full, s.FontSize(16), s.TextColor(ink), s.MaxLines(2)).TooltipTruncated()
		line(func() {
			ui.Text(downloadStatus(job.Status)).Style(s.TextColor(accent), s.FontSize(14))
			if job.Created > 0 {
				note(deviceTime(job.Created))
			}
		})
		note("存放位置  ·  " + job.Destination)
		if job.Message != "" {
			note(job.Message)
		}
		line(func() {
			if activeDownload(job.Status) {
				button("取消下载", func() { p.act("downloads.cancel", job.ID) }).DescribedBy(name)
				return
			}
			retry := job.Status == "failed" || job.Status == "canceled"
			if retry {
				button("重试", func() { p.act("downloads.retry", job.ID) }).DescribedBy(name)
			}
			if retry || job.Status == "done" {
				button("清除记录", func() { p.act("downloads.clear", job.ID) }).DescribedBy(name)
			}
		})
	})
}
