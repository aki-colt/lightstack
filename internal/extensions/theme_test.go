package extensions

import (
	"bytes"
	_ "embed"
	"os"
	"path/filepath"
	"testing"
)

//go:embed theme.json
var themeExample []byte

func TestPaletteUpdates(t *testing.T) {
	h := New()
	dir := t.TempDir()
	root, e := os.OpenRoot(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer root.Close()
	publish := func(b []byte) error {
		if err := os.WriteFile(filepath.Join(dir, "theme.json"), b, 0600); err != nil {
			t.Fatal(err)
		}
		return h.pollTheme(root)
	}
	if h.Theme() != nil || publish(themeExample) != nil || h.Theme() == nil {
		t.Fatal("theme unavailable")
	}
	before := *h.Theme()
	v2 := bytes.Replace(themeExample, []byte("1.0.0"), []byte("2.0.0"), 1)
	for _, x := range [][2]string{{"#814831", "#ffffff"}, {"#1E1A19", "#efefef"}, {"#FFFEFB", "url(remote)"}, {"[]", "[\"fs.read\"]"}, {"\"dark\":", "\"script\":true,\"dark\":"}} {
		if err := publish(bytes.Replace(v2, []byte(x[0]), []byte(x[1]), 1)); err == nil || *h.Theme() != before {
			t.Fatal(x, err)
		}
	}
	if publish(v2) != nil || h.Theme().Version != "2.0.0" || publish(themeExample) == nil {
		t.Fatal("invalid version handling")
	}
	h.Disable()
	if h.Theme() != nil {
		t.Fatal("disabled palette")
	}
	h.Enable()
	h.pinBuiltin(true)
	if h.Theme() != nil || publish(v2) == nil {
		t.Fatal("rollback superseded")
	}
}
