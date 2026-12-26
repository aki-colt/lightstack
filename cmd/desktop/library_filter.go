package main

import (
	"cmp"
	"iter"
	"slices"
	"strings"

	"github.com/aki-colt/lightstack/internal/wire"
)

const libraryPageSize = 24

type libraryFilter struct {
	resumed                 bool
	query, tag, kind, order string
}

type librarySelection struct {
	indexes []int
	partial bool
}

func splitTags(raw string) iter.Seq[string] {
	return strings.FieldsFuncSeq(raw, func(r rune) bool { return strings.ContainsRune(",，;；、\n\r", r) })
}

// Keep the first spelling of each label, including internal spaces.
func libraryTags(items []wire.Item) []string {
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

// Project positions rather than moving the shared items used by favorites.
func (f libraryFilter) selectItems(items []wire.Item) librarySelection {
	result := librarySelection{indexes: make([]int, 0, len(items))}
	words := strings.Fields(strings.ToLower(f.query))
	tag := strings.TrimSpace(f.tag)
	for i := range items {
		it := &items[i]
		if it.Unsorted || f.resumed && it.Resume <= 0 || f.kind != "" && it.Kind != f.kind {
			continue
		}
		if it.Deferred && (len(words) != 0 || tag != "") {
			result.partial = true
		}
		if tag != "" && !matchesTag(it.Tags, tag) || !matchesLibraryWords(it, words) {
			continue
		}
		result.indexes = append(result.indexes, i)
	}
	switch f.order {
	case "title", "-title":
		titles := make([]string, len(items))
		for _, i := range result.indexes {
			titles[i] = strings.ToLower(items[i].Title)
		}
		slices.SortStableFunc(result.indexes, func(i, j int) int {
			if f.order == "-title" {
				i, j = j, i
			}
			return strings.Compare(titles[i], titles[j])
		})
	case "year", "-year":
		slices.SortStableFunc(result.indexes, func(i, j int) int {
			a, b := items[i].Year, items[j].Year
			if a == 0 || b == 0 {
				return cmp.Compare(b, a)
			}
			if f.order == "-year" {
				a, b = b, a
			}
			return cmp.Compare(a, b)
		})
	}
	return result
}

func (r librarySelection) page(n int) ([]int, int) {
	pages := (len(r.indexes) + libraryPageSize - 1) / libraryPageSize
	if n < 0 || n >= pages {
		return nil, pages
	}
	start := n * libraryPageSize
	return r.indexes[start:min(start+libraryPageSize, len(r.indexes))], pages
}
