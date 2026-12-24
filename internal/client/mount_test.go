package client

import (
	"context"
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/aki-colt/lightstack/internal/app"
	"github.com/aki-colt/lightstack/internal/transport"
	"github.com/aki-colt/lightstack/internal/wire"
)

type scopedJar struct {
	http.CookieJar
	secure bool
}

func (j *scopedJar) SetCookies(u *url.URL, cookies []*http.Cookie) {
	for _, c := range cookies {
		j.secure = c.Secure && c.HttpOnly && c.Path == "/apps/library/"
	}
	j.CookieJar.SetCookies(u, cookies)
}

func TestRemoteMount(t *testing.T) {
	for _, path := range []string{"//", "/../x", "/a/./b", "/a//b", "/%2e%2e/", "/path%2fother", "/a?", "/a#", "/a\\b", "/x?name=y", "/x#fragment"} {
		if _, err := Connect("https://media.invalid" + path); err == nil {
			t.Errorf("client accepted %q", path)
		}
		if _, err := transport.Mount(path, nil, "", nil); err == nil {
			t.Errorf("server accepted %q", path)
		}
	}
	ctx := context.Background()
	media := t.TempDir()
	if err := os.WriteFile(filepath.Join(media, "test.mp4"), []byte("1234"), 0600); err != nil {
		t.Fatal(err)
	}
	a, err := app.Open(ctx, media, "sqlite", filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	key := rand.Text()
	h, err := transport.Mount("/apps/library/", a, t.TempDir(), map[string]string{"viewer": key})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewTLSServer(h)
	defer srv.Close()
	r, err := Connect(srv.URL + "/apps/library")
	if err != nil {
		t.Fatal(err)
	}
	if err = r.Login(ctx, wire.Login{Account: "viewer", Key: key}); err == nil {
		t.Fatal("untrusted certificate accepted")
	}
	r.HTTP.Transport = srv.Client().Transport
	jar := &scopedJar{CookieJar: r.HTTP.Jar}
	r.HTTP.Jar = jar
	if err = r.Login(ctx, wire.Login{Account: "viewer", Key: key}); err != nil {
		t.Fatal(err)
	}
	view, err := r.Run(ctx, wire.Command{Op: "library"})
	if err != nil || len(view.Items) != 1 {
		t.Fatal(err)
	}
	req, _ := http.NewRequest("GET", r.Base+"stream/"+view.Items[0].ID, nil)
	req.Header.Set("Range", "bytes=1-2")
	if len(r.HTTP.Jar.Cookies(req.URL)) != 1 {
		t.Fatal("missing mounted cookie")
	}
	if !jar.secure {
		t.Fatal("missing TLS cookie attributes")
	}
	resp, err := r.HTTP.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 206 || resp.ContentLength != 2 {
		t.Fatal(resp.Status)
	}
	for _, p := range []string{"/api/v1/action", "/apps/library2/api/v1/action", "/apps/library/../api/v1/action", "/apps/library//api/v1/action"} {
		req, _ := http.NewRequest("POST", srv.URL+p, nil)
		if p == "/api/v1/action" && len(r.HTTP.Jar.Cookies(req.URL)) != 0 {
			t.Fatal("cookie visible at root")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != 404 {
			t.Errorf("unexpected route %s %d", p, w.Code)
		}
	}
	if err := r.Logout(ctx); err != nil {
		t.Fatal(err)
	}
	if len(r.HTTP.Jar.Cookies(req.URL)) != 0 {
		t.Fatal("cookie retained")
	}
}
