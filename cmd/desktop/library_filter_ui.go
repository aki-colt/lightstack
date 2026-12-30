package main

import (
	"fmt"
	"strings"

	"github.com/aki-colt/lightstack/internal/mediafilter"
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
		return tr("library.allTypes")
	}
	label, _ := mediaAction(value)
	return label
}

func orderLabel(value string) string {
	switch value {
	case "title":
		return tr("library.titleAZ")
	case "-title":
		return tr("library.titleZA")
	case "year":
		return tr("library.oldestFirst")
	case "-year":
		return tr("library.newestFirst")
	default:
		return tr("library.defaultOrder")
	}
}

func filterSummary(f mediafilter.Filter) string {
	var labels []string
	if f.Resumed {
		labels = append(labels, tr("library.inProgress"))
	}
	if f.Kind != "" {
		labels = append(labels, kindLabel(f.Kind))
	}
	if tag := strings.TrimSpace(f.Tag); tag != "" {
		labels = append(labels, tr("library.tag")+tag+tr("common.quote"))
	}
	if f.Order != "" {
		labels = append(labels, orderLabel(f.Order))
	}
	return strings.Join(labels, "  ·  ")
}

func (f libraryControls) fields(items []wire.Item) {
	line(func() {
		searchInput("library.search", f.query, tr("library.titleAliasAuthorOrTag"), tr("library.searchLibrary"), nil, s.Grow(1), s.MinWidth(150))
		ui.Dynamic(func() {
			label := tr("library.filterAndSort")
			if f.expanded.Get() {
				label = tr("filters.hideFilters")
			}
			command("library.filter", "filter", "action.filter", label, func() { f.expanded.Set(!f.expanded.Peek()) }, s.Attr{})
		})
	})
	ui.Dynamic(func() {
		if !f.expanded.Get() {
			return
		}
		line(func() {
			selectField(f.kind, []string{"", "video", "audio", "image", "comic", "book"}, kindLabel).Label(tr("library.mediaType")).Style(s.Width(134))
			f.sortAndTags(mediafilter.Tags(items), tr("library.exactTags"))
			checkField(f.resumed, tr("library.onlyShowWorksInProgress"))
		})
	})
}

func (x *screen) libraryResults(controls libraryControls) {
	items := mediafilter.Works(x.data.Items, x.data.Memberships)
	controls.fields(items)
	pending := 0
	for _, it := range items {
		if it.Unsorted {
			pending++
		}
	}
	if pending > 0 {
		note(fmt.Sprintf(tr("library.unsortedFilesDOpenThemOr"), pending))
	}
	ui.Dynamic(func() {
		f := mediafilter.Filter{
			Query: controls.query.Get(), Tag: controls.tag.Get(),
			Kind: controls.kind.Get(), Order: controls.order.Get(), Resumed: controls.resumed.Get(),
		}
		matches := f.Select(items)
		if f != (mediafilter.Filter{}) {
			line(func() {
				if len(matches.Indexes) <= mediafilter.PageSize {
					note(fmt.Sprintf(tr("library.totalD"), len(matches.Indexes)))
				}
				ui.Dynamic(func() {
					if !controls.expanded.Get() {
						if summary := filterSummary(f); summary != "" {
							ui.Text(summary).Style(s.Grow(1), s.MaxLines(2), s.TextColor(quiet), s.FontSize(14)).TooltipTruncated()
						}
					}
				})
				button(tr("library.clearFilters"), controls.clear)
			})
		}
		if matches.Partial {
			note(tr("library.someWorksHaveLimitedDetailsAuthor"))
		}
		if len(matches.Indexes) == 0 {
			if len(items) == 0 {
				note(tr("library.noWorksYetCheckMediaFolders"))
			} else {
				note(tr("library.noMatchesChangeYourSearchOr"))
			}
			return
		}
		// Changing a filter creates a new cursor. Paging reuses the same sorted indexes.
		page := ui.NewSignal(0)
		ui.Dynamic(func() {
			n := page.Get()
			rows, pages := matches.Page(n)
			if pages > 1 {
				line(func() {
					note(fmt.Sprintf(tr("library.pageDOfDTotalD"), n+1, pages, len(matches.Indexes)))
					if n > 0 {
						button(tr("collections.previous"), func() { page.Set(n - 1) })
					}
					if n+1 < pages {
						button(tr("collections.next"), func() { page.Set(n + 1) })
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
	selectField(f.order, []string{"", "title", "-title", "year", "-year"}, orderLabel).Label(tr("library.sortBy")).Style(s.Width(134))
	if len(tags) > 0 {
		styled(ui.Autocomplete(f.tag, choices, ui.AutocompleteOptions{OpenOnClick: true}).Label(label).Placeholder(tr("library.commaSeparatedTagsMatchAll")).Style(s.Grow(1), s.MinWidth(164)), "input", "")
	}
}
