package sources

import (
	"testing"
	"time"

	"github.com/aki-colt/lightstack/internal/wire"
)

func TestCachedSelection(t *testing.T) {
	h := New()
	now := time.Now()
	h.now = func() time.Time { return now }
	hit := wire.Hit{Title: "Water Lilies", URL: "https://www.artic.edu/artworks/16568"}
	key, _ := lookupKey("reader", "Monet", 1)
	h.providers["artic"].cache[key] = entry{expires: now.Add(time.Minute), result: wire.SourceResult{Status: "ok", Hits: []wire.Hit{hit}}}
	if got, ok := h.CachedHit("reader", "artic", "Monet", 1, 0); !ok || got != hit {
		t.Fatal(got)
	}
	for _, test := range []struct {
		user, id    string
		page, index int
	}{{"another", "artic", 1, 0}, {"reader", "unknown", 1, 0}, {"reader", "artic", 1, -1}, {"reader", "artic", 2, 0}, {"reader", "artic", 1, 1}} {
		if _, ok := h.CachedHit(test.user, test.id, "Monet", test.page, test.index); ok {
			t.Fatal("stale or foreign selection", test)
		}
	}
	now = now.Add(time.Minute)
	if _, ok := h.CachedHit("reader", "artic", "Monet", 1, 0); ok {
		t.Fatal("expired selection")
	}
}
