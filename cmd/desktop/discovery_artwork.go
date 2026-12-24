package main

import (
	"context"
	"crypto/rand"
	"errors"
	"slices"
	"strings"

	"github.com/aki-colt/lightstack/internal/wire"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Always bind actions to the displayed page, even after an unsuccessful
// attempt to load the next page or an edit in the search box.
func (d *discoveryState) artwork(i int) (wire.Command, bool) {
	row := d.rows[d.active]
	if row.ID != "artic" || i < 0 || i >= len(row.Hits) || row.Hits[i].ImageID == "" {
		return wire.Command{}, false
	}
	cmd := d.request(row.Page)
	cmd.Op = "artwork.preview"
	cmd.HitIndex, cmd.ImageID = i, row.Hits[i].ImageID
	return cmd, true
}

type artworkAttempt struct {
	operation, destination, folder, revision string
	saved                                    bool
}

// Keep receipts across result tabs, pagination, and detail collapse. No
// credentials or image bytes survive the detail view.
type artworkDownloads map[string]artworkAttempt

func (m artworkDownloads) prepare(c wire.Command, target, folder string) (wire.Command, error) {
	folder = strings.TrimSpace(folder)
	if target == "" {
		return wire.Command{}, errors.New("请先选择存放位置")
	}
	if len(folder) > 96 {
		return wire.Command{}, errors.New("收藏夹名称过长，最多 96 字节")
	}
	rec := m[c.ImageID]
	if rec.saved {
		return wire.Command{}, errors.New("此图已入库")
	}
	if rec.operation == "" {
		rec = artworkAttempt{revision: c.FolderRevision, operation: rand.Text(), destination: target, folder: folder}
		m[c.ImageID] = rec
	} else if rec.revision != c.FolderRevision {
		return wire.Command{}, errors.New("存储位置已变更，请先核对资源库，再刷新并重新选择。")
	} else if rec.destination != target || rec.folder != folder {
		return wire.Command{}, errors.New("此图有待确认的入库操作，请收起详情后重新打开。")
	}
	c.Op = "artwork.import"
	c.Operation, c.Destination, c.Folder = rec.operation, rec.destination, rec.folder
	return c, nil
}

func (m artworkDownloads) complete(c wire.Command) {
	rec := m[c.ImageID]
	rec.saved = true
	m[c.ImageID] = rec
}

func (x *screen) artworkActions(c wire.Command, title string, downloads artworkDownloads) {
	image := ui.NewSignal[*ui.Bitmap](nil)
	message := ui.NewSignal("")
	closed := false
	ui.OnCleanup(func() { closed = true })
	preview := func() {
		if x.busy || closed {
			return
		}
		message.Set("正在读取预览图…")
		x.withFeedback(func() (wire.Reply, error) {
			return x.api.Run(context.Background(), c)
		}, func(r wire.Reply) {
			if closed {
				return
			}
			b, err := pageBitmap(r)
			if err != nil {
				message.Set("无法显示此图像，请重新搜索。")
				return
			}
			message.Set("")
			image.Set(b)
		}, func(error) {
			if !closed {
				message.Set("预览失败，请稍后重试或重新搜索。")
			}
		})
	}
	line(func() {
		note("公版图像  ·  JPEG")
		ui.Dynamic(func() {
			if image.Get() != nil {
				button("收起预览", func() { image.Set(nil) })
			} else {
				button("预览图片", preview)
			}
		})
	})
	ui.Dynamic(func() {
		if b := image.Get(); b != nil {
			ui.Image(b).Fit(ui.Contain).Style(full, s.Height(300)).Label(title + " 预览图")
		}
	})
	ui.Dynamic(func() {
		if msg := message.Get(); msg != "" {
			note(msg)
		}
	})
	x.artworkImport(c, downloads)
}

func (x *screen) artworkImport(c wire.Command, downloads artworkDownloads) {
	targets := x.data.Destinations
	c.FolderRevision = x.data.FolderRevision
	if len(targets) == 0 {
		return
	}
	closed := false
	ui.OnCleanup(func() { closed = true })
	target := ui.NewSignal(targets[0])
	folder := ui.NewSignal("")
	pending := ui.NewSignal(false)
	message := ui.NewSignal("")
	state := ui.NewSignal(downloads[c.ImageID])
	submit := func() {
		if x.busy || closed {
			return
		}
		destination, name := target.Peek(), folder.Peek()
		if rec := state.Peek(); rec.operation != "" {
			destination, name = rec.destination, rec.folder
		}
		cmd, err := downloads.prepare(c, destination, name)
		if err != nil {
			message.Set(err.Error())
			return
		}
		message.Set("")
		pending.Set(true)
		x.withFeedback(func() (wire.Reply, error) {
			r, err := x.api.Run(context.Background(), cmd)
			if err == nil && (r.Imported == nil || r.Imported.ID == "") {
				err = errors.New("missing import receipt")
			}
			return r, err
		}, func(r wire.Reply) {
			downloads.complete(cmd)
			if !closed {
				state.Set(downloads[c.ImageID])
				pending.Set(false)
			}
			x.send(wire.Command{Op: "library"}, func(data wire.Reply) {
				if x.tab != discoveryTab || !hasDiscovery(data) || data.SourceRevision != x.data.SourceRevision || !slices.Equal(data.Destinations, x.data.Destinations) {
					x.showLibrary(data)
					x.notice.Set("已入库  " + r.Imported.Title)
					return
				}
				x.syncLibrary(data)
			})
		}, func(error) {
			if closed {
				x.notice.Set("入库未确认，请先检查资源库。")
				return
			}
			state.Set(downloads[c.ImageID])
			pending.Set(false)
		})
	}
	ui.Dynamic(func() {
		if pending.Get() {
			note("正在下载并校验图像…")
			return
		}
		if text := message.Get(); text != "" {
			note(text)
		}
		rec := state.Get()
		if rec.saved {
			note("已入库  ·  " + rec.destination)
			return
		}
		if rec.operation != "" {
			note("入库未确认。重试将沿用原请求，保存到 " + rec.destination + "。")
			if rec.folder != "" {
				note("收藏夹  ·  " + rec.folder)
			}
			button("重试入库", submit)
			return
		}
		current := target.Get()
		note("存放位置  ·  " + current)
		if len(targets) > 1 {
			line(func() {
				for _, label := range targets {
					text := label
					if current == label {
						text = "✓ " + text
					}
					button(text, func() {
						if !x.busy {
							target.Set(label)
						}
					}).Style(s.MaxWidth(218)).TooltipTruncated()
				}
			})
		}
		line(func() {
			ui.TextInput(folder).Label("入库收藏夹").Placeholder("收藏夹（可选）").Style(s.MinWidth(140), s.Grow(1))
			primary("下载入库", submit)
		})
	})
}
