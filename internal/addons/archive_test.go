package addons

import (
	"archive/zip"
	"bytes"
	"encoding/json/v2"
	"os"
	"testing"
)

func bundle(t *testing.T, e Entry, b []byte, path string, mode os.FileMode) []byte {
	t.Helper()
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	m, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	w, err := z.Create("manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	w.Write(m)
	h := &zip.FileHeader{Name: path, Method: zip.Deflate}
	h.SetMode(mode)
	w, err = z.CreateHeader(h)
	if err != nil {
		t.Fatal(err)
	}
	w.Write(b)
	if err = z.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
func TestOfflineAndIndexedZip(t *testing.T) {
	e, b, _ := sample(t, "1.2.0")
	e.Package.URL = "theme.json"
	e.LightStack = ">=0.0.2 <1.0.0"
	data := bundle(t, e, b, "theme.json", 0644)
	s, err := (State{}).Import(data)
	if err != nil || s.Find(e.ID) == nil {
		t.Fatal("local ZIP", err)
	}
	listed := e
	listed.Package = Asset{"theme.zip", digest(data)}
	if _, err := (State{}).Install(listed, data); err != nil {
		t.Fatal("catalog ZIP", err)
	}
	listed.ID = "org.demo.other"
	if _, err := (State{}).Install(listed, data); err == nil {
		t.Fatal("substitution")
	}
	e.Version = "1.2.1"
	for _, bad := range [][]byte{data[:9], bundle(t, e, b, "theme.json", 0644), bytes.Repeat([]byte{1}, ArchiveLimit+1)} {
		if _, err := (State{}).Import(bad); err == nil {
			t.Fatal("bad ZIP")
		}
	}
	e.Version = "1.2.0"
	for _, path := range []string{"../theme.json", "manifest.json", "run.js", "folder/theme.json"} {
		if _, err := (State{}).Import(bundle(t, e, b, path, 0644)); err == nil {
			t.Fatal(path)
		}
	}
	if _, err := (State{}).Import(bundle(t, e, b, "theme.json", os.ModeSymlink)); err == nil {
		t.Fatal("link")
	}
	if _, err := (State{}).Import(bundle(t, e, bytes.Repeat([]byte{' '}, packageLimit+1), "theme.json", 0644)); err == nil {
		t.Fatal("inflation")
	}
	if _, err := New(Official); err != nil {
		t.Fatal(err)
	}
}
