package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

type blockedSearch struct {
	started chan string
	allow   chan struct{}
}

func (s blockedSearch) Search(ctx context.Context, user, id, query string, page int) wire.SourceResult {
	s.started <- id
	select {
	case <-ctx.Done():
		return wire.SourceResult{ID: id, Status: "timeout"}
	case <-s.allow:
	}
	status := "ok"
	if id == "crossref" {
		status = "unavailable"
	}
	return wire.SourceResult{ID: id, Page: page, Status: status}
}

func TestSourceGrantsAndParallelSearch(t *testing.T) {
	a, e := Open(t.Context(), t.TempDir(), "sqlite", ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	run := func(user string, c wire.Command, want error) wire.Reply {
		t.Helper()
		r, e := a.Run(ctx, user, "session", c)
		if !errors.Is(e, want) {
			t.Fatalf("%v got %v wanted %v", c, e, want)
		}
		return r
	}
	query := wire.Command{Op: "sources.search", Query: "Map", Page: 1}
	settings := wire.Command{Op: "sources.set", Sources: []string{"openlibrary", "crossref"}}
	run("a", query, store.ErrInvalid)
	run("a", settings, store.ErrInvalid)
	service := blockedSearch{make(chan string, 8), make(chan struct{})}
	if a.ConfigureSources([]string{"unknown"}, service) == nil {
		t.Fatal("unknown operator source")
	}
	if e := a.ConfigureSources(settings.Sources, service); e != nil {
		t.Fatal(e)
	}
	run("a", query, store.ErrInvalid)
	run("a", settings, nil)
	run("a", settings, store.ErrConflict)
	run("b", query, store.ErrInvalid)
	lib := run("a", wire.Command{Op: "library"}, nil)
	if lib.DiscoveryTitle != "发现" || len(lib.Providers) != 2 || !lib.Providers[0].Enabled || lib.SourceRevision == "" {
		t.Fatal(lib)
	}
	for _, c := range []wire.Command{
		{Op: "sources.search", Query: "Map", Page: 1, Sources: []string{"openlibrary", "unknown"}},
		{Op: "sources.search", Query: "Map", Page: 1, Sources: []string{"openlibrary", "openlibrary"}},
		{Op: "sources.search", Query: "Map", Page: 11},
		{Op: "sources.search", Query: "  ", Page: 1},
	} {
		run("a", c, store.ErrInvalid)
	}
	if len(service.started) > 0 {
		t.Fatal("unexpected external action")
	}
	done := make(chan wire.Reply, 1)
	go func() { r, _ := a.Run(ctx, "a", "session", query); done <- r }()
	for range 2 {
		select {
		case <-service.started:
		case <-time.After(time.Second):
			t.Fatal("serialized provider searches")
		}
	}
	close(service.allow)
	r := <-done
	if len(r.Results) != 2 || r.Results[0].Status != "ok" || r.Results[1].Status != "unavailable" {
		t.Fatal(r.Results)
	}
	query.Sources = []string{"crossref"}
	run("a", query, nil)
	if len(service.started) != 1 || <-service.started != "crossref" {
		t.Fatal("subset ignored")
	}
	settings.Revision = lib.SourceRevision
	settings.Sources = []string{"openlibrary"}
	run("a", settings, nil)
	run("a", query, store.ErrInvalid)
	if len(service.started) != 0 {
		t.Fatal("disabled provider queried")
	}
}

func TestDisableSourcesCancelsPendingQuery(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	a, e := Open(ctx, t.TempDir(), "sqlite", ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	service := blockedSearch{make(chan string, 1), make(chan struct{})}
	ids := []string{"openlibrary"}
	if err := a.ConfigureSources(ids, service); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Run(ctx, "a", "first", wire.Command{Op: "sources.set", Sources: ids}); err != nil {
		t.Fatal(err)
	}
	view, err := a.Run(ctx, "a", "second", wire.Command{Op: "library"})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, e := a.Run(ctx, "a", "first", wire.Command{Op: "sources.search", Query: "Sample", Page: 1})
		done <- e
	}()
	select {
	case <-service.started:
	case <-ctx.Done():
		t.Fatal("not started")
	}
	if _, err = a.Run(ctx, "a", "second", wire.Command{Op: "sources.set", Revision: view.SourceRevision}); err != nil {
		t.Fatal(err)
	}
	select {
	case e := <-done:
		if !errors.Is(e, store.ErrConflict) || ctx.Err() != nil {
			t.Fatal("unexpected response", e)
		}
	case <-ctx.Done():
		t.Fatal("request still active")
	}
}
