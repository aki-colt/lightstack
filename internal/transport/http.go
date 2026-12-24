// Package transport serves an explicitly configured read-only library.
package transport

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/aki-colt/lightstack/internal/app"
	"github.com/aki-colt/lightstack/internal/mount"
	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

const cookieName = "lightstack_session"

type session struct {
	user   string
	view   string
	ctx    context.Context
	cancel context.CancelFunc
}
type api struct {
	scope, name string
	a           *app.App
	accounts    map[string]string
	mu          sync.Mutex
	sessions    map[string]session
}

func Handler(a *app.App, web string, accounts map[string]string) http.Handler {
	h, _ := Mount("/", a, web, accounts)
	return h
}

// Mount preserves the configured prefix on the wire, including session cookies.
func Mount(raw string, a *app.App, web string, accounts map[string]string) (http.Handler, error) {
	scope, err := mount.Path(raw)
	if err != nil {
		return nil, err
	}
	name := cookieName
	if scope != "/" {
		name += fmt.Sprintf("_%.16x", sha256.Sum256([]byte(scope)))
	}
	h := &api{scope: scope, name: name, a: a, accounts: accounts, sessions: map[string]session{}}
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
	mux.HandleFunc("POST /api/v1/upload", h.authorized)
	mux.HandleFunc("GET /api/v1/stream/{id}", h.authorized)
	inner := http.NewCrossOriginProtection().Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
	prefix := strings.TrimSuffix(scope, "/")
	mounted := http.StripPrefix(prefix, inner)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if r.URL.EscapedPath() != p {
			http.NotFound(w, r)
			return
		}
		if prefix != "" && p == prefix && r.Method == "GET" {
			http.Redirect(w, r, scope, http.StatusPermanentRedirect)
			return
		}
		if !strings.HasPrefix(p, scope) || p != scope && path.Clean(p) != p {
			http.NotFound(w, r)
			return
		}
		mounted.ServeHTTP(w, r)
	}), nil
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
func (h *api) cookie(w http.ResponseWriter, r *http.Request, key string, age int) {
	http.SetCookie(w, &http.Cookie{Name: h.name, Value: key, Path: h.scope, MaxAge: age, HttpOnly: true, Secure: r.TLS != nil, SameSite: http.SameSiteStrictMode})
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
		if s.ctx.Err() != nil {
			delete(h.sessions, k)
		}
	}
	if len(h.sessions) >= 512 {
		w.WriteHeader(429)
		return
	}
	if old, e := r.Cookie(h.name); e == nil {
		if prev, ok := h.sessions[old.Value]; ok {
			prev.cancel()
			delete(h.sessions, old.Value)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Hour)
	view := rand.Text()
	h.sessions[token] = session{l.Account, view, ctx, cancel}
	h.cookie(w, r, token, 43200)
	respond(w, wire.Reply{Account: l.Account, ViewID: view})
}
func (h *api) authorized(w http.ResponseWriter, r *http.Request) {
	c, e := r.Cookie(h.name)
	if e != nil {
		w.WriteHeader(401)
		return
	}
	h.mu.Lock()
	s, ok := h.sessions[c.Value]
	logout := r.URL.Path == "/api/v1/logout"
	view := r.Header.Get("X-Lightstack-View")
	if r.Method != "POST" {
		view = r.URL.Query().Get("view")
	}
	browser := r.Header.Get("Sec-Fetch-Site") != "" || r.Header.Get("Origin") != ""
	if !ok || s.ctx.Err() != nil || (view != "" && view != s.view) || (browser && logout && view == "") {
		h.mu.Unlock()
		w.WriteHeader(401)
		return
	}
	if logout {
		delete(h.sessions, c.Value)
		s.cancel()
	}
	h.mu.Unlock()
	if logout {
		h.cookie(w, r, "", -1)
		respond(w, wire.Reply{})
		return
	}
	if id := r.PathValue("id"); id != "" {
		serveStream(h.a, id, w, r, s.ctx)
		return
	}
	if r.URL.Path == "/api/v1/upload" {
		if view == "" {
			w.WriteHeader(401)
			return
		}
		h.upload(s, w, r)
		return
	}
	var cmd wire.Command
	if !parse(w, r, &cmd) {
		return
	}
	if s.ctx.Err() != nil || (browser && view == "" && cmd.Op != "library") {
		w.WriteHeader(401)
		return
	}
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	defer context.AfterFunc(s.ctx, cancel)()
	out, err := h.a.Run(ctx, s.user, c.Value, cmd)
	out.ViewID = s.view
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
	serveStream(a, id, w, r, r.Context())
}

// Hide WriterTo so each copy chunk rechecks the session, including Range requests.
type guardedFile struct {
	io.ReadSeeker
	session context.Context
}

func (g guardedFile) Read(p []byte) (int, error) {
	if err := g.session.Err(); err != nil {
		return 0, err
	}
	return g.ReadSeeker.Read(p)
}
func serveStream(a *app.App, id string, w http.ResponseWriter, r *http.Request, ctx context.Context) {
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
	http.ServeContent(w, r, "video.mp4", time.Time{}, guardedFile{f, ctx})
}
