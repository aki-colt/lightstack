package mediafilter

import (
	"fmt"
	"slices"
	"testing"

	"github.com/aki-colt/lightstack/internal/wire"
)

func TestLibraryFiltersCombineFields(t *testing.T) {
	items := []wire.Item{
		{Title: "日落", Alias: "Sunset", Author: "Angela Li", Tags: "绘画，Red Sky;Landscape", Kind: "image"},
		{Title: "日落", Alias: "Sunset", Author: "Angela Li", Tags: "绘画、Red Sky Study", Kind: "image"},
		{Title: "日落", Alias: "Sunset", Author: "Angela Li", Tags: "red sky", Kind: "book"},
		{Title: "日落", Deferred: true, Kind: "book"},
	}
	for _, test := range []struct {
		f           Filter
		want        []int
		wantPartial bool
	}{
		{Filter{Query: "Sunset li", Tag: " RED sky ", Kind: "image"}, []int{0}, false},
		{Filter{Query: "绘画 sky"}, []int{0, 1}, true},
		{Filter{Query: "LANDS"}, []int{0}, true},
		{Filter{Tag: "sky"}, nil, true},
		{Filter{Query: "日落", Kind: "book"}, []int{2, 3}, true},
		{Filter{Kind: "book"}, []int{2, 3}, false},
		{Filter{Query: "   ", Tag: " "}, []int{0, 1, 2, 3}, false},
	} {
		found := test.f.Select(items)
		if !slices.Equal(found.Indexes, test.want) || found.Partial != test.wantPartial {
			t.Errorf("%+v => %v", test.f, found)
		}
	}
	tags := Tags(items)
	if !slices.Equal(tags, []string{"Landscape", "Red Sky", "Red Sky Study", "绘画"}) {
		t.Fatal(tags)
	}
}

func TestLibrarySortingPreservesSnapshot(t *testing.T) {
	items := []wire.Item{{Title: "c", Year: 0}, {Title: "A", Year: 2020}, {Title: "a", Year: 1999}, {Title: "B", Year: 1999}, {Title: "z"}}
	before := slices.Clone(items)
	for order, want := range map[string][]int{
		"": {0, 1, 2, 3, 4}, "title": {1, 2, 3, 0, 4}, "-title": {4, 0, 3, 1, 2}, "year": {2, 3, 1, 0, 4}, "-year": {1, 2, 3, 0, 4},
	} {
		if got := (Filter{Order: order}).Select(items).Indexes; !slices.Equal(got, want) {
			t.Errorf("%s => %v", order, got)
		}
	}
	if !slices.Equal(items, before) {
		t.Fatal("modified shared reply")
	}
}

func TestLibrarySelectionPage(t *testing.T) {
	items := make([]wire.Item, PageSize+1)
	for i := range items {
		items[i].Title = fmt.Sprint(i)
	}
	all := Filter{}.Select(items)
	if rows, n := all.Page(0); len(rows) != PageSize || n != 2 {
		t.Fatal(rows, n)
	}
	if rows, n := all.Page(1); !slices.Equal(rows, []int{PageSize}) || n != 2 {
		t.Fatal(rows, n)
	}
	if rows, n := (Selection{}).Page(0); len(rows) != 0 || n != 0 {
		t.Fatal(rows, n)
	}
}

func TestSelectionKeepsOriginalPositionsAcrossPages(t *testing.T) {
	items := make([]wire.Item, PageSize+4)
	for i := range items {
		items[i] = wire.Item{Title: "same", Tags: "Sea；夏天", Resume: 2}
	}
	items[0].Unsorted = true
	items[1].Resume = 0
	items[2].Tags = "seaside, 夏天"
	result := (Filter{Resumed: true, Tag: "sea,夏天", Order: "title"}).Select(items)
	for n, want := range map[int][]int{-1: nil, 1: {len(items) - 1}, 2: nil} {
		if rows, total := result.Page(n); total != 2 || !slices.Equal(rows, want) {
			t.Fatal(n, rows, total)
		}
	}
}
