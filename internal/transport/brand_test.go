package transport

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestBrandAsset(t *testing.T) {
	dir := t.TempDir()
	const icon = "<svg/>"
	for _, name := range []string{"lightstack.svg", "other.svg"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(icon), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, base := range []string{"/", "/library/"} {
		h, err := Mount(base, nil, dir, nil)
		if err != nil {
			t.Fatal(err)
		}
		get := func(name string) *httptest.ResponseRecorder {
			r := httptest.NewRequest("GET", base+name, nil)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			return w
		}
		w := get("lightstack.svg")
		if w.Code != 200 || w.Body.String() != icon || w.Header().Get("Content-Type") != "image/svg+xml" {
			t.Errorf("%s icon: %d %s", base, w.Code, w.Header().Get("Content-Type"))
		}
		if w := get("other.svg"); w.Code != 404 {
			t.Errorf("%s unlisted file: %d", base, w.Code)
		}
	}
}
