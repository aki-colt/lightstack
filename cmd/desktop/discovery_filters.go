package main

import (
	"fmt"
	"strings"

	"github.com/aki-colt/lightstack/internal/wire"
	"github.com/egoist/mygo/ui"
)

// Project only sortable metadata. Image actions retain the provider's index.
func catalogItems(hits []wire.Hit) []wire.Item {
	items := make([]wire.Item, len(hits))
	for i, h := range hits {
		items[i] = wire.Item{Title: h.Title, Year: h.Year, Tags: h.Tags}
	}
	return items
}

func catalogRows(hits []wire.Hit, render func(int, wire.Hit)) {
	items := catalogItems(hits)
	controls := newLibraryControls()
	tags := libraryTags(items)
	current := func() libraryFilter {
		f := libraryFilter{order: controls.order.Get()}
		query := strings.TrimSpace(controls.tag.Get())
		for _, tag := range tags {
			if strings.EqualFold(tag, query) {
				f.tag = tag
				break
			}
		}
		return f
	}
	line(func() {
		ui.Dynamic(func() {
			label := "本页筛选和排序"
			if controls.expanded.Get() {
				label = "收起筛选"
			}
			button(label, func() { controls.expanded.Set(!controls.expanded.Peek()) })
		})
		ui.Dynamic(func() {
			filter := current()
			if label := filter.summary(); label != "" {
				note(label)
				button("重置本页", controls.clear)
			}
		})
	})
	ui.Dynamic(func() {
		if controls.expanded.Get() {
			line(func() { controls.sortAndTags(tags, "本页标签") })
			if len(tags) == 0 {
				note("来源未提供本页标签。")
			} else {
				note("选择或输入完整标签后筛选当前页。")
			}
		}
	})
	ui.Dynamic(func() {
		filter := current()
		indexes := filter.selectItems(items).indexes
		if len(indexes) == 0 {
			note("本页没有匹配的结果，请更换标签或重置本页。")
			return
		}
		if len(indexes) != len(items) {
			note(fmt.Sprintf("本页匹配 %d 项", len(indexes)))
		}
		for _, i := range indexes {
			render(i, hits[i])
		}
	})
}
