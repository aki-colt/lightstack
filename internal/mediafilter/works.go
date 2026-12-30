package mediafilter

import "github.com/aki-colt/lightstack/internal/wire"

// Works groups scans by the host's actual cover relationships. Never infer
// relationships from names or mutate the shared disk and favorites snapshot.
func Works(items []wire.Item, memberships []wire.Membership) []wire.Item {
	// Values record whether the artwork is also saved in its own right.
	covers := make(map[string]bool)
	for i := range items {
		it := &items[i]
		if it.CoverID != "" && it.CoverID != it.ID {
			covers[it.CoverID] = false
		}
	}
	if len(covers) == 0 {
		return items
	}
	for _, edge := range memberships {
		if _, ok := covers[edge.Item]; ok {
			covers[edge.Item] = true
		}
	}
	out := make([]wire.Item, 0, len(items))
	for _, it := range items {
		if saved, used := covers[it.ID]; used && it.Kind == "image" {
			if !saved && !independentArtwork(&it) {
				continue
			}
			it.Unsorted = false
		}
		out = append(out, it)
	}
	return out
}

// A scan starts at revision ID. A later edit can change just the title.
// Year alone is inferred from filenames, including those of sidecars.
func independentArtwork(it *wire.Item) bool {
	return it.Deferred || it.MetadataRevision != "" && it.MetadataRevision != it.ID ||
		it.Tags != "" || it.Author != "" || it.Alias != "" || it.Summary != ""
}
