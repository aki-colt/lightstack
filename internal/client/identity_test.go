package client

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/aki-colt/lightstack/internal/wire"
)

func TestVerifiedRemote(t *testing.T) {
	var changed atomic.Bool
	id := rand.Text()
	var sent atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/media/api/v1/identity" {
			if r.Method != "GET" || r.Header.Get("Cookie") != "" || r.Header.Get("X-Lightstack-View") != "" {
				t.Error("non-anonymous inspection")
			}
			value := id
			if changed.Load() {
				value = rand.Text()
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(wire.ServerIdentity{Product: "Lightstack", Protocol: 1, ID: value})
			return
		}
		if r.Header.Get("X-Lightstack-Instance") != id {
			t.Error("missing pin")
		}
		sent.Add(1)
		w.WriteHeader(401)
	}))
	defer server.Close()
	r, err := Inspect(t.Context(), server.URL+"/media/")
	if err != nil || r.InstanceID() != id {
		t.Fatal(err)
	}
	old, _ := Connect(server.URL + "/media/")
	if r.target == old.target {
		t.Fatal("unscoped vault key")
	}
	r.setCookie(rand.Text())
	if _, err = r.Run(t.Context(), wire.Command{Op: "library"}); !errors.Is(err, ErrLogin) {
		t.Fatal(err)
	}
	changed.Store(true)
	if _, err = r.Run(t.Context(), wire.Command{Op: "library"}); !errors.Is(err, ErrInstance) || sent.Load() != 1 {
		t.Fatal("sent credentials to changed server", err, sent.Load())
	}
}

func TestInspectionRejectsOtherServices(t *testing.T) {
	for _, body := range []string{"{}", `{"Product":"Lightstack","Protocol":2,"ID":"ABCDEFGHIJKLMNOPQRSTUVWXYZ"}`, `{"Product":"Lightstack","Protocol":1,"ID":"bad"}`, "redirect"} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if body == "redirect" {
				http.Redirect(w, r, "/other", 302)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(body))
		}))
		if _, err := Inspect(t.Context(), s.URL); err == nil {
			t.Error("unexpected identity", body)
		}
		s.Close()
	}
}
