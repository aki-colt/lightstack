package main

import (
	"github.com/aki-colt/lightstack/internal/wire"
	"github.com/egoist/mygo/ui"
	"path"
	"slices"
	"strconv"
	"strings"
)

func (x *screen) byDirectory(at *ui.Signal[string]) {
	current := at.Get()
	parts := map[string]bool{}
	var rows []wire.Item
	for _, item := range x.data.Items {
		if item.Directory == current {
			rows = append(rows, item)
			continue
		}
		sub := item.Directory
		if current != "" {
			var ok bool
			sub, ok = strings.CutPrefix(sub, current+"/")
			if !ok {
				continue
			}
		}
		child, _, _ := strings.Cut(sub, "/")
		if child != "" {
			parts[child] = true
		}
	}
	line(func() {
		if current != "" {
			button("上一级", func() {
				parent := path.Dir(current)
				if parent == "." {
					parent = ""
				}
				at.Set(parent)
			})
		}
		note("/" + current)
	})
	var folders []string
	for k := range parts {
		folders = append(folders, k)
	}
	slices.Sort(folders)
	if len(rows)+len(folders) == 0 {
		note("此处没有已索引的作品。")
		return
	}
	collectionPages(len(rows)+len(folders), func(i int) {
		if i < len(folders) {
			name := folders[i]
			button(name, func() { at.Set(path.Join(current, name)) })
			return
		}
		x.row(rows[i-len(folders)], nil)
	})
}

func (x *screen) editPanel(it wire.Item, cancel func()) {
	val := func(label, old string) *ui.Signal[string] {
		v := ui.NewSignal(old)
		ui.TextInput(v).Label(label).Placeholder(label).Style(full)
		return v
	}
	note("修改资料对库内所有账号可见，原文件不变。")
	title := val("标题", it.Title)
	author := val("作者", it.Author)
	alias := val("别名", it.Alias)
	y := ""
	if it.Year != 0 {
		y = strconv.Itoa(it.Year)
	}
	year := val("年份", y)
	tags := val("标签（用逗号分隔）", it.Tags)
	summary := val("简介", it.Summary)
	problem := ui.NewSignal("")
	ui.Dynamic(func() {
		if msg := problem.Get(); msg != "" {
			note(msg)
		}
	})
	line(func() {
		primary("保存资料", func() {
			n, ok := parseYear(year.Peek())
			if !ok || strings.TrimSpace(title.Peek()) == "" {
				problem.Set("请填写标题，年份可为空或 1 至 9999。")
				return
			}
			x.update(wire.Command{Op: "metadata.set", Item: it.ID, Revision: it.MetadataRevision, Upload: wire.Upload{Title: title.Peek(), Author: author.Peek(), Alias: alias.Peek(), Year: n, Tags: tags.Peek(), Summary: summary.Peek()}})
		})
		button("取消", cancel)
	})
}
