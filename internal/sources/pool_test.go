package sources

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/aki-colt/lightstack/internal/wire"
)

func TestLeaseLifecycle(t *testing.T) {
	for _, n := range []int{-1, 0, MaxVMs + 1} {
		if _, err := NewServer(n); err == nil {
			t.Fatal("invalid capacity", n)
		}
	}
	p := newPool(2, 20*time.Millisecond)
	defer p.close()
	a, _ := p.take(t.Context())
	b, _ := p.take(t.Context())
	if a.vm == b.vm {
		t.Fatal("shared VM")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer cancel()
	if _, err := p.take(ctx); err == nil {
		t.Fatal("blocked lease did not cancel")
	}
	p.retire()
	p.put(a, true)
	p.put(b, true)
	if !a.vm.IsClosed() || !b.vm.IsClosed() {
		t.Fatal("obsolete VM retained")
	}
	c, _ := p.take(t.Context())
	p.put(c, true)
	deadline := time.Now().Add(time.Second)
	for p.count() != 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if p.count() != 0 {
		t.Fatal("idle VM retained")
	}
}

func TestLocalIsolation(t *testing.T) {
	h := New()
	defer h.Close()
	if h.pool.count() != 1 {
		t.Fatal("missing local VM")
	}
	code, err := compile("if leaked then return nil end leaked=true emit(get(..., 'title')) return false")
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := range 96 {
		wg.Go(func() {
			title := string(rune('A' + i%26))
			var out wire.SourceResult
			if h.pool.run(t.Context(), code, []byte("{\"title\":\""+title+"\"}"), &out) != nil || len(out.Hits) != 1 || out.Hits[0].Title != title {
				t.Error("cross-request state", i)
			}
		})
	}
	wg.Wait()
	if h.pool.count() != 1 {
		t.Fatal("local pool grew")
	}
}

func BenchmarkLuaPool(b *testing.B) {
	h, _ := NewServer(2)
	defer h.Close()
	p, _ := compile(openLibrary)
	input := []byte(`{"numFound":1,"docs":[{"title":"Test"}]}`)
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			var r wire.SourceResult
			if h.pool.run(b.Context(), p, input, &r) != nil {
				b.Error("parse")
			}
		}
	})
}
func parse(ctx context.Context, script string, data []byte, out *wire.SourceResult) error {
	p := newPool(1, 0)
	defer p.close()
	proto, err := compile(script)
	if err != nil {
		return err
	}
	return p.run(ctx, proto, data, out)
}
