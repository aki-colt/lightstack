package transport

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/aki-colt/lightstack/internal/app"
	"github.com/aki-colt/lightstack/internal/wire"
)

func TestSession(t *testing.T) {
	dir := t.TempDir()
	if e := os.WriteFile(filepath.Join(dir, "movie.mp4"), []byte("abcdef"), 0600); e != nil {
		t.Fatal(e)
	}
	a, e := app.Open(context.Background(), dir, "sqlite", filepath.Join(t.TempDir(), "state.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	key := rand.Text()
	h := Handler(a, t.TempDir(), map[string]string{"viewer": key})
	var cookie *http.Cookie
	call := func(method, path string, data any, origin string, want int) *httptest.ResponseRecorder {
		t.Helper()
		b, _ := json.Marshal(data)
		r := httptest.NewRequest(method, "http://127.0.0.1"+path, bytes.NewReader(b))
		if cookie != nil {
			r.AddCookie(cookie)
		}
		r.Header.Set("X-Lightstack", "1")
		r.Header.Set("Range", "bytes=1-3")
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s got %d want %d", path, w.Code, want)
		}
		return w
	}
	media := "/api/v1/stream/" + a.Media.Items[0].ID
	call("GET", media, nil, "", 401)
	login := wire.Login{Account: "viewer", Key: key}
	call("POST", "/api/v1/login", login, "https://other.invalid", 403)
	call("POST", "/api/v1/login", wire.Login{}, "", 401)
	w := call("POST", "/api/v1/login", login, "", 200)
	cookie = w.Result().Cookies()[0]
	if !cookie.HttpOnly {
		t.Fatal("script-readable session")
	}
	if got := call("GET", media, nil, "", 206).Body.String(); got != "bcd" {
		t.Fatal(got)
	}
	call("GET", "/api/v1/stream/unindexed", nil, "", 404)
	call("POST", "/api/v1/action", wire.Command{Op: "library"}, "", 200)
	for _, op := range []string{"artwork.import", "artwork.preview", "folders.list", "folders.set"} {
		call("POST", "/api/v1/action", wire.Command{Op: op}, "", 401)
	}
	call("POST", "/api/v1/action", map[string]string{"Op": "library", "Account": "admin"}, "", 400)
	call("POST", "/api/v1/logout", nil, "", 200)
	call("GET", media, nil, "", 401)
}
