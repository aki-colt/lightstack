package main

import (
	"fmt"
	"github.com/aki-colt/lightstack/internal/locale"
	"slices"
	"strings"

	"github.com/aki-colt/lightstack/internal/cataloglink"
	"github.com/aki-colt/lightstack/internal/wire"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (x *screen) sourcePreferences() {
	x.heading(tr("discover.searchSources"))
	note(tr("discover.onlyAffectsThisAccountSearchTerms"))
	change := func(id string, on bool) {
		if x.busy {
			return
		}
		cmd := sourceSettings(x.data, id, on)
		x.notice.Set(tr("discover.savingSourceSettings"))
		x.update(cmd)
	}
	line(func() {
		for _, p := range x.data.Providers {
			label := tr("discover.enable") + locale.Builtin(p.Label, "discover.artic")
			if p.Enabled {
				label = tr("discover.disable") + locale.Builtin(p.Label, "discover.artic")
			}
			button(label, func() { change(p.ID, !p.Enabled) })
		}
		if len(x.data.Providers) > 1 {
			ui.Box().Style(s.Grow(1))
			button(tr("discover.enableAll"), func() { change("", true) })
			button(tr("discover.disableAll"), func() { change("", false) })
		}
	})
}

// One library view owns its search state. Refresh and account changes create
// a new view, while navigating between tabs preserves the last search.
type discoveryControls struct {
	query     *ui.Signal[string]
	output    *ui.Signal[*discoveryState]
	downloads artworkDownloads
	selected  map[string]*ui.Signal[bool]
	labels    map[string]string
}

func newDiscoveryControls(providers []wire.Provider) discoveryControls {
	d := discoveryControls{query: ui.NewSignal(""), output: ui.NewSignal[*discoveryState](nil), downloads: artworkDownloads{}, selected: map[string]*ui.Signal[bool]{}, labels: map[string]string{}}
	for _, p := range providers {
		if p.Enabled {
			d.selected[p.ID] = ui.NewSignal(true)
			d.labels[p.ID] = locale.Builtin(p.Label, "discover.artic")
		}
	}
	return d
}

func (x *screen) discovery(d discoveryControls, settings func()) {
	x.heading(discoveryLabel(x.data.DiscoveryTitle))
	selected, labels := d.selected, d.labels
	if len(selected) == 0 {
		note(tr("discover.noSourcesEnabledChoosePublicCatalogs"))
		button(tr("discover.goToSettings"), settings)
		return
	}
	query, downloads, output := d.query, d.downloads, d.output
	closed := false
	ui.OnCleanup(func() { closed = true })
	run := func(cmd wire.Command, prior *discoveryState) {
		if closed || x.busy {
			return
		}
		x.notice.Set(tr("discover.searching"))
		x.send(cmd, func(r wire.Reply) {
			if closed {
				return
			}
			if prior == nil {
				output.Set(discoveryResults(cmd, r.Results))
				return
			}
			next := *prior
			next.rows = slices.Clone(prior.rows)
			next.merge(cmd, r.Results)
			output.Set(&next)
		})
	}
	search := func() {
		if x.busy {
			return
		}
		ids := map[string]bool{}
		for id, signal := range selected {
			ids[id] = signal.Peek()
		}
		cmd, err := discoverySearch(x.data.Providers, query.Peek(), ids)
		if err != nil {
			x.notice.Set(err.Error())
			return
		}
		run(cmd, nil)
	}
	if selected["artic"] != nil {
		note(tr("discover.yourQueryGoesOnlyToSelected"))
	} else {
		note(tr("discover.yourQueryGoesOnlyToSelectedLabel"))
	}
	line(func() {
		for _, p := range x.data.Providers {
			if picked := selected[p.ID]; picked != nil {
				ui.Checkbox(picked, locale.Builtin(p.Label, "discover.artic"))
			}
		}
	})
	line(func() {
		ui.TextInput(query).Placeholder(tr("discover.titleAuthorOrKeyword")).OnSubmit(search).Label(tr("discover.keywords")).Style(s.Grow(1), s.MinWidth(170))
		primary(tr("discover.search"), search)
	})
	ui.Dynamic(func() {
		if output.Get() != nil && x.notice.Get() != "" {
			note(x.notice.Peek())
		}
	})
	ui.Dynamic(func() {
		current := output.Get()
		if current == nil {
			return
		}
		note(tr("discover.results") + current.query)
		line(func() {
			for i, row := range current.rows {
				label := fmt.Sprintf("%s · %d", labels[row.ID], len(row.Hits))
				if row.failure != "" {
					label = labels[row.ID] + " · " + sourceFailure(row.failure)
				}
				if i == current.active {
					label = "✓ " + label
				}
				button(label, func() {
					if !x.busy && i != current.active {
						next := *current
						next.active = i
						output.Set(&next)
					}
				})
			}
		})
		row := current.rows[current.active]
		enabled := selected[row.ID].Get()
		load := func(page int) {
			if selected[row.ID].Peek() {
				run(current.request(page), current)
			}
		}
		if !enabled {
			note(tr("discover.reselectThisSourceToChangePages"))
		}
		if row.failure != "" {
			line(func() {
				note(fmt.Sprintf(tr("discover.pageDS"), row.retry, sourceFailure(row.failure)))
				if enabled {
					button(tr("discover.retrySource"), func() { load(row.retry) })
				}
			})
		}
		if row.Page < 1 {
			return
		}
		line(func() {
			note(fmt.Sprintf(tr("bookmarks.pageD"), row.Page))
			if enabled && row.Page > 1 {
				button(tr("collections.previous"), func() { load(row.Page - 1) })
			}
			if enabled && row.More && row.Page < 10 {
				button(tr("collections.next"), func() { load(row.Page + 1) })
			}
		})
		if len(row.Hits) == 0 {
			note(tr("discover.noResultsFromThisSource"))
			return
		}
		catalogRows(row.Hits, func(i int, hit wire.Hit) {
			x.discoveryHit(hit, func() {
				if c, ok := current.artwork(i); ok && enabled {
					x.artworkActions(c, hit.Title, downloads)
				}
				if enabled && x.data.CatalogFavoritesEnabled && cataloglink.Valid(hit.URL) {
					x.favoriteLink(current, i, hit)
				}
			})
		})
	})
}

func sourceFailure(status string) string {
	switch status {
	case "timeout":
		return tr("discover.timedOut")
	case "busy":
		return tr("discover.sourceBusy")
	case "invalid":
		return tr("discover.invalidData")
	default:
		return tr("discover.unavailable")
	}
}

func (x *screen) discoveryHit(hit wire.Hit, actions func()) {
	expanded := ui.NewSignal(false)
	ui.Column().Style(full, s.Gap(8), s.Padding(14), s.Background(surface)).Children(func() {
		line(func() {
			ui.Dynamic(func() {
				if expanded.Get() {
					ui.Text(hit.Title).Style(s.Grow(1), s.TextColor(ink), s.FontSize(17)).Selectable()
					button(tr("discover.collapse"), func() { expanded.Set(false) })
				} else {
					ui.Text(hit.Title).Style(s.Grow(1), s.MaxLines(2), s.TextColor(ink), s.FontSize(17))
					button(tr("common.details"), func() { expanded.Set(true) })
				}
			})
		})
		var details []string
		if hit.Author != "" {
			details = append(details, hit.Author)
		}
		if hit.Year > 0 {
			details = append(details, fmt.Sprint(hit.Year))
		}
		if len(details) > 0 {
			note(strings.Join(details, "  ·  "))
		}
		ui.Dynamic(func() {
			if !expanded.Get() {
				return
			}
			if hit.Tags != "" {
				note(tr("discover.tags") + hit.Tags)
			}
			if hit.Publisher != "" {
				note(tr("discover.publisher") + hit.Publisher)
			}
			actions()
			if cataloglink.Valid(hit.URL) {
				x.linkButton(hit.URL)
				ui.Text(hit.URL).Style(full, s.TextColor(accent), s.FontSize(14)).Selectable()
			}
		})
	})
}
