package main

import (
	"fmt"
	"strings"

	"github.com/aki-colt/lightstack/internal/wire"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type libraryControls struct {
	query, tag, kind, order *ui.Signal[string]
	expanded, resumed       *ui.Signal[bool]
}

func newLibraryControls() libraryControls {
	return libraryControls{
		query: ui.NewSignal(""), tag: ui.NewSignal(""),
		kind: ui.NewSignal(""), order: ui.NewSignal(""),
		expanded: ui.NewSignal(false), resumed: ui.NewSignal(false),
	}
}

func (f libraryControls) clear() {
	f.query.Set("")
	f.tag.Set("")
	f.kind.Set("")
	f.order.Set("")
	f.resumed.Set(false)
}

func kindLabel(value string) string {
	if value == "" {
		return "全部类型"
	}
	label, _ := mediaAction(value)
	return label
}

func orderLabel(value string) string {
	switch value {
	case "title":
		return "标题升序"
	case "-title":
		return "标题降序"
	case "year":
		return "年份升序"
	case "-year":
		return "年份降序"
	default:
		return "默认顺序"
	}
}

func (f libraryFilter) summary() string {
	var labels []string
	if f.resumed {
		labels = append(labels, "有进度")
	}
	if f.kind != "" {
		labels = append(labels, kindLabel(f.kind))
	}
	if tag := strings.TrimSpace(f.tag); tag != "" {
		labels = append(labels, "标签「"+tag+"」")
	}
	if f.order != "" {
		labels = append(labels, orderLabel(f.order))
	}
	return strings.Join(labels, "  ·  ")
}

func (f libraryControls) fields(items []wire.Item) {
	line(func() {
		ui.TextInput(f.query).Placeholder("标题、别名、作者或标签").Label("搜索作品").Style(s.Grow(1), s.MinWidth(150))
		ui.Dynamic(func() {
			label := "筛选和排序"
			if f.expanded.Get() {
				label = "收起筛选"
			}
			button(label, func() { f.expanded.Set(!f.expanded.Peek()) })
		})
	})
	ui.Dynamic(func() {
		if !f.expanded.Get() {
			return
		}
		line(func() {
			ui.SelectNamed(f.kind, []string{"", "video", "audio", "image", "comic", "book"}, kindLabel).Label("媒体类型").Style(s.Width(134))
			f.sortAndTags(libraryTags(items), "精确标签")
			ui.Checkbox(f.resumed, "仅看有进度的作品")
		})
	})
}

func (x *screen) libraryResults(controls libraryControls) {
	items := x.data.Items
	controls.fields(items)
	pending := 0
	for _, it := range items {
		if it.Unsorted {
			pending++
		}
	}
	if pending > 0 {
		note(fmt.Sprintf("另有 %d 个未整理文件，可在「原始目录」打开或补充资料。", pending))
	}
	ui.Dynamic(func() {
		f := libraryFilter{
			query: controls.query.Get(), tag: controls.tag.Get(),
			kind: controls.kind.Get(), order: controls.order.Get(), resumed: controls.resumed.Get(),
		}
		matches := f.selectItems(items)
		if f != (libraryFilter{}) {
			line(func() {
				if len(matches.indexes) <= libraryPageSize {
					note(fmt.Sprintf("共 %d 项", len(matches.indexes)))
				}
				ui.Dynamic(func() {
					if !controls.expanded.Get() {
						if summary := f.summary(); summary != "" {
							ui.Text(summary).Style(s.Grow(1), s.MaxLines(2), s.TextColor(quiet), s.FontSize(14)).TooltipTruncated()
						}
					}
				})
				button("清除筛选", controls.clear)
			})
		}
		if matches.partial {
			note("部分作品仅载入标题等基本信息，按作者、别名或标签搜索可能遗漏结果。")
		}
		if len(matches.indexes) == 0 {
			if len(items) == 0 {
				note("资源库暂无作品。请检查媒体目录或上传作品。")
			} else {
				note("没有匹配的作品。请调整搜索词或筛选条件。")
			}
			return
		}
		// Changing a filter creates a new cursor. Paging reuses the same sorted indexes.
		page := ui.NewSignal(0)
		ui.Dynamic(func() {
			n := page.Get()
			rows, pages := matches.page(n)
			if pages > 1 {
				line(func() {
					note(fmt.Sprintf("第 %d / %d 页  ·  共 %d 项", n+1, pages, len(matches.indexes)))
					if n > 0 {
						button("上一页", func() { page.Set(n - 1) })
					}
					if n+1 < pages {
						button("下一页", func() { page.Set(n + 1) })
					}
				})
			}
			for _, i := range rows {
				x.row(items[i], nil)
			}
		})
	})
}

func (f libraryControls) sortAndTags(tags []string, label string) {
	choices := func() []string {
		raw := f.tag.Get()
		prefix := ""
		if i := strings.LastIndexAny(raw, ",，、;；"); i >= 0 {
			prefix = raw[:i] + ", "
			raw = strings.TrimLeft(raw[i:], ",，、;； ")
		}
		q := strings.ToLower(strings.TrimSpace(raw))
		var out []string
		for _, t := range tags {
			if q == "" || strings.Contains(strings.ToLower(t), q) {
				out = append(out, prefix+t)
				if len(out) == 20 {
					break
				}
			}
		}
		return out
	}
	ui.SelectNamed(f.order, []string{"", "title", "-title", "year", "-year"}, orderLabel).Label("排序方式").Style(s.Width(134))
	if len(tags) > 0 {
		ui.Autocomplete(f.tag, choices, ui.AutocompleteOptions{OpenOnClick: true}).Label(label).Placeholder("标签用逗号分隔，同时匹配").Style(s.Grow(1), s.MinWidth(164))
	}
}
