package sources

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aki-colt/lightstack/internal/wire"
)

func TestTagsByCatalog(t *testing.T) {
	for _, test := range []struct{ id, script, data, want string }{
		{"artic", artic, strings.Replace(museumPage, `"id":123`, `"classification_titles":["Painting","japanese"],"subject_titles":["Painting","Landscape","JAPANESE"],"id":123`, 1), "Painting, japanese, Landscape"},
		{"openlibrary", openLibrary, strings.Replace(bookPage, `"key":`, `"subject":["Children's books","History","  Red   Bird  "],"key":`, 1), "Children's books, History, Red Bird"},
		{"crossref", crossref, strings.Replace(paperPage, `"DOI":`, `"subject":["Media","media","艺术"],"DOI":`, 1), "Media, 艺术"},
		{"crossref", crossref, strings.Replace(paperPage, `"DOI":`, `"subject":[],"DOI":`, 1), ""},
	} {
		out := wire.SourceResult{ID: test.id, Page: 2}
		if err := parse(t.Context(), test.script, []byte(test.data), &out); err != nil || len(out.Hits) == 0 || out.Hits[0].Tags != test.want {
			t.Error(test.id, out, err)
			continue
		}
		for _, hit := range out.Hits[1:] {
			if hit.Tags != "" {
				t.Error("labels leaked between records", hit)
			}
		}
	}
}

func TestTagsBoundedStringsOnly(t *testing.T) {
	tags := func(value any) string {
		t.Helper()
		doc, err := json.Marshal(map[string]any{"docs": []any{map[string]any{"title": "No inferred tags", "subject": value}}, "numFound": 1})
		if err != nil {
			t.Fatal(err)
		}
		out := wire.SourceResult{ID: "openlibrary", Page: 1}
		if err := parse(t.Context(), openLibrary, doc, &out); err != nil || len(out.Hits) != 1 {
			t.Fatal(out, err)
		}
		return out.Hits[0].Tags
	}
	for _, raw := range []any{nil, true, "scalar", map[string]string{"label": "nested"}, []any{true, 42, nil, []any{"nested"}, map[string]string{"name": "tag"}}} {
		if got := tags(raw); got != "" {
			t.Error("non-array or nested", got)
		}
	}
	invalid := []any{"ab\x00c", "bidi\u202econtrol", "A, B", "甲，乙", "甲、乙", "A;B", "    ", strings.Repeat("Z", 65536), strings.Repeat("雪", 65), "Valid"}
	if got := tags(invalid); got != "Valid" {
		t.Fatal("malformed tags", got)
	}
	max := strings.Repeat("雨", 64)
	if got := tags([]string{max}); got != max {
		t.Fatal("lost whole tag", got)
	}
	var labels []string
	for i := range 50 {
		labels = append(labels, fmt.Sprint(i))
	}
	if got := tags(labels); got != strings.Join(labels[:12], ", ") {
		t.Fatal("label count", got)
	}
	blank := make([]string, 32)
	if got := tags(append(blank, "past the limit")); got != "" {
		t.Fatal("unbounded input", got)
	}
	labels = nil
	for i := range 10 {
		labels = append(labels, strings.Repeat("木", 63)+fmt.Sprint(i))
	}
	if got := tags(labels); got != strings.Join(labels[:4], ", ") || len(got) > 768 {
		t.Fatal("byte budget", len(got), got)
	}
}

func TestTagsPreserveCachedArtworkSelection(t *testing.T) {
	h := New()
	now := time.Now()
	h.now = func() time.Time { return now }
	calls := 0
	const second = "12345678-1234-1234-1234-123456789abc"
	first := strings.Replace(sampleRecord, `"id":123`, `"subject_titles":[["nested"]],"id":123`, 1)
	next := strings.Replace(sampleRecord, `"id":123`, `"classification_titles":["Garden"],"id":124`, 1)
	next = strings.Replace(next, sampleImageID, second, 1)
	h.client.Transport = roundTrip(func(req *http.Request) (*http.Response, error) {
		calls++
		return reply(200, strings.Replace(museumPage, sampleRecord, first+","+next, 1)), nil
	})
	got := h.Search(t.Context(), "reader", "artic", "Pond", 2)
	if got.Status != "ok" || len(got.Hits) != 2 || got.Hits[0].Tags != "" || got.Hits[1].Tags != "Garden" {
		t.Fatal(got)
	}
	got.Hits[1].Tags = "changed"
	again := h.Search(t.Context(), "reader", "artic", "Pond", 2)
	if calls != 1 || len(again.Hits) != 2 || again.Hits[1].Tags != "Garden" {
		t.Fatal("mutable cache", again)
	}
	now = now.Add(time.Second)
	key, _ := lookupKey("reader", "Pond", 2)
	p := h.providers["artic"]
	if _, err := p.reserveImage(t.Context(), key, 0, second, h.now); err != invalid {
		t.Fatal("wrong ordinal admitted")
	}
	hit, err := p.reserveImage(t.Context(), key, 1, second, h.now)
	if err != nil || hit != again.Hits[1] || calls != 1 {
		t.Fatal("lost original index", hit, err)
	}
}

func TestLiveCatalogTags(t *testing.T) {
	if os.Getenv("LIGHTSTACK_TEST_CATALOG_TAGS") != "1" {
		t.Skip("set LIGHTSTACK_TEST_CATALOG_TAGS=1 for one metadata query per catalog")
	}
	h := New()
	for _, test := range []struct{ id, query string }{
		{"artic", "Water Lilies Claude Monet"},
		{"openlibrary", "The Wind in the Willows"},
		{"crossref", "Renewable energy"},
	} {
		r := h.Search(t.Context(), "reader", test.id, test.query, 1)
		n := 0
		for _, hit := range r.Hits {
			if hit.Tags != "" {
				n++
			}
		}
		t.Logf("%s status=%s, tagged=%d/%d", test.id, r.Status, n, len(r.Hits))
		if r.Status != "ok" || len(r.Hits) == 0 || test.id != "crossref" && n == 0 {
			t.Errorf("%s returned no usable metadata", test.id)
		}
	}
}
