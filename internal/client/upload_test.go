//go:build !js

package client

import (
	"crypto/rand"
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aki-colt/lightstack/internal/app"
	"github.com/aki-colt/lightstack/internal/transport"
	"github.com/aki-colt/lightstack/internal/wire"
)

func TestRemoteImport(t *testing.T) {
	ctx := t.Context()
	a, err := app.Open(ctx, t.TempDir(), "sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	if err := a.ConfigureImports([]string{"inbox=."}, []string{"viewer"}); err != nil {
		t.Fatal(err)
	}
	key := rand.Text()
	h, err := transport.Mount("/media/", a, t.TempDir(), map[string]string{"viewer": key})
	if err != nil {
		t.Fatal(err)
	}
	s := httptest.NewServer(h)
	defer s.Close()
	r, err := Connect(s.URL + "/media/")
	if err != nil {
		t.Fatal(err)
	}
	u := wire.Upload{Operation: rand.Text(), Title: "秋夜", Destination: "inbox", Count: 1}
	next := func() (string, io.Reader, error) { return "信.txt", strings.NewReader("风过树林"), nil }
	if _, err = r.Upload(ctx, u, next); !errors.Is(err, ErrLogin) {
		t.Fatal(err)
	}
	if err = r.Login(ctx, wire.Login{Account: "viewer", Key: key}); err != nil {
		t.Fatal(err)
	}
	result, err := r.Upload(ctx, u, next)
	if err != nil || result.Imported == nil || result.Imported.Title != "秋夜" {
		t.Fatal(result, err)
	}
	detail, err := r.Run(ctx, wire.Command{Op: "claim", Item: result.Imported.ID})
	if err != nil || detail.Text != "风过树林" {
		t.Fatal(detail, err)
	}
}
