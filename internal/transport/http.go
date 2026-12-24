// Package transport serves an explicitly configured read-only library.
package transport

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"sync"
	"time"

	"github.com/aki-colt/lightstack/internal/app"
	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

const cookieName = "lightstack_session"

type session struct {
	user    string
	expires time.Time
}
type api struct {
	a        *app.App
	accounts map[string]string
	mu       sync.Mutex
	sessions map[string]session
}

func Handler(a *app.App, web string, accounts map[string]string) http.Handler {
	h := &api{a: a, accounts: accounts, sessions: map[string]session{}}
	mux := http.NewServeMux()
	for _, name := range []string{"index.html", "app.wasm", "wasm_exec.js", "THIRD-PARTY.txt"} {
		path := "/" + name
		if name == "index.html" {
			path = "/{$}"
		}
		mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
			if name == "app.wasm" {
				w.Header().Set("Content-Type", "application/wasm")
			}
			http.ServeFile(w, r, filepath.Join(web, name))
		})
	}
	mux.HandleFunc("POST /api/v1/login", h.login)
	mux.HandleFunc("POST /api/v1/logout", h.authorized)
	mux.HandleFunc("POST /api/v1/action", h.authorized)
	mux.HandleFunc("GET /api/v1/stream/{id}", h.authorized)
	return http.NewCrossOriginProtection().Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		if r.Method == "POST" && r.Header.Get("X-Lightstack") != "1" {
			w.WriteHeader(403)
			return
		}
		mux.ServeHTTP(w, r)
	}))
}
func parse(w http.ResponseWriter, r *http.Request, v any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil || d.Decode(&struct{}{}) != io.EOF {
		w.WriteHeader(400)
		return false
	}
	return true
}
func respond(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
func cookie(w http.ResponseWriter, r *http.Request, key string, age int) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: key, Path: "/", MaxAge: age, HttpOnly: true, Secure: r.TLS != nil, SameSite: http.SameSiteStrictMode})
}
func (h *api) login(w http.ResponseWriter, r *http.Request) {
	var l wire.Login
	if !parse(w, r, &l) {
		return
	}
	expected, ok := h.accounts[l.Account]
	if !ok || len(expected) < 16 || subtle.ConstantTimeCompare([]byte(l.Key), []byte(expected)) != 1 {
		w.WriteHeader(401)
		return
	}
	token := rand.Text()
	h.mu.Lock()
	defer h.mu.Unlock()
	for k, s := range h.sessions {
		if time.Now().After(s.expires) {
			delete(h.sessions, k)
		}
	}
	if len(h.sessions) >= 512 {
		w.WriteHeader(429)
		return
	}
	if old, e := r.Cookie(cookieName); e == nil {
		delete(h.sessions, old.Value)
	}
	h.sessions[token] = session{l.Account, time.Now().Add(12 * time.Hour)}
	cookie(w, r, token, 43200)
	respond(w, wire.Reply{Account: l.Account})
}
func (h *api) authorized(w http.ResponseWriter, r *http.Request) {
	c, e := r.Cookie(cookieName)
	if e != nil {
		w.WriteHeader(401)
		return
	}
	h.mu.Lock()
	s, ok := h.sessions[c.Value]
	logout := r.URL.Path == "/api/v1/logout"
	if logout || time.Now().After(s.expires) {
		delete(h.sessions, c.Value)
	}
	h.mu.Unlock()
	if !ok || time.Now().After(s.expires) {
		w.WriteHeader(401)
		return
	}
	if logout {
		cookie(w, r, "", -1)
		respond(w, wire.Reply{})
		return
	}
	if id := r.PathValue("id"); id != "" {
		Stream(h.a, id, w, r)
		return
	}
	var cmd wire.Command
	if !parse(w, r, &cmd) {
		return
	}
	out, err := h.a.Run(r.Context(), s.user, c.Value, cmd)
	switch {
	case err == nil:
		respond(w, out)
	case errors.Is(err, store.ErrConflict):
		w.WriteHeader(409)
	case errors.Is(err, store.ErrInvalid):
		w.WriteHeader(400)
	default:
		w.WriteHeader(503)
	}
}
func Stream(a *app.App, id string, w http.ResponseWriter, r *http.Request) {
	item, ok := a.Media.Lookup(id)
	if !ok || item.Kind != "video" {
		w.WriteHeader(404)
		return
	}
	f, e := a.Media.File(id)
	if e != nil {
		w.WriteHeader(409)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", "video/mp4")
	w.Header().Set("ETag", `"`+id+`"`)
	http.ServeContent(w, r, "video.mp4", time.Time{}, f)
}
