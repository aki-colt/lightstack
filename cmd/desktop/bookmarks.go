package main

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/aki-colt/lightstack/internal/picture"
	"github.com/aki-colt/lightstack/internal/wire"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func locationLabel(kind string, position int64) string {
	if kind == "video" {
		return timestamp(position)
	}
	return fmt.Sprintf("第 %d 页", position+1)
}
func (q *progress) canMark() bool {
	return !q.closed && !q.returning && q.failed == nil && q.seeking == nil
}

func pageBitmap(r wire.Reply) (*ui.Bitmap, error) {
	if !picture.Valid(r.Picture) {
		return nil, errors.New("无法读取此漫画页")
	}
	return ui.DecodeBitmap(r.Picture)
}

// The editor takes a snapshot of the displayed position. A later page change
// or a slow reply must never move a mark while the user is typing its name.
func (x *screen) titleAndMarks(q *progress, back func(), capture func() (int64, bool), jump func(int64)) {
	mode := ui.NewSignal("")
	name, desc := ui.NewSignal(""), ui.NewSignal("")
	var selection wire.Bookmark
	var rows []wire.Bookmark
	kind := x.current.Kind
	open := func(m wire.Bookmark) {
		selection = m
		name.Set(m.Name)
		desc.Set(m.Description)
		mode.Set("edit")
	}
	send := func(op string, b wire.Bookmark, done func(wire.Reply)) {
		x.send(wire.Command{Op: op, Item: q.item, Bookmark: b}, func(r wire.Reply) {
			if !q.closed {
				done(r)
			}
		})
	}
	list := func() {
		send("bookmarks", wire.Bookmark{}, func(r wire.Reply) { rows = r.Bookmarks; mode.Set("list") })
	}
	closePanel := func() { mode.Set(""); name.Set(""); desc.Set("") }
	line(func() {
		button("返回", func() {
			if !x.busy {
				back()
			}
		})
		heading(x.current.Title)
		ui.Box().Style(s.Grow(1))
		button("添加书签", func() {
			if x.busy {
				return
			}
			if !q.canMark() {
				x.notice.Set("请等待当前位置确认")
				return
			}
			at, ok := capture()
			if !ok {
				x.notice.Set("当前页或播放时间尚不可用")
				return
			}
			open(wire.Bookmark{Position: at})
		})
		button("书签", func() {
			if !x.busy {
				if mode.Peek() == "list" {
					closePanel()
				} else {
					list()
				}
			}
		})
	})
	ui.Dynamic(func() {
		if mode.Get() == "" {
			return
		}
		ui.Column().Style(full, s.Padding(14), s.Gap(10), s.Background(white)).Children(func() {
			switch mode.Get() {
			case "edit":
				note(locationLabel(kind, selection.Position) + "   ·   名称最多 80 字，描述最多 500 字")
				ui.TextInput(name).Label("书签名称").Placeholder("书签名称").Style(full)
				ui.TextArea(desc).Label("书签描述").Placeholder("描述（可选）").Style(full, s.Height(68))
				line(func() {
					primary("保存书签", func() {
						b := selection
						b.Name = strings.TrimSpace(name.Peek())
						b.Description = strings.TrimSpace(desc.Peek())
						if b.Name == "" || utf8.RuneCountInString(b.Name) > 80 || utf8.RuneCountInString(b.Description) > 500 {
							x.notice.Set("请检查书签名称和描述长度")
							return
						}
						send("bookmark.put", b, func(wire.Reply) { closePanel(); x.notice.Set("书签已保存") })
					})
					button("取消", func() {
						if !x.busy {
							closePanel()
						}
					})
				})
			case "delete":
				note("仅删除书签「" + selection.Name + "」，保留进度和原文件。")
				line(func() {
					button("取消", func() {
						if !x.busy {
							mode.Set("list")
						}
					})
					button("确认删除", func() { send("bookmark.delete", selection, func(wire.Reply) { list() }) })
				})
			case "list":
				if len(rows) == 0 {
					note("还没有书签。选择「添加书签」记下当前位置。")
				}
				for _, m := range rows {
					line(func() {
						note(locationLabel(kind, m.Position))
						ui.Text(m.Name).Style(s.Grow(1), s.FontSize(16), s.TextColor(ink), s.MaxLines(2))
						button("跳转", func() {
							if !q.canMark() {
								return
							}
							send("bookmark.resolve", m, func(r wire.Reply) {
								if q.canMark() {
									closePanel()
									jump(r.Bookmark.Position)
								}
							})
						})
						button("编辑", func() {
							if !x.busy {
								open(m)
							}
						})
						button("删除", func() {
							if !x.busy {
								selection = m
								mode.Set("delete")
							}
						})
					})
					if m.Description != "" {
						note(m.Description)
					}
				}
			}
		})
	})
}
