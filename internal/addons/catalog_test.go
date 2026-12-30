package addons

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aki-colt/lightstack/internal/extensions/settings"
)

func sample(t *testing.T, version string) (Entry, []byte, []byte) {
	t.Helper()
	var art bytes.Buffer
	if err := jpeg.Encode(&art, image.NewGray(image.Rect(0, 0, 180, 60)), nil); err != nil {
		t.Fatal(err)
	}
	p := Package{ID: "org.demo.spring", Version: version, Name: "Spring", Backgrounds: map[Slot][]byte{LibraryHeader: art.Bytes()}, Palette: settings.Palette{Version: version, Light: settings.Colors{Background: "#F7EAF1", Surface: "#FFFCFD", Accent: "#32645C"}, Dark: settings.Colors{Background: "#19192D", Surface: "#292A45", Accent: "#FFB6CE"}}}
	body, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	e := Entry{ID: p.ID, Name: p.Name, Author: "Example", Type: "theme", Description: "Day and night", Version: version, API: API, LightStack: Host, Package: Asset{"spring.json", digest(body)}, Preview: Asset{"image.jpg", digest(art.Bytes())}, Icon: Asset{"icon.jpg", digest(art.Bytes())}, Repository: "https://github.com/example/demo", Changes: "Initial"}
	e.Capabilities = []string{"theme.palette", "theme.header"}
	e.Permissions = []string{}
	return e, body, art.Bytes()
}

func TestCatalog(t *testing.T) {
	e, body, pic := sample(t, "1.0.0")
	index, _ := json.Marshal(Index{Schema: 1, Entries: []Entry{e}})
	files := map[string][]byte{"/themes/index.json": index, "/themes/spring.json": body, "/themes/image.jpg": pic}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
			t.Error("credential leak")
		}
		if r.URL.Path == "/redirect/index.json" {
			http.Redirect(w, r, "/themes/index.json", 302)
			return
		}
		w.Write(files[r.URL.Path])
	}))
	defer srv.Close()
	for _, s := range []string{"http://example.org/index.json", "file:///tmp/index.json", srv.URL + "/index.json?query=x", "https://user@example.com/index.json"} {
		if _, err := New(s); err == nil {
			t.Fatal(s)
		}
	}
	bad, _ := New(srv.URL + "/redirect/index.json")
	if _, err := bad.Fetch(context.Background(), "list", "", ""); err == nil {
		t.Fatal("redirect")
	}
	c, err := New(srv.URL + "/themes/index.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		op, hash string
		want     []byte
	}{{"list", "", index}, {"preview", e.Preview.SHA256, pic}, {"package", e.Package.SHA256, body}} {
		got, err := c.Fetch(context.Background(), test.op, e.ID, test.hash)
		if err != nil || !bytes.Equal(got, test.want) {
			t.Fatal(test.op, err)
		}
	}
	if _, err = c.Fetch(context.Background(), "package", e.ID, "stale"); err == nil {
		t.Fatal("unreviewed")
	}
	for _, invalid := range [][]byte{bytes.Replace(index, []byte("spring.json"), []byte("../other"), 1), bytes.Replace(index, []byte("spring.json"), []byte("https://bad.org"), 1), append(index, index...), bytes.Repeat([]byte("0"), 300000)} {
		if _, err := Parse(invalid); err == nil {
			t.Fatal("unsafe index")
		}
	}
}

func TestDeviceLifecycle(t *testing.T) {
	a, data, _ := sample(t, "1.0.0")
	b, next, _ := sample(t, "1.1.0")
	s := State{}
	if _, err := s.Install(a, next); err == nil {
		t.Fatal("substitution")
	}
	first, err := s.Install(a, data)
	if err != nil || first.Active != "" {
		t.Fatal(err)
	}
	first.Active = a.ID
	updated, err := first.Install(b, next)
	if err != nil || updated.Current().Version != "1.1.0" || first.Current().Version != "1.0.0" {
		t.Fatal(err)
	}
	if _, err = updated.Install(a, data); err == nil {
		t.Fatal("downgrade")
	}
	saved, err := updated.Encode()
	if err != nil {
		t.Fatal(err)
	}
	restored := Load(saved).Rollback(a.ID)
	if restored.Current().Version != "1.0.0" {
		t.Fatal("rollback")
	}
	removed := restored.Remove(a.ID)
	if removed.Current() != nil || len(removed.Themes) != 0 || removed.Previous != nil {
		t.Fatal("removal")
	}
	a.API = "2"
	if _, err := s.Install(a, data); err == nil {
		t.Fatal("incompatible")
	}
	a.API = API
	bad := append(data[:len(data)-1:len(data)-1], []byte(`,"script":"run"}`)...)
	a.Package.SHA256 = digest(bad)
	if _, err := s.Install(a, bad); err == nil {
		t.Fatal("unknown script")
	}
}
