package legacy

import (
	"context"
	"encoding/json"
	"math"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/aki-colt/lightstack/internal/media"
	"github.com/aki-colt/lightstack/internal/wire"
)

type location struct {
	Anchor, ID, Name, Description string
	Done                          bool
	At                            float64
	Page                          int
}
type record struct {
	Title, Author, Alias, Summary, Tags, Cover string
	Year                                       int
}
type snapshot struct {
	Root                  string
	Folders               map[string]string
	Edges                 map[string]bool
	Positions             map[string]float64
	Marks                 map[string]location
	PriorMarks, Bookmarks map[string][]location
	Records               map[string]record
	Online                map[string]json.RawMessage
	Job                   struct{ Status string }
}

type Report struct {
	Fingerprint                                            string
	Items, Folders, Metadata, Progress, Bookmarks, Skipped int
	Omitted                                                map[string]int
	Applied                                                bool
}

func (r *Report) omit(reason string, n int) {
	if n > 0 {
		r.Skipped += n
		r.Omitted[reason] += n
	}
}

type Work struct {
	ID       string
	Info     *wire.Item
	Position *int64
	Marks    []wire.Bookmark
	Folders  []string
}
type Plan struct {
	Report
	Works map[string]*Work
}

func Build(ctx context.Context, lib *media.Library, inventory, state []byte) (Plan, error) {
	var inv Inventory
	var s snapshot
	var p Plan
	if !utf8.Valid(inventory) || !utf8.Valid(state) || json.Unmarshal(inventory, &inv) != nil || !inv.Valid() || json.Unmarshal(state, &s) != nil || s.Root == "" {
		return p, ErrInput
	}
	p.Omitted = map[string]int{}
	p.Works = map[string]*Work{}
	p.omit("online", len(s.Online))
	if s.Job.Status != "" {
		p.omit("job", 1)
	}
	indexed := map[string]wire.Item{}
	for _, it := range lib.Snapshot() {
		src, e := lib.Source(it.ID)
		if e != nil {
			return p, e
		}
		indexed[src.Path] = it
	}
	for _, file := range inv.Files {
		if e := ctx.Err(); e != nil {
			return p, e
		}
		it, ok := indexed[file.Path]
		if !ok {
			p.omit("file", 1)
			continue
		}
		src, e := lib.Source(it.ID)
		if e != nil {
			return p, e
		}
		if src.SHA256 != file.SHA256 || src.Info.Size() != file.Size {
			p.omit("changed", 1)
			continue
		}
		id, version := file.identity(inv.Prefix)
		if id == "" {
			p.omit("unsupported", 1)
			continue
		}
		if p.Works[id] != nil {
			return p, ErrInput
		}
		w := &Work{ID: it.ID}
		p.Works[id] = w
		p.Items++
		if v, ok := s.Records[id]; ok {
			w.Info = v.info(it.ID)
			if w.Info != nil {
				p.Metadata++
			} else {
				p.omit("metadata", 1)
			}
			if v.Cover != "" {
				p.omit("cover", 1)
			}
			delete(s.Records, id)
		}
		var anchors map[string]int64
		if len(s.Bookmarks[id])+len(s.PriorMarks[id]) > 0 || s.Marks[id].Anchor != "" {
			anchors, e = resolveAnchors(lib, it, file, version)
			if e != nil {
				return p, e
			}
		}
		resolve := func(anchor string) (int64, bool) {
			pos, found := anchors[anchor]
			if found && it.Kind == "comic" && lib.CheckPage(it.ID, pos) != nil {
				delete(anchors, anchor)
				return 0, false
			}
			return pos, found
		}
		if seconds, ok := s.Positions[id]; ok {
			if ms, ok := milliseconds(it, seconds); ok {
				w.Position = &ms
			} else {
				p.omit("videoPosition", 1)
			}
			delete(s.Positions, id)
		}
		history := s.PriorMarks[id]
		if mark, ok := s.Marks[id]; ok {
			history = append([]location{mark}, history...)
		}
		unused := len(history)
		for _, m := range history {
			if pos, ok := resolve(m.Anchor); ok {
				w.Position = &pos
				unused--
				if m.Done {
					p.omit("completionFlag", 1)
				}
				break
			}
		}
		p.omit("readingPosition", unused)
		delete(s.Marks, id)
		delete(s.PriorMarks, id)
		if w.Position != nil {
			p.Progress++
		}
		seen := map[string]bool{}
		for _, mark := range s.Bookmarks[id] {
			pos, ok := resolve(mark.Anchor)
			if it.Kind == "video" && mark.Anchor == "" && mark.Page == 0 {
				pos, ok = milliseconds(it, mark.At)
			}
			if !ok || len(w.Marks) >= 200 || mark.ID == "" || seen[mark.ID] || strings.TrimSpace(mark.Name) == "" || strings.ContainsAny(mark.Name, "\x00\r\n") || strings.ContainsRune(mark.Description, 0) || utf8.RuneCountInString(mark.Name) > 80 || utf8.RuneCountInString(mark.Description) > 500 {
				p.omit("bookmark", 1)
				continue
			}
			seen[mark.ID] = true
			w.Marks = append(w.Marks, wire.Bookmark{Name: mark.Name, Description: mark.Description, Position: pos})
			p.Bookmarks++
		}
		delete(s.Bookmarks, id)
	}
	p.omit("unmatchedMetadata", len(s.Records))
	p.omit("unmatchedProgress", len(s.Positions)+len(s.Marks))
	for _, v := range s.Bookmarks {
		p.omit("unmatchedBookmarks", len(v))
	}
	for _, v := range s.PriorMarks {
		p.omit("priorMarks", len(v))
	}
	if e := ctx.Err(); e != nil {
		return p, e
	}
	if err := p.collections(s); err != nil {
		return p, err
	}
	return p, nil
}

func milliseconds(it wire.Item, seconds float64) (int64, bool) {
	if it.Kind != "video" || it.DurationMS <= 0 || seconds < 0 || seconds > float64(it.DurationMS)/1000 {
		return 0, false
	}
	return int64(math.Round(seconds * 1000)), true
}
func (v record) info(id string) *wire.Item {
	if v.Year < 0 || v.Year > 9999 || len(v.Title) > 240 || len(v.Summary) > 12000 || len(v.Author) > 1600 || len(v.Alias) > 1600 || len(v.Tags) > 1600 || strings.ContainsRune(v.Title+v.Author+v.Alias+v.Tags+v.Summary, 0) {
		return nil
	}
	it := &wire.Item{ID: id, Title: v.Title, Year: v.Year, Author: v.Author, Tags: v.Tags, Summary: v.Summary, Alias: v.Alias}
	if data, _ := json.Marshal(it); len(data) > 32768 {
		return nil
	}
	return it
}

// Preserve multiple parents as distinct paths in the current flat folder UI.
// Bound expansion of shared subtrees and reject cycles or ambiguous labels.
func (p *Plan) collections(s snapshot) error {
	children := map[string][]string{}
	for edge, active := range s.Edges {
		if !active {
			continue
		}
		parent, id, ok := strings.Cut(edge, "/")
		if !ok || id == "" || strings.Contains(id, "/") || id == "root" || parent == "" {
			return ErrInput
		}
		if parent != "root" && s.Folders[parent] == "" {
			p.omit("orphanLink", 1)
			continue
		}
		children[parent] = append(children[parent], id)
	}
	const rootLabel = "★"
	labels := map[string]string{rootLabel: "root"}
	active, visited := map[string]bool{}, map[string]bool{}
	budget := 100000
	var walk func(string, string, int) error
	walk = func(parent, label string, depth int) error {
		if depth > 32 || active[parent] {
			return ErrInput
		}
		active[parent] = true
		defer delete(active, parent)
		for _, id := range children[parent] {
			budget--
			if budget < 0 {
				return ErrInput
			}
			if name, ok := s.Folders[id]; ok {
				if strings.TrimSpace(name) == "" || strings.ContainsAny(name, "/\x00") || p.Works[id] != nil {
					return ErrInput
				}
				next := name
				if depth > 0 {
					next = label + "/" + name
				}
				if len(next) > 96 {
					p.omit("longFolder", 1)
					continue
				}
				if prev := labels[next]; prev != "" && prev != id {
					return ErrInput
				}
				labels[next] = id
				visited[id] = true
				if len(children[id]) == 0 {
					p.omit("emptyFolder", 1)
				}
				if e := walk(id, next, depth+1); e != nil {
					return e
				}
			} else if w := p.Works[id]; w != nil {
				w.Folders = append(w.Folders, label)
				p.Folders++
			} else {
				p.omit("unmatchedLink", 1)
			}
		}
		return nil
	}
	if e := walk("root", rootLabel, 0); e != nil {
		return e
	}
	p.omit("unreachableFolder", len(s.Folders)-len(visited))
	for _, w := range p.Works {
		slices.Sort(w.Folders)
	}
	return nil
}
