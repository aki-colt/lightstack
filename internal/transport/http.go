// Package transport serves an explicitly configured read-only library.
package transport

import (
	"context"
	"crypto/sha256"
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

	"github.com/aki-colt/lightstack/internal/accounts"
	"github.com/aki-colt/lightstack/internal/app"
	"github.com/aki-colt/lightstack/internal/locale"
	"github.com/aki-colt/lightstack/internal/mount"
	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

const cookieName = "lightstack_session"

type session struct {
	device     string
	expires    int64
	credential [32]byte
	user       string
	view       string
	ctx        context.Context
	cancel     context.CancelFunc
}
type api struct {
	authMu       sync.Mutex
	registry     app.DeviceRegistry
	scope, name  string
	a            *app.App
	accounts     map[string]accounts.Entry
	verification chan struct{}
	mu           sync.Mutex
	sessions     map[string]session
}

func Handler(a *app.App, web string, accounts map[string]string) http.Handler {
	h, _ := Mount("/", a, web, accounts)
	return h
}

// Mount preserves the configured prefix on the wire, including session cookies.
func Mount(raw string, a *app.App, web string, passwords map[string]string) (http.Handler, error) {
	entries := make(map[string]accounts.Entry, len(passwords))
	for id, password := range passwords {
		entries[id] = accounts.Password(password)
	}
	return MountAccounts(raw, a, web, entries)
}

// MountAccounts accepts validated server records. Limit concurrent Argon2id work
// per mounted service without blocking session renewal or playback.
func MountAccounts(raw string, a *app.App, web string, entries map[string]accounts.Entry) (http.Handler, error) {
	scope, err := mount.Path(raw)
	if err != nil {
		return nil, err
	}
	name := cookieName
	if scope != "/" {
		name += fmt.Sprintf("_%.16x", sha256.Sum256([]byte(scope)))
	}
	h := &api{scope: scope, name: name, a: a, accounts: entries, verification: make(chan struct{}, 2), sessions: map[string]session{}}
	var instance string
	if a != nil {
		h.registry = a.DeviceRegistry(scope)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		instance, err = h.registry.Instance(ctx)
		if err != nil {
			return nil, err
		}
	}
	mux := http.NewServeMux()
	labels, err := json.Marshal(locale.Shell())
	if err != nil {
		return nil, err
	}
	mux.HandleFunc("GET /messages.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write([]byte("window.lightStackMessages="))
		w.Write(labels)
	})
	for _, name := range []string{"index.html", "lightstack.svg", "app.wasm", "wasm_exec.js", "THIRD-PARTY.txt"} {
		path := "/" + name
		if name == "index.html" {
			path = "/{$}"
		}
		mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
			switch name {
			case "lightstack.svg":
				w.Header().Set("Content-Type", "image/svg+xml")
			case "app.wasm":
				w.Header().Set("Content-Type", "application/wasm")
			}
			http.ServeFile(w, r, filepath.Join(web, name))
		})
	}
	if instance != "" {
		mux.HandleFunc("GET /api/v1/identity", func(w http.ResponseWriter, r *http.Request) {
			respond(w, wire.ServerIdentity{Product: "Lightstack", Protocol: wire.Protocol, ID: instance})
		})
	}
	mux.HandleFunc("POST /api/v1/login", h.login)
	mux.HandleFunc("POST /api/v1/refresh", h.refresh)
	mux.HandleFunc("POST /api/v1/logout", h.logout)
	mux.HandleFunc("POST /api/v1/devices", h.authorized)
	mux.HandleFunc("POST /api/v1/devices/revoke", h.authorized)
	mux.HandleFunc("POST /api/v1/action", h.authorized)
	mux.HandleFunc("POST /api/v1/theme", h.authorized)
	mux.HandleFunc("POST /api/v1/upload", h.authorized)
	mux.HandleFunc("GET /api/v1/stream/{id}", h.authorized)
	inner := http.NewCrossOriginProtection().Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		if pin := r.Header.Get("X-Lightstack-Instance"); pin != "" && pin != instance {
			w.WriteHeader(412)
			return
		}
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
	limit := int64(8192)
	if _, ok := v.(*wire.Command); ok {
		limit = 96 << 10
		if r.URL.Path == "/api/v1/theme" {
			limit = 352 << 10
		}
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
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
func (h *api) authorized(w http.ResponseWriter, r *http.Request) {
	c, e := r.Cookie(h.name)
	if e != nil {
		w.WriteHeader(401)
		return
	}
	s, ok := h.current(c.Value)
	view := r.Header.Get("X-Lightstack-View")
	if r.Method != "POST" {
		view = r.URL.Query().Get("view")
	}
	browser := r.Header.Get("Sec-Fetch-Site") != "" || r.Header.Get("Origin") != ""
	if !ok || view != "" && view != s.view {
		w.WriteHeader(401)
		return
	}
	if s.device != "" && !secureChannel(r) {
		w.WriteHeader(403)
		return
	}
	if r.URL.Path == "/api/v1/devices" || r.URL.Path == "/api/v1/devices/revoke" {
		if view == "" {
			w.WriteHeader(401)
			return
		}
		h.manage(w, r, s)
		return
	}
	if id := r.PathValue("id"); id != "" {
		if browser && view == "" {
			w.WriteHeader(401)
			return
		}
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
	if r.URL.Path == "/api/v1/theme" && view == "" {
		w.WriteHeader(401)
		return
	}
	if !parse(w, r, &cmd) {
		return
	}
	if (r.URL.Path == "/api/v1/theme") != (cmd.Op == "addons.import") {
		w.WriteHeader(400)
		return
	}
	if strings.HasPrefix(cmd.Op, "addons.") && view == "" {
		w.WriteHeader(401)
		return
	}
	requiresView := browser && cmd.Op != "library" || cmd.Op == "metadata.set" || cmd.Op == "sources.favorite" || strings.HasPrefix(cmd.Op, "downloads.") || strings.HasPrefix(cmd.Op, "artwork.") || strings.HasPrefix(cmd.Op, "disk.") || strings.HasPrefix(cmd.Op, "folders.") || strings.HasPrefix(cmd.Op, "collections.") || strings.HasPrefix(cmd.Op, "family.") || cmd.Shelf != ""
	if s.ctx.Err() != nil || view == "" && requiresView {
		w.WriteHeader(401)
		return
	}
	ctx, cancel := context.WithCancel(s.ctx)
	defer cancel()
	defer context.AfterFunc(r.Context(), cancel)()
	if cmd.Op == "family.invite" {
		if _, ok := h.accounts[cmd.Target]; !ok {
			w.WriteHeader(400)
			return
		}
	}
	out, err := h.a.Run(ctx, s.user, digest(c.Value), cmd)
	if strings.HasPrefix(cmd.Op, "downloads.") && s.ctx.Err() != nil {
		h.a.CancelDownloads(s.user, digest(c.Value))
		w.WriteHeader(401)
		return
	}
	if cmd.Op == "library" {
		out.DeviceID = s.device
		out.ExpiresAt = s.expires
	}
	out.ViewID = s.view
	switch {
	case err == nil:
		respond(w, out)
	case errors.Is(err, app.ErrForbidden):
		w.WriteHeader(403)
	case errors.Is(err, app.ErrBusy):
		w.WriteHeader(409)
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
	if !ok || (item.Kind != "video" && item.Kind != "audio") {
		w.WriteHeader(404)
		return
	}
	f, e := a.Media.File(id)
	if e != nil {
		w.WriteHeader(409)
		return
	}
	defer f.Close()
	mimeType := a.Media.VideoContentType(id)
	var source io.ReadSeeker = f
	tag := id
	if r.URL.Query().Get("audio") == "off" {
		st, err := f.Stat()
		if err != nil || mimeType != "video/mp4" {
			w.WriteHeader(http.StatusUnprocessableEntity)
			return
		}
		// Never silently retry a flagged stream with the original audio.
		source, ok = videoOnly(f, st.Size())
		if !ok {
			w.WriteHeader(http.StatusUnprocessableEntity)
			return
		}
		tag += "-video-only"
	}
	w.Header().Set("Content-Type", mimeType)
	w.Header().Set("ETag", `"`+tag+`"`)
	http.ServeContent(w, r, item.Kind, time.Time{}, guardedFile{source, ctx})
}
