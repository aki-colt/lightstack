package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/aki-colt/lightstack/internal/wire"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func folderNames(raw string) []string {
	var result []string
	for _, part := range strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || r == '，' }) {
		if name := strings.TrimSpace(part); name != "" {
			result = append(result, name)
		}
	}
	return result
}
func parseYear(raw string) (int, bool) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return 0, true
	}
	year, e := strconv.Atoi(value)
	return year, e == nil && year > 0 && year <= 9999
}

func (x *screen) upload() {
	var files []chosenFile
	var operation string
	target := ui.NewSignal(x.data.Destinations[0])
	more, pending := ui.NewSignal(false), ui.NewSignal(false)
	fileInfo, problem := ui.NewSignal(""), ui.NewSignal("")
	title, author, folders := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
	alias, tags, year, summary := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
	var cancel context.CancelFunc
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	choose := func() {
		if x.busy {
			return
		}
		x.chooseFiles(func(selected []chosenFile, err error) {
			if x.page.Peek() != "upload" || x.busy {
				return
			}
			if err != nil {
				problem.Set("无法读取文件，请重新选择")
				return
			}
			if len(selected) == 0 {
				return
			}
			if len(selected) > 512 {
				problem.Set("一次最多选择 512 张图片")
				return
			}
			files = selected
			operation = rand.Text()
			name := files[0].name
			title.Set(strings.TrimSuffix(name, path.Ext(name)))
			if len(files) > 1 {
				name = fmt.Sprintf("共 %d 张，按选择顺序合成漫画。首页为 %s", len(files), name)
			}
			fileInfo.Set(name)
			problem.Set("")
		})
	}
	submit := func() {
		if x.busy {
			return
		}
		y, ok := parseYear(year.Peek())
		if !ok {
			problem.Set("年份应为 1 到 9999 的整数")
			return
		}
		if len(files) == 0 {
			problem.Set("请先选择文件")
			return
		}
		m := wire.Upload{FolderRevision: x.data.FolderRevision, Operation: operation, Destination: target.Peek(), Count: len(files), Title: title.Peek(), Year: y, Author: author.Peek(), Tags: tags.Peek(), Alias: alias.Peek(), Summary: summary.Peek(), Folders: folderNames(folders.Peek())}
		ctx, stop := context.WithTimeout(context.Background(), 30*time.Minute)
		cancel = stop
		pending.Set(true)
		problem.Set("")
		x.withFeedback(func() (wire.Reply, error) {
			defer stop()
			r, e := x.uploadFiles(ctx, m, files)
			if ctx.Err() != nil {
				return wire.Reply{}, errors.New("上传已中断，入库状态请在资料库核对")
			}
			return r, e
		}, func(r wire.Reply) {
			x.tab = ""
			x.page.Set("loading")
			x.refresh()
		}, func(e error) { pending.Set(false); problem.Set(e.Error()) })
	}
	line(func() {
		button("返回", func() {
			if !x.busy {
				x.page.Set("library")
			}
		})
		heading("上传作品")
	})
	ui.Dynamic(func() {
		if msg := problem.Get(); msg != "" {
			note(msg)
		}
	})
	ui.Dynamic(func() {
		if pending.Get() {
			line(func() {
				note("正在上传并校验文件…")
				button("取消上传", func() {
					if cancel != nil {
						cancel()
					}
				})
			})
			return
		}
		ui.Column().Style(full, s.Padding(18), s.Gap(12), s.Background(surface)).Children(func() {
			line(func() {
				primary("选择文件", choose)
				ui.Text(func() string { return fileInfo.Get() }).Style(s.Grow(1), s.MaxLines(2), s.TextColor(ink))
			})
			note("支持 MP4、WebM、MKV、兼容的 MOV 和 M4V、MP3、FLAC、WAV、M4A、AAC、OGG、OGA、Opus、TXT、EPUB、CBZ 及静态 JPEG、PNG、GIF、WebP。多张图片合成漫画。音视频播放取决于设备解码能力。")
			line(func() {
				note("存放位置")
				ui.Dynamic(func() {
					for _, label := range x.data.Destinations {
						text := label
						if target.Get() == label {
							text = "✓ " + label
						}
						button(text, func() { target.Set(label) })
					}
				})
			})
			ui.TextInput(title).Label("作品标题").Placeholder("作品标题").Style(full)
			ui.TextInput(folders).Label("收藏夹").Placeholder("收藏夹（可选，多个名称用逗号分隔）").Style(full)
			ui.Dynamic(func() {
				if !more.Get() {
					button("填写更多资料", func() { more.Set(true) })
					return
				}
				line(func() {
					ui.TextInput(author).Label("作者").Placeholder("作者").Style(s.Grow(1))
					ui.TextInput(year).Label("年份").Placeholder("年份").Style(s.Width(112))
				})
				ui.TextInput(alias).Label("别名").Placeholder("别名").Style(full)
				ui.TextInput(tags).Label("标签").Placeholder("标签").Style(full)
				ui.TextArea(summary).Label("简介").Placeholder("简介").Style(full, s.Height(66))
			})
			line(func() {
				primary("上传并入库", submit)
				note("作品和资料对库内所有账号可见，收藏夹仅本人可见。")
			})
		})
	})
}
