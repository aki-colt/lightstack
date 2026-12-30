package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"path"
	"slices"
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

func (x *screen) upload() {
	var files []chosenFile
	var operation string
	target := ui.NewSignal("")
	browsing := ui.NewSignal(false)
	output := ui.NewSignal("")
	comic := ui.NewSignal(false)
	images := ui.NewSignal(false)
	var operations []string
	more, pending := ui.NewSignal(false), ui.NewSignal(false)
	fileInfo, problem := ui.NewSignal(""), ui.NewSignal("")
	selectedShelves := ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
	title, author, folders := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
	alias, tags, year, summary := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
	var cancel context.CancelFunc
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	selectedFiles := func(selected []chosenFile, err error) {
		if x.page.Peek() != "upload" || x.busy {
			return
		}
		if err != nil {
			problem.Set(tr("upload.canTReadFileSelectIt"))
			return
		}
		if len(selected) == 0 {
			return
		}
		if len(selected) > 512 {
			problem.Set(tr("upload.selectUpTo512Files"))
			return
		}
		files = selected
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
		title.Set(strings.TrimSuffix(name, path.Ext(name)))
		if len(files) > 1 {
			name = fmt.Sprintf(tr("upload.selectedDFilesStartingWithS"), len(files), name)
		}
		fileInfo.Set(name)
		problem.Set("")

	}
	choose := func() {
		if !x.busy {
			x.chooseFiles(false, selectedFiles)
		}
	}
	x.installDrop(selectedFiles)
	submit := func() {
		if x.busy {
			return
		}
		y, ok := parseYear(year.Peek())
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
		newNames, existing, ok := x.shelfIndex().ResolveUpload(folderNames(folders.Peek()), selectedShelves.Peek())
		if !ok {
			problem.Set(tr("upload.duplicateCollectionNamePickAnExisting"))
			return
		}
		bundle := comic.Peek()
		m := wire.Upload{Physical: slices.ContainsFunc(x.data.DiskRoots, func(root string) bool { return target.Peek() == root || strings.HasPrefix(target.Peek(), root+"/") }), OutputName: output.Peek(), FolderRevision: x.data.FolderRevision, Operation: operation, Destination: target.Peek(), Count: len(files), Title: title.Peek(), Year: y, Author: author.Peek(), Tags: tags.Peek(), Alias: alias.Peek(), Summary: summary.Peek(), CollectionIDs: existing, Folders: newNames}
		if files[0].relative != "" && !m.Physical {
			problem.Set(tr("upload.chooseADiskFolder"))
			return
		}
		m.Relative = files[0].relative
		ctx, stop := context.WithTimeout(context.Background(), 30*time.Minute)
		cancel = stop
		pending.Set(true)
		problem.Set("")
		x.withFeedback(func() (wire.Reply, error) {
			defer stop()
			var r wire.Reply
			var e error
			if bundle || len(files) == 1 {
				r, e = x.uploadFiles(ctx, m, files)
			} else {
				m.Title, m.OutputName, m.Count = "", "", 1
				for i, file := range files {
					m.Operation = operations[i]
					m.Relative = file.relative
					r, e = x.uploadFiles(ctx, m, []chosenFile{file})
					if e != nil {
						e = fmt.Errorf(tr("upload.completedDSW"), i, file.name, e)
						break
					}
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
	line(func() {
		button(tr("common.back"), func() {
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
	ui.Dynamic(func() {
		if pending.Get() {
			line(func() {
				note(tr("upload.uploadingAndVerifyingFiles"))
				button(tr("upload.cancelUpload"), func() {
					if cancel != nil {
						cancel()
					}
				})
			})
			return
		}
		styled(ui.Column().Style(full, s.Padding(18), s.Gap(12), s.Background(surface)), "form", "").Children(func() {
			line(func() {
				uploadAction("upload.choose", tr("upload.chooseFiles"), choose)
				if canPickDirectory && x.data.CanManageFolders && len(x.data.DiskRoots) > 0 {
					button(tr("upload.chooseFolder"), func() {
						if !x.busy {
							x.chooseFiles(true, selectedFiles)
						}
					})
				}
				ui.Text(func() string { return fileInfo.Get() }).Style(s.Grow(1), s.MaxLines(2), s.TextColor(ink))
			})
			ui.Dynamic(func() {
				if fileInfo.Get() == "" {
					note(tr("upload.chooseVideoAudioImagesTxtEpub"))
					if canPickDirectory {
						note(tr("upload.dropMediaHereFoldersRetainSubfolders"))
					}
					return
				}
				if images.Get() {
					checkField(comic, tr("upload.combineImagesIntoACbzIn"))
				}
				if browsing.Get() {
					pick := func(dir string) { target.Set(dir); problem.Set(""); browsing.Set(false) }
					if len(x.data.DiskRoots) > 0 {
						x.diskPanel(pick).render()
					}
					for _, dir := range x.data.Destinations {
						if !slices.Contains(x.data.DiskRoots, dir) {
							action("crumb", "file.folder", dir, func() { pick(dir) }, control("button"))
						}
					}
					return
				}
				pathLine("upload.path", func() {
					currentPath(tr("upload.saveTo") + target.Get())
					button(tr("scan.changeFolder"), func() { browsing.Set(true) })
				})
				if len(files) == 1 || comic.Get() {
					hint := files[0].name
					if comic.Get() {
						hint = strings.TrimSuffix(hint, path.Ext(hint)) + ".cbz"
					}
					if slices.ContainsFunc(x.data.DiskRoots, func(root string) bool { return target.Get() == root || strings.HasPrefix(target.Get(), root+"/") }) {
						textField(output).Label(tr("upload.fileNameOnDisk")).Placeholder(tr("upload.keepOriginal") + hint).Style(full)
					}
				} else {
					note(tr("upload.importFilesUnderTheirOriginalNames"))
				}
				ui.Dynamic(func() {
					if !more.Get() {
						button(tr("upload.detailsAndCollectionsOptional"), func() { more.Set(true) })
						return
					}
					if len(files) == 1 || comic.Get() {
						textField(title).Label(tr("upload.title")).Placeholder(tr("upload.title")).Style(full)
					}
					x.uploadCollections(selectedShelves)
					textField(folders).Label(tr("nav.collections")).Placeholder(tr("upload.collectionsSeparatedByCommas")).Style(full)
					line(func() {
						textField(author).Label(tr("metadata.author")).Placeholder(tr("metadata.author")).Style(s.Grow(1))
						textField(year).Label(tr("editor.year")).Placeholder(tr("editor.year")).Style(s.Width(112))
					})
					textField(alias).Label(tr("metadata.alias")).Placeholder(tr("metadata.alias")).Style(full)
					textField(tags).Label(tr("metadata.tags")).Placeholder(tr("metadata.tags")).Style(full)
					textArea(summary).Label(tr("metadata.summary")).Placeholder(tr("metadata.summary")).Style(full, s.Height(66))
				})
				line(func() {
					uploadAction("upload.submit", tr("upload.uploadAndImport"), submit)
					note(tr("upload.existingFilesAreKeptCollectionsAre"))
				})
			})
		})
	})
}
