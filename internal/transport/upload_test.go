package transport

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aki-colt/lightstack/internal/app"
	"github.com/aki-colt/lightstack/internal/wire"
)

func TestUploadBoundary(t *testing.T) {
	dir := t.TempDir()
	a, e := app.Open(t.Context(), dir, "sqlite", ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	if e = a.ConfigureImports([]string{"shelf=."}, []string{"writer"}); e != nil {
		t.Fatal(e)
	}
	secret := rand.Text()
	h, e := Mount("/library/", a, t.TempDir(), map[string]string{"writer": secret, "reader": secret})
	if e != nil {
		t.Fatal(e)
	}
	var cookie *http.Cookie
	var view string
	submit := func(route string, b *bytes.Buffer, typ string, want int) wire.Reply {
		t.Helper()
		r := httptest.NewRequest("POST", "http://localhost/library/api/v1/"+route, b)
		r.Header.Set("X-Lightstack", "1")
		r.Header.Set("X-Lightstack-View", view)
		r.Header.Set("Content-Type", typ)
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s got %d want %d", route, w.Code, want)
		}
		if c := w.Result().Cookies(); len(c) > 0 {
			cookie = c[0]
		}
		var out wire.Reply
		if want == 200 && json.Unmarshal(w.Body.Bytes(), &out) != nil {
			t.Fatal("missing reply")
		}
		return out
	}
	login := func(user string) {
		data, _ := json.Marshal(wire.Login{Account: user, Key: secret})
		view = submit("login", bytes.NewBuffer(data), "application/json", 200).ViewID
	}
	up := wire.Upload{Operation: rand.Text(), Destination: "shelf", Count: 1, Title: "Rain", Folders: []string{"one"}}
	upload := func(name string, want int) wire.Reply {
		t.Helper()
		b := new(bytes.Buffer)
		w := multipart.NewWriter(b)
		j, _ := json.Marshal(up)
		w.WriteField("manifest", string(j))
		part, _ := w.CreateFormFile("file", name)
		part.Write([]byte("Opening page"))
		w.Close()
		return submit("upload", b, w.FormDataContentType(), want)
	}
	upload("a.txt", 401)
	login("reader")
	upload("a.txt", 403)
	stale := view
	login("writer")
	current := view
	view = stale
	upload("a.txt", 401)
	view = ""
	upload("a.txt", 401)
	view = current
	upload("../a.txt", 400)
	upload("bad.mp4", 400)
	if entries, _ := os.ReadDir(dir); len(entries) > 1 {
		t.Fatal("unexpected objects")
	}
	result := upload("a.txt", 200)
	if result.Imported == nil || result.Imported.Title != "Rain" {
		t.Fatal("missing metadata")
	}
	if upload("a.txt", 200).Imported.ID != result.Imported.ID {
		t.Fatal("replay")
	}
	up.Title = "Sun"
	upload("a.txt", 409)
	if len(a.Media.Snapshot()) != 1 {
		t.Fatal("not atomic")
	}
}

func TestRevokeDuringUpload(t *testing.T) {
	dir := t.TempDir()
	a, e := app.Open(t.Context(), dir, "sqlite", ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	if e = a.ConfigureImports([]string{"root=."}, []string{"writer"}); e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	h := &api{a: a}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { h.upload(session{user: "writer", ctx: ctx}, w, r) }))
	defer server.Close()
	conn, e := net.DialTimeout("tcp", server.Listener.Addr().String(), time.Second)
	if e != nil {
		t.Fatal(e)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(4 * time.Second))
	var b bytes.Buffer
	writer := multipart.NewWriter(&b)
	manifest, _ := json.Marshal(wire.Upload{Operation: rand.Text(), Destination: "root", Count: 1})
	writer.WriteField("manifest", string(manifest))
	p, _ := writer.CreateFormFile("file", "draft.txt")
	p.Write([]byte(strings.Repeat("x", 32768)))
	fmt.Fprintf(conn, "POST / HTTP/1.1\r\nHost: localhost\r\nContent-Type: %s\r\nContent-Length: 100000\r\nConnection: close\r\n\r\n", writer.FormDataContentType())
	if _, e = conn.Write(b.Bytes()); e != nil {
		t.Fatal(e)
	}
	objs := filepath.Join(dir, ".lightstack-uploads")
	deadline := time.Now().Add(2 * time.Second)
	for {
		list, _ := os.ReadDir(objs)
		if len(list) == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("upload did not start")
		}
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	resp, e := http.ReadResponse(bufio.NewReader(conn), nil)
	if e != nil {
		t.Fatal(e)
	}
	defer resp.Body.Close()
	files, err := os.ReadDir(objs)
	if resp.StatusCode != 401 || len(a.Media.Snapshot()) != 0 || err != nil || len(files) != 0 {
		t.Fatal(resp.StatusCode, files, err)
	}
}
