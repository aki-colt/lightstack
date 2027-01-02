//go:build !js

package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aki-colt/lightstack/internal/app"
	"github.com/aki-colt/lightstack/internal/wire"
)

func TestUploadReaderReportsExactMediaBytes(t *testing.T) {
	const size = 100
	var sent int64
	var states []uploadProgress
	report := (uploadProgress{total: size}).reporter(size, func(p uploadProgress) { states = append(states, p) })
	// A CBZ request reads several streams into one archive.
	for _, n := range []int{29, 71} {
		r := uploadReader{ctx: context.Background(), Reader: strings.NewReader(strings.Repeat("a", n)), sent: &sent, total: size, report: report}
		if _, err := io.Copy(io.Discard, r); err != nil {
			t.Fatal(err)
		}
	}
	if len(states) != 3 || states[1].sent != 29 || states[2].sent != 100 {
		t.Fatal(states)
	}
}

func TestUploadBatchVerification(t *testing.T) {
	first := uploadProgress{total: 1000, index: 1, count: 2}
	var current uploadProgress
	post := func(p uploadProgress) { current = p }
	report := first.reporter(100, post)
	report(500, 500)
	if current.sent != 100 || !current.verifying {
		t.Fatal(current)
	}
	next := uploadProgress{total: 1000, index: 2, count: 2, sent: 100}
	report = next.reporter(900, post)
	if current.verifying || current.index != 2 || current.sent != 100 {
		t.Fatal(current)
	}
	report(3, 4)
	if current.sent != 775 || current.verifying {
		t.Fatal(current)
	}
	report(4, 4)
	if !current.verifying || current.percent() != 100 {
		t.Fatal(current)
	}
}

func TestUploadReaderStopsAtCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var sent int64
	r := uploadReader{ctx: ctx, Reader: strings.NewReader("data"), sent: &sent, total: 4, report: func(int64, int64) { t.Fatal("cancelled read reported progress") }}
	if _, err := io.Copy(io.Discard, r); !errors.Is(err, context.Canceled) || sent != 0 {
		t.Fatal(err, sent)
	}
}

func TestUploadRelativePathAndBundleName(t *testing.T) {
	f := chosenFile{relative: "Film/Season 2", name: "episode.mp4"}
	if name := f.uploadLabel("", false); name != "Film/Season 2/episode.mp4" {
		t.Fatal(name)
	}
	if name := f.uploadLabel("renamed.mp4", false); name != "Film/Season 2/renamed.mp4" {
		t.Fatal(name)
	}
	page := chosenFile{name: "chapter.01.jpg"}
	if name := page.uploadLabel("", true); name != "chapter.01.cbz" {
		t.Fatal(name)
	}
	if name := page.uploadLabel("custom.cbz", true); name != "custom.cbz" {
		t.Fatal(name)
	}
}

func TestUploadProgressForLocalComic(t *testing.T) {
	a, err := app.Open(t.Context(), t.TempDir(), "sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	if err := a.ConfigureImports([]string{"home=."}, []string{"本机"}); err != nil {
		t.Fatal(err)
	}
	x := &screen{api: local{a, rand.Text()}}
	dir := t.TempDir()
	var files []chosenFile
	var total int64
	for i, name := range []string{"page1.png", "page2.png"} {
		var data bytes.Buffer
		page := image.NewGray(image.Rect(0, 0, 24, 24))
		page.Pix[0] = uint8(100 + i)
		if err := png.Encode(&data, page); err != nil {
			t.Fatal(err)
		}
		filename := filepath.Join(dir, name)
		if err := os.WriteFile(filename, data.Bytes(), 0600); err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(filename)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, chosenFile{name: name, path: filename, info: info})
		total += int64(data.Len())
	}
	m := wire.Upload{Operation: rand.Text(), Destination: "home", Count: len(files)}
	var current uploadProgress
	report := (uploadProgress{total: uploadBytes(files)}).reporter(total, func(p uploadProgress) { current = p })
	reply, err := x.uploadFiles(t.Context(), m, files, report)
	if err != nil || reply.Imported == nil || reply.Imported.Kind != "comic" || reply.Imported.Pages != 2 {
		t.Fatal(reply.Imported, err)
	}
	if current.sent != total || current.percent() != 100 || !current.verifying {
		t.Fatal(current)
	}
}
