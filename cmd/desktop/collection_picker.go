package main

import (
	"slices"
	"strings"

	"github.com/aki-colt/lightstack/cmd/desktop/internal/shelf"
	"github.com/aki-colt/lightstack/internal/wire"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Keep the direct-save shortcut for first use. Later saves show the existing
// folders and an explicit choice to create another one.
func (x *screen) collectionPicker(item, label, saveLabel string, save func(string, string, bool), cancel func()) {
	g := x.shelfIndex()
	options := shelf.Choices(x.data, item)
	initial := ""
	if len(options) > 0 {
		initial = options[0]
		for _, id := range options {
			if g.Label(id) == tr("collections.favorites") {
				initial = id
				break
			}
		}
	}
	chosen := ui.NewSignal(initial)
	defaultText := ""
	if x.data.Collections == nil || len(x.data.Collections.Folders) == 0 {
		defaultText = tr("collections.favorites")
	}
	name := ui.NewSignal(defaultText)
	message := ui.NewSignal("")
	submit := func() {
		target := chosen.Peek()
		if target == "" {
			target = strings.TrimSpace(name.Peek())
			if msg := collectionNameError(target); msg != "" {
				message.Set(msg)
				return
			}
		}
		if chosen.Peek() == "" {
			save(target, "", true)
			return
		}
		for _, f := range x.data.Collections.Folders {
			if f.ID == target {
				save("", target, false)
				return
			}
		}
		save(target, "", false)
	}
	line(func() {
		if len(options) > 0 {
			ui.SelectNamed(chosen, append(options, ""), func(value string) string {
				if value == "" {
					return tr("collections.newCollection")
				}
				return g.Label(value)
			}).Label(tr("collections.chooseACollection")).Style(s.Width(170))
		}
		ui.Dynamic(func() {
			if chosen.Get() == "" {
				ui.TextInput(name).OnSubmit(submit).Label(label).Placeholder(tr("collections.newCollectionName")).Style(s.MinWidth(150), s.Grow(1))
			}
		})
		primary(saveLabel, submit)
		button(tr("common.cancel"), cancel)
	})
	ui.Dynamic(func() {
		if msg := message.Get(); msg != "" {
			note(msg)
		}
	})
}

func (x *screen) organizeMembership(edge wire.Membership, close func()) {
	options := shelf.Choices(x.data, edge.Item)
	line(func() {
		if len(options) > 0 {
			target := ui.NewSignal(options[0])
			apply := func(action string) {
				x.editCollection(wire.CollectionEdit{Action: action, Edge: edge.ID, Destination: target.Peek()})
			}
			ui.SelectNamed(target, options, x.shelfIndex().Label).Label(tr("collections.destinationCollection")).Style(s.MinWidth(150), s.Grow(1))
			button(tr("collections.alsoSaveTo"), func() { apply("linkItem") })
			primary(tr("collections.moveTo"), func() { apply("moveItem") })
		} else {
			note(tr("collections.alreadyInAllAvailableCollectionsYou"))
		}
		button(tr("common.cancel"), close)
	})
}

func (x *screen) uploadCollections(selected *ui.Signal[[]string]) {
	g := x.shelfIndex()
	if len(g.IDs()) == 0 {
		return
	}
	ui.Dynamic(func() {
		ids := selected.Get()
		var choices []string
		for _, id := range g.IDs() {
			if !slices.Contains(ids, id) {
				choices = append(choices, id)
			}
		}
		line(func() {
			if len(choices) > 0 {
				target := ui.NewSignal(choices[0])
				ui.SelectNamed(target, choices, g.Label).Label(tr("collections.existingCollections")).Style(s.Grow(1), s.MinWidth(145))
				tool(tr("collections.addToCollection"), func() { selected.Set(append(slices.Clone(ids), target.Peek())) })
			}
			for i, id := range ids {
				tool(g.Label(id)+"  ×", func() { selected.Set(slices.Delete(slices.Clone(ids), i, i+1)) }).Tooltip(tr("collections.undoAddition"))
			}
		})
	})
}
