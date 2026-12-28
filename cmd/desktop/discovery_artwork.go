package main

import (
	"context"
	"crypto/rand"
	"errors"
	"strings"

	"github.com/aki-colt/lightstack/internal/wire"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Always bind actions to the displayed page, even after an unsuccessful
// attempt to load the next page or an edit in the search box.
func (d *discoveryState) artwork(i int) (wire.Command, bool) {
	row := d.rows[d.active]
	if row.ID != "artic" || i < 0 || i >= len(row.Hits) || row.Hits[i].ImageID == "" {
		return wire.Command{}, false
	}
	cmd := d.request(row.Page)
	cmd.Op = "artwork.preview"
	cmd.HitIndex, cmd.ImageID = i, row.Hits[i].ImageID
	cmd.JobTitle = row.Hits[i].Title
	return cmd, true
}

type artworkAttempt struct {
	request *wire.Command
	jobID   string
}

// Keep receipts across result tabs, pagination, and detail collapse. No
// credentials or image bytes survive the detail view.
type artworkDownloads map[string]artworkAttempt

func (m artworkDownloads) prepare(c wire.Command, target, folder string) (wire.Command, error) {
	folder = strings.TrimSpace(folder)
	if target == "" {
		return wire.Command{}, errors.New(tr("artwork.selectADestinationFirst"))
	}
	if len(folder) > 96 {
		return wire.Command{}, errors.New(tr("artwork.collectionNamesHaveA96Byte"))
	}
	rec := m[c.ImageID]
	if rec.jobID != "" {
		return wire.Command{}, errors.New(tr("artwork.imageSubmittedCheckDownloads"))
	}
	if prior := rec.request; prior != nil {
		if prior.FolderRevision != c.FolderRevision {
			return wire.Command{}, errors.New(tr("artwork.storageChangedCheckTheLibraryRefresh"))
		}
		if prior.Destination != target || prior.Folder != folder || prior.CollectionID != c.CollectionID {
			return wire.Command{}, errors.New(tr("artwork.importPendingCloseAndReopenDetails"))
		}
		// The same image may also appear on a different search page.
		// Retrying must reproduce the original selection exactly.
		return *prior, nil
	}
	c.Op = "downloads.add"
	c.Operation, c.Destination, c.Folder = rand.Text(), target, folder
	m[c.ImageID] = artworkAttempt{request: &c}
	return c, nil
}

func (m artworkDownloads) accept(c wire.Command, job wire.Download) {
	rec := m[c.ImageID]
	rec.jobID = job.ID
	m[c.ImageID] = rec
}

func (x *screen) artworkActions(c wire.Command, title string, downloads artworkDownloads) {
	image := ui.NewSignal[*ui.Bitmap](nil)
	message := ui.NewSignal("")
	closed := false
	ui.OnCleanup(func() { closed = true })
	preview := func() {
		if x.busy || closed {
			return
		}
		message.Set(tr("artwork.loadingPreview"))
		x.withFeedback(func() (wire.Reply, error) {
			return x.api.Run(context.Background(), c)
		}, func(r wire.Reply) {
			if closed {
				return
			}
			b, err := pageBitmap(r)
			if err != nil {
				message.Set(tr("artwork.canTDisplayThisImageSearch"))
				return
			}
			message.Set("")
			image.Set(b)
		}, func(error) {
			if !closed {
				message.Set(tr("artwork.previewFailedRetryLaterOrSearch"))
			}
		})
	}
	line(func() {
		note(tr("artwork.publicDomainJpeg"))
		ui.Dynamic(func() {
			if image.Get() != nil {
				button(tr("artwork.hidePreview"), func() { image.Set(nil) })
			} else {
				button(tr("artwork.previewImage"), preview)
			}
		})
	})
	ui.Dynamic(func() {
		if b := image.Get(); b != nil {
			ui.Image(b).Fit(ui.Contain).Style(full, s.Height(300)).Label(title + tr("artwork.preview"))
		}
	})
	ui.Dynamic(func() {
		if msg := message.Get(); msg != "" {
			note(msg)
		}
	})
	x.artworkImport(c, downloads)
}

func (x *screen) artworkImport(c wire.Command, downloads artworkDownloads) {
	targets := x.data.Destinations
	c.FolderRevision = x.data.FolderRevision
	if !x.data.DownloadsEnabled || len(targets) == 0 {
		return
	}
	closed := false
	ui.OnCleanup(func() { closed = true })
	target := ui.NewSignal(targets[0])
	folder := ui.NewSignal("")
	g := x.shelfIndex()
	selected := ui.NewSignal("")
	pending := ui.NewSignal(false)
	message := ui.NewSignal("")
	state := ui.NewSignal(downloads[c.ImageID])
	submit := func() {
		if x.busy || closed {
			return
		}
		destination, name := target.Peek(), folder.Peek()
		if prior := state.Peek().request; prior != nil {
			destination, name = prior.Destination, prior.Folder
			c.CollectionID = prior.CollectionID
		} else {
			c.CollectionID = selected.Peek()
			if c.CollectionID != "" {
				name = ""
			} else if strings.TrimSpace(name) != "" {
				_, ids, ok := g.ResolveUpload([]string{strings.TrimSpace(name)}, nil)
				if !ok {
					message.Set(tr("artwork.selectASpecificCollectionWithThis"))
					return
				}
				if len(ids) == 1 {
					c.CollectionID = ids[0]
					name = ""
				}
			}
		}
		cmd, err := downloads.prepare(c, destination, name)
		if err != nil {
			message.Set(err.Error())
			return
		}
		message.Set("")
		pending.Set(true)
		x.withFeedback(func() (wire.Reply, error) {
			r, err := x.api.Run(context.Background(), cmd)
			if err == nil && (r.Job == nil || r.Job.ID == "") {
				err = errors.New("missing download receipt")
			}
			return r, err
		}, func(r wire.Reply) {
			downloads.accept(cmd, *r.Job)
			if !closed {
				state.Set(downloads[c.ImageID])
				pending.Set(false)
			} else {
				x.notice.Set(tr("artwork.submittedTrackProgressInDownloads"))
			}
		}, func(error) {
			if closed {
				x.notice.Set(tr("artwork.submissionUnconfirmedCheckDownloadsFirst"))
				return
			}
			state.Set(downloads[c.ImageID])
			pending.Set(false)
		})
	}
	ui.Dynamic(func() {
		if pending.Get() {
			note(tr("artwork.submittingDownload"))
			return
		}
		if text := message.Get(); text != "" {
			note(text)
		}
		rec := state.Get()
		if rec.jobID != "" {
			line(func() {
				note(tr("artwork.submitted") + rec.request.Destination)
				button(tr("artwork.viewDownloads"), func() {
					if !x.busy && !closed {
						x.notice.Set("")
						x.page.Set("downloads")
					}
				})
			})
			return
		}
		if prior := rec.request; prior != nil {
			note(tr("artwork.submissionUnconfirmedCheckDownloadsRetryingUses") + prior.Destination + tr("common.period"))
			if prior.CollectionID != "" {
				note(tr("artwork.collection") + g.Label(prior.CollectionID))
			} else if prior.Folder != "" {
				note(tr("artwork.collection") + prior.Folder)
			}
			button(tr("artwork.retrySubmission"), submit)
			return
		}
		current := target.Get()
		note(tr("artwork.destination") + current)
		if len(targets) > 1 {
			line(func() {
				for _, label := range targets {
					text := label
					if current == label {
						text = "✓ " + text
					}
					button(text, func() {
						if !x.busy {
							target.Set(label)
						}
					}).Style(s.MaxWidth(218)).TooltipTruncated()
				}
			})
		}
		line(func() {
			if len(g.IDs()) > 0 {
				ui.SelectNamed(selected, append([]string{""}, g.IDs()...), func(id string) string {
					if id == "" {
						return tr("artwork.noneNew")
					}
					return g.Label(id)
				}).Label(tr("collections.existingCollections")).Style(s.Width(200))
			}
			ui.Dynamic(func() {
				if selected.Get() == "" {
					ui.TextInput(folder).Label(tr("artwork.importCollection")).Placeholder(tr("artwork.collectionOptional")).Style(s.MinWidth(140), s.Grow(1))
				}
			})
			primary(tr("artwork.downloadToLibrary"), submit)
		})
	})
}
