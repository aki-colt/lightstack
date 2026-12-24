package transport

import (
	"net/http/httptest"
	"testing"
)

func TestRejectAmbiguousRoutes(t *testing.T) {
	for _, base := range []string{"/", "/library/"} {
		h, err := Mount(base, nil, t.TempDir(), nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, tail := range []string{"example/../app.wasm", "api//v1/login", "%61pi/v1/login", "api%2fv1/login", "api/v1/./action"} {
			r := httptest.NewRequest("POST", "https://example.invalid"+base+tail, nil)
			r.Header.Set("X-Lightstack", "1")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != 404 {
				t.Errorf("%s%s returned %d", base, tail, w.Code)
			}
		}
	}
}
