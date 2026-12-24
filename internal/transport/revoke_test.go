package transport

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/aki-colt/lightstack/internal/app"
	"github.com/aki-colt/lightstack/internal/wire"
)

type blockedBody struct {
	io.ReadCloser
	started chan struct{}
}

func (b *blockedBody) Read(p []byte) (int, error) {
	if b.started != nil {
		close(b.started)
		b.started = nil
	}
	return b.ReadCloser.Read(p)
}

func TestBrowserTabAndRevocation(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "movie.mp4"), bytes.Repeat([]byte{1}, 256<<10), 0600); err != nil {
		t.Fatal(err)
	}
	a, err := app.Open(context.Background(), dir, "sqlite", filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	key := rand.Text()
	h := Handler(a, t.TempDir(), map[string]string{"a": key, "b": key})
	var cookie *http.Cookie
	call := func(path, view string, body io.Reader) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "http://localhost/api/v1/"+path, body)
		if cookie != nil {
			r.AddCookie(cookie)
		}
		r.Header.Set("X-Lightstack", "1")
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		r.Header.Set("X-Lightstack-View", view)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	login := func(user string) string {
		data, _ := json.Marshal(wire.Login{Account: user, Key: key})
		w := call("login", "", bytes.NewReader(data))
		cookie = w.Result().Cookies()[0]
		var result struct{ ViewID string }
		json.Unmarshal(w.Body.Bytes(), &result)
		return result.ViewID
	}
	old := login("a")
	active := login("b")
	prefs := []byte(`{"Op":"preferences","Sort":"title","Enabled":true}`)
	if w := call("action", old, bytes.NewReader(prefs)); w.Code != 401 {
		t.Fatalf("stale tab changed account %d", w.Code)
	}
	if w := call("logout", old, nil); w.Code != 401 {
		t.Fatalf("stale logout %d", w.Code)
	}
	if active == "" || active == old || active == cookie.Value {
		t.Fatal("missing independent view generation")
	}
	rd, wr := io.Pipe()
	defer wr.Close()
	started := make(chan struct{})
	done := make(chan int, 1)
	go func() { done <- call("action", active, &blockedBody{rd, started}).Code }()
	<-started
	stream := httptest.NewRequest("GET", "http://localhost/api/v1/stream/"+a.Media.Items[0].ID+"?view="+active, nil)
	stream.AddCookie(cookie)
	stream.Header.Set("Range", "bytes=0-196607")
	target := &logoutWriter{httptest.NewRecorder(), func() {
		if w := call("logout", active, nil); w.Code != 200 {
			t.Fatalf("logout %d", w.Code)
		}
	}}
	h.ServeHTTP(target, stream)
	if target.Code != 206 || target.Body.Len() >= 196608 {
		t.Fatal("stream not stopped on logout", target.Code, target.Body.Len())
	}
	wr.Write(prefs)
	wr.Close()
	if code := <-done; code != 401 {
		t.Fatalf("late action %d", code)
	}
}

type logoutWriter struct {
	*httptest.ResponseRecorder
	logout func()
}

func (w *logoutWriter) Write(b []byte) (int, error) {
	if w.logout != nil {
		w.logout()
		w.logout = nil
	}
	return w.ResponseRecorder.Write(b)
}
