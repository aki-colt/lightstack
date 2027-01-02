package main

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type uploadDetails struct {
	selectedShelves                                    *ui.Signal[[]string]
	title, author, folders, alias, tags, year, summary *ui.Signal[string]
}

func newUploadDetails() uploadDetails {
	return uploadDetails{
		selectedShelves: ui.NewSignalFunc([]string(nil), slices.Equal[[]string]),
		title:           ui.NewSignal(""),
		author:          ui.NewSignal(""),
		folders:         ui.NewSignal(""),
		alias:           ui.NewSignal(""),
		tags:            ui.NewSignal(""),
		year:            ui.NewSignal(""),
		summary:         ui.NewSignal(""),
	}
}

func (x *screen) uploadDetails(d uploadDetails, single bool) {
	if single {
		textField(d.title).Label(tr("upload.title")).Placeholder(tr("upload.title")).Style(full)
	}
	x.uploadCollections(d.selectedShelves)
	textField(d.folders).Label(tr("nav.collections")).Placeholder(tr("upload.collectionsSeparatedByCommas")).Style(full)
	line(func() {
		textField(d.author).Label(tr("metadata.author")).Placeholder(tr("metadata.author")).Style(s.Grow(1), s.MinWidth(125))
		textField(d.year).Label(tr("editor.year")).Placeholder(tr("editor.year")).Style(s.Width(112))
	})
	textField(d.alias).Label(tr("metadata.alias")).Placeholder(tr("metadata.alias")).Style(full)
	textField(d.tags).Label(tr("metadata.tags")).Placeholder(tr("metadata.tags")).Style(full)
	textArea(d.summary).Label(tr("metadata.summary")).Placeholder(tr("metadata.summary")).Style(full, s.Height(66))
}
