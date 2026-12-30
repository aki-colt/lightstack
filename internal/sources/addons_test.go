package sources

import (
	"crypto/sha256"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/aki-colt/lightstack/internal/addons"
	"github.com/aki-colt/lightstack/internal/wire"
)

func writeFixture(t *testing.T, dir, version, script string, enabled bool) {
	t.Helper()
	write := func(file string, b []byte) {
		if err := os.WriteFile(filepath.Join(dir, file), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	id := "org.example.books"
	asset := addons.Asset{URL: "icon.jpg", SHA256: fmt.Sprintf("%064d", 1)}
	pkg, _ := json.Marshal(map[string]string{"ID": id, "Version": version, "Connector": "openlibrary", "Lua": script})
	e := addons.Entry{Type: "source", ID: id, Name: "Books", Author: "Example", Version: version, API: addons.API, LightStack: addons.Host, Description: "Metadata", Changes: "Initial", Repository: "https://example.org/books", Capabilities: []string{"source.search", "source.metadata"}, Permissions: []string{"network.host-allowlist"}, Icon: asset, Preview: asset, Package: addons.Asset{URL: "books.json", SHA256: fmt.Sprintf("%x", sha256.Sum256(pkg))}}
	index, _ := json.Marshal(addons.Index{Schema: 1, Entries: []addons.Entry{e}})
	write("books.json", pkg)
	write("index.json", index)
	active := []string{}
	if enabled {
		active = append(active, id)
	}
	b, _ := json.Marshal(active)
	write("enabled.json", b)
}

func TestHotPackages(t *testing.T) {
	dir := t.TempDir()
	h := New()
	defer h.Close()
	now := time.Now()
	h.now = func() time.Time { return now }
	grants := []string{"openlibrary"}
	const v1 = `return title, first("author_name"), publisher, year`
	const v2 = `return title, first("publisher"), publisher, year`
	writeFixture(t, dir, "1.0.0", v1, false)
	if h.reload(dir, grants) != nil {
		t.Fatal("install")
	}
	started, release := make(chan struct{}), make(chan struct{})
	block := false
	h.client.Transport = roundTrip(func(req *http.Request) (*http.Response, error) {
		if req.URL.Host != "openlibrary.org" {
			t.Error("grant")
		}
		if block {
			close(started)
			<-release
		}
		return reply(200, bookPage), nil
	})
	search := func() wire.SourceResult { return h.Search(t.Context(), "reader", "openlibrary", "test", 1) }
	check := func(author string) {
		t.Helper()
		now = now.Add(2 * time.Second)
		r := search()
		if len(r.Hits) == 0 || r.Hits[0].Author != author || r.Hits[0].URL != "https://openlibrary.org/works/OL123W" {
			t.Fatalf("expected %q, got %+v", author, r)
		}
	}
	check("A, B")
	writeFixture(t, dir, "1.0.0", v1, true)
	if h.reload(dir, []string{"crossref"}) == nil || h.reload(dir, grants) != nil {
		t.Fatal("grant or activation")
	}
	now = now.Add(2 * time.Second)
	block = true
	old := make(chan wire.SourceResult, 1)
	go func() { old <- search() }()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("old cache reused")
	}
	writeFixture(t, dir, "1.1.0", v2, true)
	if h.reload(dir, grants) != nil {
		t.Fatal("upgrade")
	}
	close(release)
	if r := <-old; len(r.Hits) == 0 || r.Hits[0].Author != "A" {
		t.Fatal("in-flight request changed", r)
	}
	block = false
	check("C")
	for _, bad := range []string{"while true do end", `return title, os.execute("id"), publisher, year`, `return title, first("author_name"), publisher, year; emit("bad")`, `return title, work, publisher, year`} {
		writeFixture(t, dir, "1.2.0", bad, true)
		if h.reload(dir, grants) == nil {
			t.Fatal("unsafe Lua")
		}
	}
	check("C")
	writeFixture(t, dir, "1.0.0", v1, true)
	if h.reload(dir, grants) != nil {
		t.Fatal("rollback")
	}
	check("A")
	if err := os.WriteFile(filepath.Join(dir, "books.json"), []byte("{}"), 0600); err != nil || h.reload(dir, grants) == nil {
		t.Fatal("bad digest")
	}
	check("A")
	writeFixture(t, dir, "1.0.0", v1, false)
	if h.reload(dir, grants) != nil {
		t.Fatal("disable")
	}
	check("A, B")
	if err := os.WriteFile(filepath.Join(dir, "index.json"), []byte(`{"Schema":1,"Entries":[]}`), 0600); err != nil || h.reload(dir, grants) != nil {
		t.Fatal("uninstall")
	}
	check("A, B")
}

func TestOperatorMirror(t *testing.T) {
	dir, media := t.TempDir(), t.TempDir()
	grants := []string{"openlibrary"}
	if CheckMirror(media, media, grants) == nil || CheckMirror(media, dir, nil) == nil || CheckMirror(media, dir, grants) != nil {
		t.Fatal("directory boundary")
	}
	host, err := NewServer(2)
	if err != nil {
		t.Fatal(err)
	}
	defer host.Close()
	writeFixture(t, dir, "1.0.0", `return title, first("author_name"), publisher, year`, true)
	host.client.Transport = roundTrip(func(req *http.Request) (*http.Response, error) { return reply(200, bookPage), nil })
	rejected := make(chan error, 1)
	if err = host.StartMirror(t.Context(), dir, grants, func(e error) { rejected <- e }); err != nil {
		t.Fatal(err)
	}
	check := func(want string) {
		t.Helper()
		result := host.Search(t.Context(), "reader", "openlibrary", "tea", 1)
		if len(result.Hits) == 0 || result.Hits[0].Author != want {
			t.Fatal(result)
		}
	}
	check("A")
	writeFixture(t, dir, "2.0.0", "while true do end", true)
	select {
	case <-rejected:
	case <-time.After(5 * time.Second):
		t.Fatal("invalid update not reported")
	}
	check("A")
	writeFixture(t, dir, "2.0.1", `return title, first("publisher"), publisher, year`, true)
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, ok := host.CachedHit("reader", "openlibrary", "tea", 1, 0); !ok {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("no hot update")
		}
		time.Sleep(30 * time.Millisecond)
	}
	check("C")
}

func TestConnectorGuardrails(t *testing.T) {
	for _, tt := range []struct{ id, data string }{
		{"artic", `{"pagination":{"total":2,"current_page":1},"data":[{"title":"Restricted","is_public_domain":false},{"title":"Free","is_public_domain":true,"id":2,"image_id":"aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"}]}`},
		{"crossref", paperPage},
		{"openlibrary", bookPage},
	} {
		pkg := sourcePackage{Connector: tt.id, Lua: `return title, author, publisher, year`}
		program, err := pkg.prepare()
		if err != nil {
			t.Fatal(err)
		}
		h := New()
		out := wire.SourceResult{ID: tt.id, Page: 1}
		if h.pool.run(t.Context(), program, []byte(tt.data), &out) != nil || len(out.Hits) == 0 || out.Hits[0].URL == "" {
			t.Fatal(tt.id, out)
		}
		if tt.id == "artic" && (len(out.Hits) != 1 || out.Hits[0].Title != "Free") {
			t.Fatal("public domain filter lost")
		}
		h.Close()
	}
}
