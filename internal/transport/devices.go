package transport

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

func (h *api) rememberCookie(w http.ResponseWriter, r *http.Request, raw string, age int) {
	http.SetCookie(w, &http.Cookie{Name: wire.RefreshCookieName(h.scope), Value: raw, Path: h.scope + "api/v1/", MaxAge: age, HttpOnly: true, Secure: r.TLS != nil, SameSite: http.SameSiteStrictMode})
}

func (h *api) clearCookies(w http.ResponseWriter, r *http.Request) {
	h.cookie(w, r, "", -1)
	h.rememberCookie(w, r, "", -1)
}

// Authenticate each generation independently. The MAC distinguishes a real
// retired credential from an arbitrary guess at a publicly listed device ID.
// The database never receives this MAC, the account key or the raw token.
func (h *api) sign(user, body string) string {
	mac := hmac.New(sha256.New, h.accounts[user].SigningKey())
	mac.Write([]byte("lightstack/refresh/v1\x00" + h.scope + "\x00" + h.registry.Account(user) + "\x00" + body))
	return hex.EncodeToString(mac.Sum(nil))
}
func (h *api) newRefresh(user, id string) string {
	body := id + "." + rand.Text() + rand.Text()
	return body + "." + h.sign(user, body)
}

func (h *api) forget(ctx context.Context, d store.Device) error {
	err := h.registry.Forget(ctx, d)
	h.cancelSessions(d.ID, "")
	if errors.Is(err, store.ErrConflict) {
		return nil
	}
	return err
}

func (h *api) authenticateRefresh(w http.ResponseWriter, r *http.Request) (store.Device, string, bool) {
	deny := func(code int) (store.Device, string, bool) { w.WriteHeader(code); return store.Device{}, "", false }
	if !secureChannel(r) {
		return deny(403)
	}
	c, err := r.Cookie(wire.RefreshCookieName(h.scope))
	if err != nil || len(c.Value) > 256 {
		return deny(401)
	}
	id, rest, ok := strings.Cut(c.Value, ".")
	nonce, signature, hasSig := strings.Cut(rest, ".")
	if !ok || !hasSig || id == "" || nonce == "" {
		return deny(401)
	}
	d, err := h.registry.Get(r.Context(), id)
	if errors.Is(err, store.ErrConflict) {
		return deny(401)
	}
	if err != nil {
		return deny(503)
	}
	user := ""
	for account, entry := range h.accounts {
		if len(entry.SigningKey()) != 0 && h.registry.Account(account) == d.User {
			user = account
			break
		}
	}
	authentic := user != "" && hmac.Equal([]byte(signature), []byte(h.sign(user, id+"."+nonce)))
	current := d.Digest == digest(c.Value)
	if !current || !authentic || d.ExpiresAt <= time.Now().Unix() {
		// A key change invalidates a current credential, as does a replay of
		// any previously signed generation. A random invalid token has no effect.
		if current || authentic {
			if err := h.forget(context.WithoutCancel(r.Context()), d); err != nil {
				return deny(503)
			}
		}
		return deny(401)
	}
	if view := r.Header.Get("X-Lightstack-View"); view != "" && d.ViewDigest != digest(view) {
		return deny(401)
	}
	return d, user, true
}

func (h *api) refresh(w http.ResponseWriter, r *http.Request) {
	h.authMu.Lock()
	defer h.authMu.Unlock()
	d, user, ok := h.authenticateRefresh(w, r)
	if !ok {
		return
	}
	old := h.previous(r)
	if old.ctx != nil && (old.device != d.ID || old.user != user) {
		w.WriteHeader(401)
		return
	}
	if !h.space(old) {
		w.WriteHeader(429)
		return
	}
	raw, view := h.newRefresh(user, d.ID), rand.Text()
	err := h.registry.Rotate(r.Context(), d, digest(raw), digest(view), time.Now().Unix())
	if errors.Is(err, store.ErrConflict) {
		if e := h.forget(context.WithoutCancel(r.Context()), d); e != nil {
			w.WriteHeader(503)
			return
		}
		w.WriteHeader(401)
		return
	}
	if err != nil {
		w.WriteHeader(503)
		return
	}
	h.cancelSessions(d.ID, "")
	h.issue(w, r, user, view, d, raw)
}

func (h *api) manage(w http.ResponseWriter, r *http.Request, s session) {
	if !secureChannel(r) {
		w.WriteHeader(403)
		return
	}
	revoke := r.URL.Path == "/api/v1/devices/revoke"
	var v wire.RevokeDevice
	if revoke {
		if !parse(w, r, &v) {
			return
		}
		if v.ID == "" || len(v.ID) > 128 || strings.ContainsRune(v.ID, '\x00') {
			w.WriteHeader(400)
			return
		}
	}
	// Complete the state transition before sending the potentially large
	// device list to a slow client.
	h.authMu.Lock()
	out, code := h.manageLocked(r.Context(), s, v.ID)
	h.authMu.Unlock()
	if code != http.StatusOK {
		w.WriteHeader(code)
		return
	}
	if revoke && v.ID == s.device {
		h.clearCookies(w, r)
	}
	respond(w, out)
}

func (h *api) manageLocked(ctx context.Context, s session, id string) (wire.Reply, int) {
	if s.ctx.Err() != nil {
		return wire.Reply{}, 401
	}
	if id != "" {
		err := h.registry.Revoke(ctx, s.user, id)
		if errors.Is(err, store.ErrConflict) {
			return wire.Reply{}, 404
		}
		if err != nil {
			return wire.Reply{}, 503
		}
		h.cancelSessions(id, "")
		if id == s.device {
			return wire.Reply{}, http.StatusOK
		}
	}
	rows, err := h.registry.List(ctx, s.user, time.Now().Unix())
	if err != nil {
		return wire.Reply{}, 503
	}
	out := wire.Reply{Account: s.user, ViewID: s.view, DeviceID: s.device, ExpiresAt: s.expires}
	for _, d := range rows {
		out.Devices = append(out.Devices, wire.Device{ID: d.ID, Name: d.Name, CreatedAt: d.CreatedAt, LastUsedAt: d.LastUsedAt, ExpiresAt: d.ExpiresAt, Current: d.ID == s.device})
	}
	return out, http.StatusOK
}
