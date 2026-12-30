package mediafilter

import (
	"slices"
	"testing"

	"github.com/aki-colt/lightstack/internal/wire"
)

func TestWorksGroupCoverImagesWithoutChangingInventory(t *testing.T) {
	items := []wire.Item{
		{ID: "poster", Kind: "image", CoverID: "poster", MetadataRevision: "poster", Year: 2024},
		{ID: "v", Kind: "video", CoverID: "poster"},
		{ID: "v2", Kind: "video", CoverID: "poster"},
		{ID: "loose", Kind: "image", CoverID: "loose", Unsorted: true},
		{ID: "album", Kind: "audio", CoverID: "loose"},
		{ID: "art", Kind: "image", CoverID: "art"},
		{ID: "cover", Kind: "image", CoverID: "cover", MetadataRevision: "edit"},
		{ID: "book", Kind: "book", CoverID: "cover"},
		{ID: "saved", Kind: "image", CoverID: "saved", Unsorted: true},
		{ID: "v3", Kind: "video", CoverID: "saved"},
	}
	before := slices.Clone(items)
	works := Works(items, []wire.Membership{{Item: "saved"}})
	if n := len(works); n != 8 {
		t.Fatalf("expected 8 works, got %d", n)
	}
	if works[0].ID != "v" || works[0].CoverID != "poster" || works[3].ID != "art" || works[4].ID != "cover" || works[6].ID != "saved" || works[6].Unsorted {
		t.Fatal(works)
	}
	if !slices.Equal(items, before) {
		t.Fatal("inventory changed")
	}
	if n := len(Works(items[:1], nil)); n != 1 {
		t.Fatal("self-referencing artwork disappeared")
	}
}

func TestWorksPreservesCuratedArtwork(t *testing.T) {
	for _, art := range []wire.Item{{Author: "Artist"}, {Alias: "Print"}, {Tags: "art"}, {Summary: "notes"}, {Deferred: true}} {
		art.ID, art.Kind, art.Unsorted = "cover", "image", true
		items := []wire.Item{{ID: "film", Kind: "video", CoverID: art.ID}, art}
		if got := Works(items, nil); len(got) != 2 || got[1].Unsorted || !items[1].Unsorted {
			t.Fatalf("lost independently catalogued art: %+v", art)
		}
	}
}
