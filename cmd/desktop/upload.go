package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"path"
	"slices"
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
	target := ui.NewSignal("")
	browsing := ui.NewSignal(false)
	output := ui.NewSignal("")
	comic := ui.NewSignal(false)
	images := ui.NewSignal(false)
	var operations []string
	more, pending := ui.NewSignal(false), ui.NewSignal(false)
	fileInfo, problem := ui.NewSignal(""), ui.NewSignal("")
	selectedShelves := ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
	title, author, folders := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
	alias, tags, year, summary := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
	var cancel context.CancelFunc
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	selectedFiles := func(selected []chosenFile, err error) {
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
			problem.Set("一次最多选择 512 个文件")
			return
		}
		files = selected
		operation = rand.Text()
		operations = make([]string, len(files))
		allPictures := len(files) > 1
		for i, f := range files {
			operations[i] = rand.Text()
			if f.relative != "" {
				allPictures = false
			}
			switch strings.ToLower(path.Ext(f.name)) {
			case ".jpg", ".jpeg", ".png", ".webp", ".gif":
			default:
				allPictures = false
			}
		}
		images.Set(allPictures)
		comic.Set(false)
		output.Set("")
		target.Set("")
		browsing.Set(true)
		name := files[0].name
		title.Set(strings.TrimSuffix(name, path.Ext(name)))
		if len(files) > 1 {
			name = fmt.Sprintf("已选 %d 个文件，首个为 %s", len(files), name)
		}
		fileInfo.Set(name)
		problem.Set("")

	}
	choose := func() {
		if !x.busy {
			x.chooseFiles(false, selectedFiles)
		}
	}
	x.installDrop(selectedFiles)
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
		if target.Peek() == "" {
			problem.Set("请选择存放目录")
			return
		}
		newNames, existing, ok := x.shelfIndex().resolveUpload(folderNames(folders.Peek()), selectedShelves.Peek())
		if !ok {
			problem.Set("存在同名收藏夹，请从已有收藏夹中选择，再移除手填的重复名称。")
			return
		}
		bundle := comic.Peek()
		m := wire.Upload{Physical: slices.ContainsFunc(x.data.DiskRoots, func(root string) bool { return target.Peek() == root || strings.HasPrefix(target.Peek(), root+"/") }), OutputName: output.Peek(), FolderRevision: x.data.FolderRevision, Operation: operation, Destination: target.Peek(), Count: len(files), Title: title.Peek(), Year: y, Author: author.Peek(), Tags: tags.Peek(), Alias: alias.Peek(), Summary: summary.Peek(), CollectionIDs: existing, Folders: newNames}
		if files[0].relative != "" && !m.Physical {
			problem.Set("请选择磁盘目录")
			return
		}
		m.Relative = files[0].relative
		ctx, stop := context.WithTimeout(context.Background(), 30*time.Minute)
		cancel = stop
		pending.Set(true)
		problem.Set("")
		x.withFeedback(func() (wire.Reply, error) {
			defer stop()
			var r wire.Reply
			var e error
			if bundle || len(files) == 1 {
				r, e = x.uploadFiles(ctx, m, files)
			} else {
				m.Title, m.OutputName, m.Count = "", "", 1
				for i, file := range files {
					m.Operation = operations[i]
					m.Relative = file.relative
					r, e = x.uploadFiles(ctx, m, []chosenFile{file})
					if e != nil {
						e = fmt.Errorf("已完成 %d 项，%s：%w", i, file.name, e)
						break
					}
				}
			}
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
				if canPickDirectory && x.data.CanManageFolders && len(x.data.DiskRoots) > 0 {
					button("选择文件夹", func() {
						if !x.busy {
							x.chooseFiles(true, selectedFiles)
						}
					})
				}
				ui.Text(func() string { return fileInfo.Get() }).Style(s.Grow(1), s.MaxLines(2), s.TextColor(ink))
			})
			ui.Dynamic(func() {
				if fileInfo.Get() == "" {
					note("选择视频、音频、图片、TXT、EPUB 或 CBZ。多张图片可合成漫画。")
					if canPickDirectory {
						note("可拖入媒体文件。选择文件夹时保留子目录，跳过非媒体文件。")
					}
					return
				}
				if images.Get() {
					ui.Checkbox(comic, "将所选图片按顺序合成一部 CBZ 漫画")
				}
				if browsing.Get() {
					pick := func(dir string) { target.Set(dir); problem.Set(""); browsing.Set(false) }
					if len(x.data.DiskRoots) > 0 {
						x.diskPanel(pick).render()
					}
					for _, dir := range x.data.Destinations {
						if !slices.Contains(x.data.DiskRoots, dir) {
							button(dir, func() { pick(dir) })
						}
					}
					return
				}
				line(func() { note("存入 /" + target.Get()); button("更换目录", func() { browsing.Set(true) }) })
				if len(files) == 1 || comic.Get() {
					hint := files[0].name
					if comic.Get() {
						hint = strings.TrimSuffix(hint, path.Ext(hint)) + ".cbz"
					}
					if slices.ContainsFunc(x.data.DiskRoots, func(root string) bool { return target.Get() == root || strings.HasPrefix(target.Get(), root+"/") }) {
						ui.TextInput(output).Label("磁盘文件名").Placeholder("保留原名 · " + hint).Style(full)
					}
				} else {
					note("各文件按原名分别入库，共用下方可选资料。")
				}
				ui.Dynamic(func() {
					if !more.Get() {
						button("作品资料和收藏夹（可选）", func() { more.Set(true) })
						return
					}
					if len(files) == 1 || comic.Get() {
						ui.TextInput(title).Label("作品标题").Placeholder("作品标题").Style(full)
					}
					x.uploadCollections(selectedShelves)
					ui.TextInput(folders).Label("收藏夹").Placeholder("收藏夹，多个名称用逗号分隔").Style(full)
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
					note("同名文件不会覆盖。收藏夹会与家庭成员共享。")
				})
			})
		})
	})
}
