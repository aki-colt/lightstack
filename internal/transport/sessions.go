package transport

import (
	"context"
	"crypto/rand"
	"crypto/sha256"

	"encoding/hex"
	"errors"
	"net"
	"net/http"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

const (
	accessSeconds = 12 * 60 * 60
	deviceSeconds = 30 * 24 * 60 * 60
)

// Trust the actual TLS channel or a local client connecting to a local
// origin. Forwarded headers cannot upgrade an insecure connection.
func secureChannel(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	host := r.Host
	if name, _, err := net.SplitHostPort(host); err == nil {
		host = name
	}
	host = strings.Trim(host, "[]")
	peer, _, err := net.SplitHostPort(r.RemoteAddr)
	return err == nil && net.ParseIP(peer).IsLoopback() && (strings.EqualFold(host, "localhost") || net.ParseIP(host).IsLoopback())
}

func digest(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func (h *api) current(value string) (session, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	id := digest(value)
	s, ok := h.sessions[id]
	if ok && (s.ctx.Err() != nil || s.credential != sha256.Sum256(h.accounts[s.user].SigningKey())) {
		delete(h.sessions, id)
		s.cancel()
		return session{}, false
	}
	return s, ok
}

func (h *api) cancelSessions(device, view string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for id, s := range h.sessions {
		if s.ctx.Err() != nil || device != "" && s.device == device || view != "" && s.view == view {
			s.cancel()
			if h.a != nil {
				h.a.CancelDownloads(s.user, id)
			}
			delete(h.sessions, id)
		}
	}
}

func (h *api) space(old session) bool {
	h.cancelSessions("", "")
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.sessions) < 512 || old.ctx != nil && old.ctx.Err() == nil
}

func (h *api) previous(r *http.Request) session {
	if c, e := r.Cookie(h.name); e == nil {
		if s, ok := h.current(c.Value); ok {
			return s
		}
	}
	return session{}
}

// All issuance and revocation runs under authMu. Ordinary access checks
// use only mu and do not wait on I/O to unrelated devices.
func (h *api) issue(w http.ResponseWriter, r *http.Request, user, view string, d store.Device, raw string) {
	now := time.Now()
	deadline := now.Add(accessSeconds * time.Second)
	if d.ID != "" && time.Unix(d.ExpiresAt, 0).Before(deadline) {
		deadline = time.Unix(d.ExpiresAt, 0)
	}
	if !deadline.After(now) {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	token := rand.Text() + rand.Text()
	h.mu.Lock()
	sid := digest(token)
	if h.a != nil {
		context.AfterFunc(ctx, func() { h.a.CancelDownloads(user, sid) })
	}
	h.sessions[sid] = session{user: user, view: view, ctx: ctx, cancel: cancel, device: d.ID, expires: d.ExpiresAt, credential: sha256.Sum256(h.accounts[user].SigningKey())}
	h.mu.Unlock()
	h.cookie(w, r, token, int(deadline.Unix()-now.Unix()))
	if d.ID != "" {
		h.rememberCookie(w, r, raw, int(d.ExpiresAt-now.Unix()))
	} else if _, err := r.Cookie(wire.RefreshCookieName(h.scope)); err == nil {
		h.rememberCookie(w, r, "", -1)
	}
	respond(w, wire.Reply{Account: user, ViewID: view, DeviceID: d.ID, ExpiresAt: d.ExpiresAt})
}

func (h *api) login(w http.ResponseWriter, r *http.Request) {
	var l wire.Login
	if !parse(w, r, &l) {
		return
	}
	select {
	case h.verification <- struct{}{}:
	default:
		w.WriteHeader(http.StatusTooManyRequests)
		return
	}
	verified := h.accounts[l.Account].Verify(l.Key)
	<-h.verification
	if !verified {
		w.WriteHeader(401)
		return
	}
	if l.Remember {
		if !secureChannel(r) {
			w.WriteHeader(403)
			return
		}
		l.DeviceName = strings.TrimSpace(l.DeviceName)
		if utf8.RuneCountInString(l.DeviceName) > 64 || strings.IndexFunc(l.DeviceName, unicode.IsControl) >= 0 {
			w.WriteHeader(400)
			return
		}
		if l.DeviceName == "" {
			l.DeviceName = "未命名设备"
		}
	}
	h.authMu.Lock()
	defer h.authMu.Unlock()
	old := h.previous(r)
	if !h.space(old) {
		w.WriteHeader(429)
		return
	}
	var next *store.Device
	var raw string
	var d store.Device
	view := rand.Text()
	if l.Remember {
		now := time.Now().Unix()
		d = store.Device{ID: rand.Text(), User: h.registry.Account(l.Account), Name: l.DeviceName, CreatedAt: now, LastUsedAt: now, ExpiresAt: now + deviceSeconds, ViewDigest: digest(view)}
		raw = h.newRefresh(l.Account, d.ID)
		d.Digest = digest(raw)
		next = &d
	}
	if !h.swapDevices(w, r, old, next) {
		return
	}
	h.issue(w, r, l.Account, view, d, raw)
}

// A new password login must also retire an old remembered cookie when its
// shorter access session has expired or disappeared during server restart.
func (h *api) swapDevices(w http.ResponseWriter, r *http.Request, old session, next *store.Device) bool {
	var prior []store.Device
	if old.device != "" {
		if !secureChannel(r) {
			w.WriteHeader(403)
			return false
		}
		prior = append(prior, store.Device{ID: old.device, User: h.registry.Account(old.user)})
	}
	if c, err := r.Cookie(wire.RefreshCookieName(h.scope)); err == nil && secureChannel(r) {
		id, _, _ := strings.Cut(c.Value, ".")
		if id != "" && id != old.device {
			d, err := h.registry.Get(r.Context(), id)
			if err != nil && !errors.Is(err, store.ErrConflict) {
				w.WriteHeader(503)
				return false
			}
			if err == nil && d.Digest == digest(c.Value) {
				prior = append(prior, d)
			}
		}
	}
	if err := h.registry.Swap(r.Context(), next, prior...); err != nil {
		if errors.Is(err, store.ErrDeviceLimit) {
			w.WriteHeader(429)
		} else {
			w.WriteHeader(503)
		}
		return false
	}
	h.cancelSessions(old.device, old.view)
	for _, d := range prior {
		if d.ID != old.device {
			h.cancelSessions(d.ID, "")
		}
	}
	return true
}

func (h *api) logout(w http.ResponseWriter, r *http.Request) {
	h.authMu.Lock()
	defer h.authMu.Unlock()
	old := h.previous(r)
	view := r.Header.Get("X-Lightstack-View")
	browser := r.Header.Get("Sec-Fetch-Site") != "" || r.Header.Get("Origin") != ""
	if old.ctx == nil {
		if !secureChannel(r) || view == "" {
			w.WriteHeader(401)
			return
		}
		d, _, ok := h.authenticateRefresh(w, r)
		if !ok {
			return
		}
		if err := h.forget(r.Context(), d); err != nil {
			w.WriteHeader(503)
			return
		}
	} else {
		if view != "" && view != old.view || browser && view == "" {
			w.WriteHeader(401)
			return
		}
		if !h.swapDevices(w, r, old, nil) {
			return
		}
	}
	h.clearCookies(w, r)
	respond(w, wire.Reply{})
}
