package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aki-colt/lightstack/internal/app"
	"github.com/aki-colt/lightstack/internal/transport"
	"github.com/aki-colt/lightstack/internal/wire"
)

func TestAuthenticatedCommands(t *testing.T) {
	t.Setenv("LIGHTSTACK_INSTANCE", "")
	media := t.TempDir()
	if err := os.WriteFile(filepath.Join(media, "Cloud.txt"), []byte("Cloud story"), 0600); err != nil {
		t.Fatal(err)
	}
	a, e := app.OpenExclusive(t.Context(), media, "sqlite", filepath.Join(t.TempDir(), "state.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	if e := a.ConfigureImports([]string{"Shelf=."}, []string{"writer"}); e != nil {
		t.Fatal(e)
	}
	if e := a.ConfigureFolders(t.Context(), []string{"Backup=" + t.TempDir()}, []string{"writer"}); e != nil {
		t.Fatal(e)
	}
	key := rand.Text()
	h, e := transport.Mount("/books/", a, t.TempDir(), map[string]string{"viewer": key, "writer": key})
	if e != nil {
		t.Fatal(e)
	}
	srv := httptest.NewServer(h)
	defer srv.Close()
	user := "writer"
	call := func(want int, args ...string) json.RawMessage {
		t.Helper()
		var out bytes.Buffer
		code := run(context.Background(), append([]string{"--server", srv.URL + "/books/", "--json", "--yes", "--account", user, "--password-stdin"}, args...), strings.NewReader(key+"\n"), &out, &out)
		if strings.Contains(out.String(), key) || strings.Contains(out.String(), "ViewID") {
			t.Fatal("credential in output")
		}
		var r struct{ Data json.RawMessage }
		if code != want || json.Unmarshal(out.Bytes(), &r) != nil {
			t.Fatal(args[0], args[1], code, out.String())
		}
		return r.Data
	}
	var items []wire.Item
	if json.Unmarshal(call(0, "library", "list"), &items) != nil || len(items) != 1 {
		t.Fatal("items")
	}
	id := items[0].ID
	var it wire.Item
	if json.Unmarshal(call(0, "library", "info", id), &it) != nil || it.MetadataRevision == "" {
		t.Fatal("metadata revision")
	}
	edit := []string{"metadata", "set", id, it.MetadataRevision, `{"Title":"Thunder","Tags":"Rain"}`}
	user = "viewer"
	call(1, edit...)
	user = "writer"
	call(0, edit...)
	if !strings.Contains(string(call(0, "library", "search", "rain")), "Thunder") {
		t.Fatal("search")
	}
	call(0, "collections", "create", "Weather")
	call(0, "bookmarks", "add", id, "0", "Start")
	call(0, "progress", "set", id, "0")
	call(0, "scan", "list")
	user = "viewer"
	if strings.Contains(string(call(0, "collections", "list")), "Weather") || strings.Contains(string(call(0, "bookmarks", "list", id)), "Start") {
		t.Fatal("cross-account data")
	}
}
