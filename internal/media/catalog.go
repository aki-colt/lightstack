package media

import (
	"io/fs"
	"os"
	"path/filepath"
)

// Source describes a local scan to the offline operator. Never return it over HTTP.
type Source struct {
	Path, SHA256 string
	Info         os.FileInfo
}

func (l *Library) Source(id string) (Source, error) {
	owner, x, ok := l.lookup(id)
	if !ok {
		return Source{}, fs.ErrInvalid
	}
	f, e := owner.openFile(x)
	if e != nil {
		return Source{}, e
	}
	defer f.Close()
	return Source{filepath.ToSlash(x.name), x.digest, x.info}, nil
}

// Annotate overlays descriptive fields only at startup. The version and
// technical properties always come from the current scan.
func (l *Library) Annotate(records map[string]Item) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i, it := range l.Items {
		v, ok := records[it.ID]
		if !ok {
			continue
		}
		if v.Title != "" {
			it.Title = v.Title
		}
		if v.Year != 0 {
			it.Year = v.Year
		}
		it.Author, it.Alias, it.Tags, it.Summary = v.Author, v.Alias, v.Tags, v.Summary
		x := l.files[it.ID]
		x.item = it
		l.files[it.ID] = x
		l.Items[i] = it
	}
}

func (l *Library) ComicNames(id string) ([]string, error) {
	owner, x, ok := l.lookup(id)
	if !ok || x.item.Kind != "comic" {
		return nil, fs.ErrInvalid
	}
	f, e := owner.openFile(x)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	members, e := comicFiles(f, x.info.Size())
	if e != nil {
		return nil, e
	}
	names := make([]string, len(members))
	for i, z := range members {
		names[i] = z.Name
	}
	return names, nil
}

// PageAt converts a Unicode character offset to the containing reader page.
func PageAt(offset int) int64 { return int64(offset / pageRunes) }
