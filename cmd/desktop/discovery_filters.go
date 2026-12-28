package main

import (
	"fmt"
	"strings"

	"github.com/aki-colt/lightstack/cmd/desktop/internal/mediafilter"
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
	tags := mediafilter.Tags(items)
	current := func() mediafilter.Filter {
		f := mediafilter.Filter{Order: controls.order.Get()}
		query := strings.TrimSpace(controls.tag.Get())
		for _, tag := range tags {
			if strings.EqualFold(tag, query) {
				f.Tag = tag
				break
			}
		}
		return f
	}
	line(func() {
		ui.Dynamic(func() {
			label := tr("filters.filterAndSortPage")
			if controls.expanded.Get() {
				label = tr("filters.hideFilters")
			}
			button(label, func() { controls.expanded.Set(!controls.expanded.Peek()) })
		})
		ui.Dynamic(func() {
			filter := current()
			if label := filterSummary(filter); label != "" {
				note(label)
				button(tr("filters.resetPage"), controls.clear)
			}
		})
	})
	ui.Dynamic(func() {
		if controls.expanded.Get() {
			line(func() { controls.sortAndTags(tags, tr("filters.tagsOnThisPage")) })
			if len(tags) == 0 {
				note(tr("filters.noTagsOnThisPage"))
			} else {
				note(tr("filters.chooseOrEnterAFullTag"))
			}
		}
	})
	ui.Dynamic(func() {
		filter := current()
		indexes := filter.Select(items).Indexes
		if len(indexes) == 0 {
			note(tr("filters.noMatchesChangeTagsOrReset"))
			return
		}
		if len(indexes) != len(items) {
			note(fmt.Sprintf(tr("filters.matchesOnThisPageD"), len(indexes)))
		}
		for _, i := range indexes {
			render(i, hits[i])
		}
	})
}
