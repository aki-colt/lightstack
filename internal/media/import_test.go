package media

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

const staging = ".lightstack-uploads"

func TestImportGeneratedMovie(t *testing.T) {
	source := os.Getenv("LIGHTSTACK_TEST_MP4")
	if source == "" {
		t.Skip("set LIGHTSTACK_TEST_MP4 to a generated MP4 fixture")
	}
	b, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	target := filepath.Join(dir, staging)
	if err := os.Mkdir(target, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "sample.mp4"), b, 0600); err != nil {
		t.Fatal(err)
	}
	l, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	in, err := l.PrepareImport(t.Context(), staging+"/sample.mp4")
	if err != nil || in.Item.Kind != "video" || in.Item.DurationMS <= 0 {
		t.Fatal(in.Item, err)
	}
	t.Logf("movie bytes=%d duration=%dms", len(b), in.Item.DurationMS)
	l.Register(in)
	f, err := l.File(in.Item.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if !validMovie(f, int64(len(b))) {
		t.Fatal("registered file rejected")
	}
}

func TestImportValidation(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, staging)
	if err := os.Mkdir(target, 0700); err != nil {
		t.Fatal(err)
	}
	write := func(name string, b []byte) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	var p, j bytes.Buffer
	img := image.NewGray(image.Rect(0, 0, 3, 3))
	if err := png.Encode(&p, img); err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(&j, img, nil); err != nil {
		t.Fatal(err)
	}
	write("original.PNG", p.Bytes())
	write("invalid.jpeg", p.Bytes()[:33])
	write(staging+"/single.jpg", j.Bytes())
	write(staging+"/wrong.jpg", p.Bytes())
	write(staging+"/invalid.png", p.Bytes()[:33])
	write(staging+"/bad.mp4", []byte("hello"))
	write(staging+"/bad.txt", []byte("abc\x00def"))
	write(staging+"/bad.epub", []byte("not an archive"))
	write(staging+"/hidden.bin", []byte("sample"))
	write(staging+"/private.txt", []byte("excluded"))
	writeArchive(t, filepath.Join(target, "bad.cbz"), "1.png", p.String(), "2.png", string(p.Bytes()[:33]))
	writeEPUB(t, filepath.Join(target, "a.epub"), "章节")
	comicFixture(t, target, "a.cbz", "1.png", "2.png")
	st, err := os.Stat(filepath.Join(target, "private.txt"))
	if err != nil {
		t.Fatal(err)
	}
	l, err := Open(dir, st)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if len(l.Items) != 1 || l.Items[0].Kind != "image" {
		t.Fatalf("expected one scanned photo, got %v", l.Items)
	}
	for _, name := range []string{"original.PNG", "../original.PNG", staging + "/../original.PNG", filepath.Join(target, "single.jpg"), staging + "/bad.mp4", staging + "/bad.txt", staging + "/bad.epub", staging + "/hidden.bin", staging + "/bad.cbz", staging + "/private.txt", staging + "/invalid.png", staging + "/wrong.jpg"} {
		if _, err := l.PrepareImport(t.Context(), name); err == nil {
			t.Errorf("accepted %q", name)
		}
	}
	for name, kind := range map[string]string{"single.jpg": "image", "a.epub": "book", "a.cbz": "comic"} {
		in, err := l.PrepareImport(t.Context(), staging+"/"+name)
		if err != nil || in.Item.Kind != kind {
			t.Fatal(name, in.Item, err)
		}
		l.Register(in)
	}
	for _, it := range l.Snapshot() {
		if err := l.CheckPage(it.ID, 0); err != nil {
			t.Fatal(it, err)
		}
		if it.Kind == "image" {
			d, err := l.Detail(it.ID, 0)
			if err != nil || it.Pages != 1 || !bytes.Equal(d.Picture, p.Bytes()) && !bytes.Equal(d.Picture, j.Bytes()) || l.CheckPage(it.ID, 1) == nil {
				t.Fatal(it, err)
			}
		}
	}
}

func TestMovieImport(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, staging)
	if err := os.Mkdir(target, 0700); err != nil {
		t.Fatal(err)
	}
	l, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	movie := fixtureMovie()
	for _, name := range []string{"ftyp", "moov", "mvhd", "trak", "hdlr", "vide", "stsd", "stsz", "stts", "stsc", "stco", "dref", "url ", "mdat", ""} {
		data := bytes.Replace(movie, []byte(name), []byte("junk"), 1)
		if name == "" {
			data = movie
		}
		if err := os.WriteFile(filepath.Join(target, "test.mp4"), data, 0600); err != nil {
			t.Fatal(err)
		}
		in, err := l.PrepareImport(t.Context(), staging+"/test.mp4")
		if name == "" && (err != nil || in.Item.DurationMS != 1000) {
			t.Fatal(in.Item, err)
		}
		if name != "" && err == nil {
			t.Errorf("accepted missing %q", name)
		}
	}
}

// Only the container structure and sample locations are tested. No decoder runs.
func fixtureMovie() []byte {
	return fixtureTables(false, nil, nil)
}

func fixtureTables(wide bool, extraHeader, extraTable []byte) []byte {
	ftyp := box("ftyp", []byte("isom\x00\x00\x00\x01isom"))
	mdat := box("mdat", []byte("sample"))
	header := make([]byte, 100)
	binary.BigEndian.PutUint32(header[12:], 1000)
	binary.BigEndian.PutUint32(header[16:], 1000)
	desc := make([]byte, 78)
	desc[7], desc[25], desc[27] = 1, 16, 16
	tbl := func(name string, values ...uint32) []byte {
		b := make([]byte, 4)
		for _, n := range values {
			b = binary.BigEndian.AppendUint32(b, n)
		}
		return box(name, b)
	}
	stsd := box("stsd", append([]byte{0, 0, 0, 0, 0, 0, 0, 1}, box("avc1", desc)...))
	offset := uint32(len(ftyp) + 8)
	chunks := tbl("stco", 1, offset)
	if wide {
		chunks = tbl("co64", 1, 0, offset)
	}
	stbl := bytes.Join([][]byte{stsd, tbl("stts", 1, 1, 1000), tbl("stsc", 1, 1, 1, 1), tbl("stsz", 6, 1), chunks, extraTable}, nil)
	handler := box("hdlr", append(make([]byte, 8), []byte("vide")...))
	ref := box("dinf", tbl("dref", 1, 12, 0x75726c20, 1))
	mdia := box("mdia", append(handler, box("minf", append(ref, box("stbl", stbl)...))...))
	moov := box("moov", bytes.Join([][]byte{box("mvhd", header), extraHeader, box("trak", mdia)}, nil))
	return bytes.Join([][]byte{ftyp, mdat, moov}, nil)
}

func TestMovieConflictingTables(t *testing.T) {
	header := make([]byte, 100)
	binary.BigEndian.PutUint32(header[12:], 1000)
	binary.BigEndian.PutUint32(header[16:], 5000)
	second := func(name string, values ...uint32) []byte {
		b := make([]byte, 4)
		for _, v := range values {
			b = binary.BigEndian.AppendUint32(b, v)
		}
		return box(name, b)
	}
	stco, co64 := second("stco", 1, 0), second("co64", 1, 0, 0)
	for _, tc := range []struct {
		name          string
		wide          bool
		header, table []byte
		valid         bool
	}{
		{"single stco", false, nil, nil, true},
		{"single co64", true, nil, nil, true},
		{"duplicate mvhd", false, box("mvhd", header), nil, false},
		{"duplicate stts", false, nil, second("stts", 1, 1, 5000), false},
		{"duplicate stsc", false, nil, second("stsc", 1, 1, 2, 1), false},
		{"duplicate stco", false, nil, stco, false},
		{"duplicate co64", true, nil, co64, false},
		{"stco and co64", false, nil, co64, false},
		{"co64 and stco", true, nil, stco, false},
		{"multiple competing offsets", false, nil, bytes.Repeat(co64, 2), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := fixtureTables(tc.wide, tc.header, tc.table)
			if validMovie(bytes.NewReader(data), int64(len(data))) != tc.valid {
				t.Error("wrong container verdict")
			}
			if tc.header != nil && durationMS(bytes.NewReader(data), int64(len(data))) != 0 {
				t.Error("trusted competing durations")
			}
			want := int64(0)
			if tc.valid {
				want = 1000
			}
			for _, ext := range []string{".m4v", ".mov"} {
				if ext == ".mov" {
					data = bytes.ReplaceAll(data, []byte("isom"), []byte("qt  "))
				}
				for _, strict := range []bool{false, true} {
					got := movieDuration(bytes.NewReader(data), int64(len(data)), ext, strict)
					if got != want {
						t.Errorf("%s strict=%v: got %dms want %dms", ext, strict, got, want)
					}
				}
			}
		})
	}
}

func TestRegisterImport(t *testing.T) {
	dir := t.TempDir()
	const path = "专题/.lightstack-uploads/novel.txt"
	full := filepath.Join(dir, path)
	if err := os.MkdirAll(filepath.Dir(full), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte("文字"), 0600); err != nil {
		t.Fatal(err)
	}
	l, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := l.PrepareImport(ctx, path); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	in, err := l.PrepareImport(t.Context(), path)
	if err != nil || in.Item.Kind != "book" || len(l.Snapshot()) != 0 {
		t.Fatal(in.Item, err)
	}
	in.Item.Title = "自定标题"
	in.Item.Author, in.Item.Alias, in.Item.Tags, in.Item.Summary = "作者", "别名", "分类", "介绍"
	info, err := os.Stat(full)
	if err != nil {
		t.Fatal(err)
	}
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte("文字")))
	if !in.Matches(info, digest) || in.Matches(nil, digest) || in.Matches(info, digest+"0") || (PreparedImport{}).Matches(info, digest) {
		t.Fatal("incorrect import identity")
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			l.Register(in)
			if item, ok := l.Lookup(in.Item.ID); !ok || item != in.Item {
				t.Error(item)
			}
			if d, e := l.Detail(in.Item.ID, 0); e != nil || d.Text != "文字" {
				t.Error(d, e)
			}
			if len(l.Snapshot()) != 1 {
				t.Error("wrong snapshot length")
			}
		})
	}
	wg.Wait()
	s := l.Snapshot()
	s[0].Title = ""
	if l.Snapshot()[0].Title != in.Item.Title {
		t.Fatal("shared backing array")
	}
}

func TestChangedAfterPreparation(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, staging, "file.txt")
	if err := os.Mkdir(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	l, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	in, err := l.PrepareImport(t.Context(), staging+"/file.txt")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path, path+".old"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if in.Matches(st, in.file.digest) {
		t.Fatal("different file with same bytes matched")
	}
	l.Register(in)
	if len(l.Snapshot()) != 0 {
		t.Fatal("registered a replaced upload")
	}
}

func TestRejectImportSymlinks(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, staging)
	if err := os.Mkdir(target, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "ok.txt"), []byte("sample"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("ok.txt", filepath.Join(target, "alias.txt")); err != nil {
		t.Skip(err)
	}
	if err := os.Symlink(".", filepath.Join(dir, "alias")); err != nil {
		t.Fatal(err)
	}
	l, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	for _, name := range []string{staging + "/alias.txt", "alias/" + staging + "/ok.txt"} {
		if _, err := l.PrepareImport(t.Context(), name); err == nil {
			t.Errorf("accepted link %s", name)
		}
	}
}

func TestRejectInvalidSampleTables(t *testing.T) {
	for _, tc := range []struct {
		name  string
		off   int
		value uint32
	}{
		{"stco", 12, 0}, {"stco", 12, 0xffffffff}, {"stts", 12, 2}, {"stsc", 16, 0}, {"stsz", 8, 99}, {"url ", 4, 0},
	} {
		b := fixtureMovie()
		index := bytes.Index(b, []byte(tc.name))
		binary.BigEndian.PutUint32(b[index+tc.off:], tc.value)
		if validMovie(bytes.NewReader(b), int64(len(b))) {
			t.Errorf("invalid %s", tc.name)
		}
	}
}

func TestRejectComicBudgetBeforeDecode(t *testing.T) {
	f := &zip.File{FileHeader: zip.FileHeader{UncompressedSize64: 8 << 20}}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if validComic(ctx, []*zip.File{f}) {
		t.Fatal("accepted canceled decode")
	}
	pages := make([]*zip.File, 65)
	for i := range pages {
		pages[i] = f
	}
	if validComic(t.Context(), pages) {
		t.Fatal("accepted oversized expansion")
	}
}
