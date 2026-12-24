package app

import (
	"bytes"
	"crypto/rand"
	"image"
	"image/color"
	"image/gif"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/aki-colt/lightstack/internal/wire"
)

func TestStaticPictures(t *testing.T) {
	// A hand-encoded lossless 4x2 green tile.
	webp := []byte("RIFF\x18\x00\x00\x00WEBPVP8L\x0c\x00\x00\x00\x2f\x03\x40\x00\x00\xa8\x6f\x8d\x4a\xd6\xff\x00")
	tile := image.NewPaletted(image.Rect(0, 0, 4, 2), color.Palette{color.Black, color.White})
	var single, animated bytes.Buffer
	if err := gif.Encode(&single, tile, nil); err != nil {
		t.Fatal(err)
	}
	if err := gif.EncodeAll(&animated, &gif.GIF{Image: []*image.Paletted{tile, tile}, Delay: []int{1, 1}}); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for name, b := range map[string][]byte{"1.GIF": single.Bytes(), "2.webp": webp, "3.gif": animated.Bytes(), "4.gif": webp} {
		if err := os.WriteFile(filepath.Join(dir, name), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	ctx := t.Context()
	a, err := Open(ctx, dir, "sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	if err := a.ConfigureImports([]string{"shelf=."}, []string{"reader"}); err != nil {
		t.Fatal(err)
	}
	if got := a.Media.Snapshot(); len(got) != 2 {
		t.Fatalf("scan %v", got)
	}
	type page struct {
		name string
		data []byte
	}
	upload := func(pages ...page) (wire.Item, error) {
		m := wire.Upload{Operation: rand.Text(), Destination: "shelf", Count: len(pages)}
		return a.Import(ctx, "reader", m, func() (string, io.Reader, error) {
			if len(pages) == 0 {
				return "", nil, io.EOF
			}
			p := pages[0]
			pages = pages[1:]
			return p.name, bytes.NewReader(p.data), nil
		})
	}
	gifPage, webPage := page{"z.GIF", single.Bytes()}, page{"a.WebP", webp}
	for _, pages := range [][]page{{gifPage}, {webPage}, {gifPage, webPage}} {
		it, err := upload(pages...)
		if err != nil || int(it.Pages) != len(pages) {
			t.Fatal(it, err)
		}
		for i, p := range pages {
			got, e := a.Run(ctx, "reader", "test", wire.Command{Op: "page", Item: it.ID, Position: int64(i)})
			if e != nil || !bytes.Equal(got.Picture, p.data) {
				t.Fatal("page", i, e)
			}
		}
	}
	for _, bad := range []page{{"a.png", webp}, {"a.webp", single.Bytes()}, {"a.gif", animated.Bytes()}} {
		if _, err := upload(bad); err == nil {
			t.Error("accepted invalid upload", bad.name)
		}
		if _, err := upload(gifPage, bad); err == nil {
			t.Error("accepted invalid comic", bad.name)
		}
	}
	if n := len(a.Media.Snapshot()); n != 5 {
		t.Fatal("wrong number of publications", n)
	}
}
