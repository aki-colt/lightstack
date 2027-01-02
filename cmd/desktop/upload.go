package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/aki-colt/lightstack/internal/wire"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func folderNames(raw string) []string {
	var result []string
	for _, part := range strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || r == '，' }) {
		if name := strings.TrimSpace(part); name != "" {
			result = append(result, name)
		}
	}
	return result
}
func parseYear(raw string) (int, bool) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return 0, true
	}
	year, e := strconv.Atoi(value)
	return year, e == nil && year > 0 && year <= 9999
}

func (f chosenFile) defaultName(bundle bool) string {
	if bundle {
		return strings.TrimSuffix(f.name, path.Ext(f.name)) + ".cbz"
	}
	return f.name
}

// Relative paths distinguish identically named files in different branches.
func (f chosenFile) uploadLabel(output string, bundle bool) string {
	if output == "" {
		output = f.defaultName(bundle)
	}
	if f.relative != "" {
		return f.relative + "/" + output
	}
	return output
}

var errNoMedia = errors.New("no uploadable media")

func (x *screen) upload() {
	x.uploadForm(x.chooseFiles)
}

func (x *screen) uploadForm(picker func(bool, func([]chosenFile, error))) {
	selection := ui.NewSignalFunc([]chosenFile(nil), func(a, b []chosenFile) bool { return a == nil && b == nil })
	var operation string
	target := ui.NewSignal("")
	browsing := ui.NewSignal(false)
	output := ui.NewSignal("")
	comic := ui.NewSignal(false)
	images := ui.NewSignal(false)
	var operations []string
	more, pending := ui.NewSignal(false), ui.NewSignal(false)
	problem := ui.NewSignal("")
	selecting := ui.NewSignal(true)
	progress := ui.NewSignal(uploadProgress{})
	details := newUploadDetails()
	var cancel context.CancelFunc
	closed := false
	ui.OnCleanup(func() {
		closed = true
		if cancel != nil {
			cancel()
		}
	})
	selectedFiles := func(selected []chosenFile, err error) {
		if closed || x.page.Peek() != "upload" || x.busy {
			return
		}
		if errors.Is(err, errNoMedia) {
			problem.Set(tr("upload.empty"))
			return
		}
		if err != nil {
			problem.Set(tr("upload.canTReadFileSelectIt"))
			return
		}
		if len(selected) == 0 {
			return
		}
		if len(selected) > maxUploadFiles {
			problem.Set(tr("upload.selectUpTo512Files"))
			return
		}
		files := selected
		operation = rand.Text()
		operations = make([]string, len(files))
		allPictures := len(files) > 1
		for i, f := range files {
			operations[i] = rand.Text()
			if f.relative != "" {
				allPictures = false
			}
			switch strings.ToLower(path.Ext(f.name)) {
			case ".jpg", ".jpeg", ".png", ".webp", ".gif":
			default:
				allPictures = false
			}
		}
		images.Set(allPictures)
		comic.Set(false)
		output.Set("")
		target.Set("")
		browsing.Set(true)
		name := files[0].name
		details.title.Set(strings.TrimSuffix(name, path.Ext(name)))
		problem.Set("")
		selection.Set(files)
		selecting.Set(false)
	}
	choose := func(folder bool) {
		if !x.busy && (!folder || x.batchAllowed()) {
			picker(folder, selectedFiles)
		}
	}
	x.installDrop(selectedFiles)
	submit := func() {
		if x.busy {
			return
		}
		files := selection.Peek()
		y, ok := parseYear(details.year.Peek())
		if !ok {
			problem.Set(tr("upload.yearMustBeAnIntegerFrom"))
			return
		}
		if len(files) == 0 {
			problem.Set(tr("upload.selectFilesFirst"))
			return
		}
		if target.Peek() == "" {
			problem.Set(tr("upload.chooseADestination"))
			return
		}
		newNames, existing, ok := x.shelfIndex().ResolveUpload(folderNames(details.folders.Peek()), details.selectedShelves.Peek())
		if !ok {
			problem.Set(tr("upload.duplicateCollectionNamePickAnExisting"))
			return
		}
		bundle := comic.Peek()
		m := wire.Upload{
			Physical: x.diskTarget(target.Peek()), OutputName: output.Peek(),
			FolderRevision: x.data.FolderRevision, Operation: operation,
			Destination: target.Peek(), Count: len(files),
			Title: details.title.Peek(), Year: y, Author: details.author.Peek(),
			Tags: details.tags.Peek(), Alias: details.alias.Peek(), Summary: details.summary.Peek(),
			CollectionIDs: existing, Folders: newNames,
		}
		if files[0].relative != "" && !m.Physical {
			problem.Set(tr("upload.chooseADiskFolder"))
			return
		}
		m.Relative = files[0].relative
		ctx, stop := context.WithTimeout(context.Background(), 30*time.Minute)
		cancel = stop
		initial := uploadProgress{total: uploadBytes(files), name: files[0].uploadLabel(m.OutputName, bundle), count: len(files), index: 1}
		if bundle {
			initial.name = tr("upload.comicBundle") + " · " + initial.name
			initial.count = 1
		}
		progress.Set(initial)
		generation := x.generation
		post := func(snapshot uploadProgress) {
			x.context.Post(func() {
				if !closed && generation == x.generation && ctx.Err() == nil {
					progress.Set(snapshot)
				}
			})
		}
		pending.Set(true)
		problem.Set("")
		x.withFeedback(func() (wire.Reply, error) {
			defer stop()
			var r wire.Reply
			var e error
			if bundle || len(files) == 1 {
				r, e = x.uploadFiles(ctx, m, files, initial.reporter(initial.total, post))
			} else {
				m.Title, m.OutputName, m.Count = "", "", 1
				for i, file := range files {
					if ctx.Err() != nil {
						break
					}
					initial.index, initial.name = i+1, file.uploadLabel("", false)
					m.Operation = operations[i]
					m.Relative = file.relative
					r, e = x.uploadFiles(ctx, m, []chosenFile{file}, initial.reporter(file.bytes(), post))
					if e != nil {
						e = fmt.Errorf(tr("upload.completedDSW"), i, initial.name, e)
						break
					}
					initial.sent += file.bytes()
				}
			}
			if ctx.Err() != nil {
				return wire.Reply{}, errors.New(tr("upload.uploadInterruptedCheckTheLibraryTo"))
			}
			return r, e
		}, func(r wire.Reply) {
			x.tab = ""
			x.page.Set("loading")
			x.refresh()
		}, func(e error) { pending.Set(false); problem.Set(e.Error()) })
	}
	ui.Column().Style(full, s.MaxWidth(840), s.AlignSelf(s.Center), s.Gap(16)).Children(func() {
		ui.Row().Style(full, s.Align(s.Center), s.Gap(12)).Children(func() {
			pathAction("path.back", tr("common.back"), "←", func() {
				if !x.busy {
					x.page.Set("library")
				}
			})
			x.heading(tr("upload.uploadMedia"))
		})
		ui.Dynamic(func() {
			if msg := problem.Get(); msg != "" {
				note(msg)
			}
		})
		styled(ui.Column().Style(full, s.Padding(20), s.Gap(16), s.Background(surface)), "form", "").Children(func() {
			ui.Dynamic(func() {
				files := selection.Get()
				if pending.Get() {
					uploadIndicator(progress, func() {
						if cancel != nil {
							cancel()
						}
					})
					return
				}
				if selecting.Get() {
					x.uploadSource(choose)
					if len(files) > 0 {
						line(func() { tool(tr("common.cancel"), func() { problem.Set(""); selecting.Set(false) }) })
					}
					return
				}
				uploadSummary(files, func() { problem.Set(""); selecting.Set(true) })
				if images.Get() {
					checkField(comic, tr("upload.combineImagesIntoACbzIn"))
				}
				rule()
				ui.Dynamic(func() {
					if browsing.Get() {
						x.uploadDestination(files[0].relative != "", func(dir string) { target.Set(dir); problem.Set(""); browsing.Set(false) })
						return
					}
					dir := target.Get()
					uploadLocation(dir, func() { browsing.Set(true) })
					single := len(files) == 1 || comic.Get()
					if single && x.diskTarget(dir) {
						hint := files[0].defaultName(comic.Get())
						uploadField(tr("upload.fileNameOnDisk")+" · "+tr("upload.keepOriginal"), func() {
							textField(output).Label(tr("upload.fileNameOnDisk")).Placeholder(hint).Style(full)
						})
					} else if !single {
						note(tr("upload.importFilesUnderTheirOriginalNames"))
					}
					rule()
					ui.Dynamic(func() {
						expanded := more.Get()
						disclosure(tr("upload.detailsAndCollectionsOptional"), expanded, func() { more.Set(!expanded) })
						if !expanded {
							return
						}
						x.uploadDetails(details, single)
					})
					rule()
					line(func() {
						ui.Text(tr("upload.existingFilesAreKeptCollectionsAre")).Style(s.TextColor(quiet), s.FontSize(13), s.MinWidth(160), s.Grow(1))
						uploadAction("upload.submit", tr("upload.uploadAndImport"), submit)
					})
				})
			})
		})
	})
}
