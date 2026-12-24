package client

import (
	"context"
	"crypto/rand"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/aki-colt/lightstack/internal/app"
	"github.com/aki-colt/lightstack/internal/transport"
	"github.com/aki-colt/lightstack/internal/wire"
)

func TestRemote(t *testing.T) {
	for _, url := range []string{"http://media.invalid", "file:///tmp", "https://u@other.invalid/", "http://127.0.0.1/?token=x"} {
		if _, e := Connect(url); e == nil {
			t.Fatal(url)
		}
	}
	ctx := context.Background()
	dir := t.TempDir()
	if e := os.WriteFile(filepath.Join(dir, "book.txt"), []byte("Open page"), 0600); e != nil {
		t.Fatal(e)
	}
	a, e := app.Open(ctx, dir, "sqlite", filepath.Join(t.TempDir(), "state.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	key := rand.Text()
	srv := httptest.NewServer(transport.Handler(a, dir, map[string]string{"viewer": key}))
	defer srv.Close()
	remote, e := Connect(srv.URL)
	if e != nil {
		t.Fatal(e)
	}
	query := wire.Command{Op: "library"}
	if _, e := remote.Run(ctx, query); !errors.Is(e, ErrLogin) {
		t.Fatal(e)
	}
	if e := remote.Login(ctx, wire.Login{Account: "viewer", Key: key}); e != nil {
		t.Fatal(e)
	}
	view, e := remote.Run(ctx, query)
	if e != nil || len(view.Items) != 1 {
		t.Fatal(e)
	}
	d, e := remote.Run(ctx, wire.Command{Op: "claim", Item: view.Items[0].ID})
	if e != nil || d.Text != "Open page" {
		t.Fatal(d, e)
	}
	if e := remote.Logout(ctx); e != nil {
		t.Fatal(e)
	}
	if _, e := remote.Run(ctx, query); !errors.Is(e, ErrLogin) {
		t.Fatal(e)
	}
}
