// Package mediafilter projects ordered positions from immutable library and catalog snapshots.
package mediafilter

import (
	"cmp"
	"iter"
	"slices"
	"strings"

	"github.com/aki-colt/lightstack/internal/wire"
)

const PageSize = 24

type Filter struct {
	Resumed                 bool
	Query, Tag, Kind, Order string
}

type Selection struct {
	Indexes []int
	Partial bool
}

func splitTags(raw string) iter.Seq[string] {
	return strings.FieldsFuncSeq(raw, func(r rune) bool { return strings.ContainsRune(",，;；、\n\r", r) })
}

// Tags keeps the first spelling of each label, including internal spaces.
func Tags(items []wire.Item) []string {
	labels := map[string]string{}
	var keys []string
	for i := range items {
		for field := range splitTags(items[i].Tags) {
			name := strings.TrimSpace(field)
			key := strings.ToLower(name)
			if key != "" && labels[key] == "" {
				labels[key] = name
				keys = append(keys, key)
			}
		}
	}
	slices.Sort(keys)
	for i, key := range keys {
		keys[i] = labels[key]
	}
	return keys
}

func matchesTag(raw, tag string) bool {
	for name := range splitTags(tag) {
		if name = strings.TrimSpace(name); name != "" && !hasTag(raw, name) {
			return false
		}
	}
	return true
}
func hasTag(raw, tag string) bool {
	for part := range splitTags(raw) {
		if strings.EqualFold(strings.TrimSpace(part), tag) {
			return true
		}
	}
	return false
}

func matchesLibraryWords(it *wire.Item, words []string) bool {
	if len(words) == 0 {
		return true
	}
	text := it.Title
	if it.Directory != "" || it.Alias != "" || it.Author != "" || it.Tags != "" {
		text = strings.Join([]string{it.Title, it.Alias, it.Author, it.Tags, it.Directory}, " ")
	}
	text = strings.ToLower(text)
	for _, word := range words {
		if !strings.Contains(text, word) {
			return false
		}
	}
	return true
}

// Select projects positions rather than moving the shared items used by favorites.
func (f Filter) Select(items []wire.Item) Selection {
	result := Selection{Indexes: make([]int, 0, len(items))}
	words := strings.Fields(strings.ToLower(f.Query))
	tag := strings.TrimSpace(f.Tag)
	for i := range items {
		it := &items[i]
		if it.Unsorted || f.Resumed && it.Resume <= 0 || f.Kind != "" && it.Kind != f.Kind {
			continue
		}
		if it.Deferred && (len(words) != 0 || tag != "") {
			result.Partial = true
		}
		if tag != "" && !matchesTag(it.Tags, tag) || !matchesLibraryWords(it, words) {
			continue
		}
		result.Indexes = append(result.Indexes, i)
	}
	switch f.Order {
	case "title", "-title":
		titles := make([]string, len(items))
		for _, i := range result.Indexes {
			titles[i] = strings.ToLower(items[i].Title)
		}
		slices.SortStableFunc(result.Indexes, func(i, j int) int {
			if f.Order == "-title" {
				i, j = j, i
			}
			return strings.Compare(titles[i], titles[j])
		})
	case "year", "-year":
		slices.SortStableFunc(result.Indexes, func(i, j int) int {
			a, b := items[i].Year, items[j].Year
			if a == 0 || b == 0 {
				return cmp.Compare(b, a)
			}
			if f.Order == "-year" {
				a, b = b, a
			}
			return cmp.Compare(a, b)
		})
	}
	return result
}

func (r Selection) Page(n int) ([]int, int) {
	pages := (len(r.Indexes) + PageSize - 1) / PageSize
	if n < 0 || n >= pages {
		return nil, pages
	}
	start := n * PageSize
	return r.Indexes[start:min(start+PageSize, len(r.Indexes))], pages
}
