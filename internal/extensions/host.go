package extensions

import (
	"context"
	"crypto/rand"
	"errors"
	"slices"
	"sync"
)

// Host keeps one previous in-memory release. The activation nonce changes even
// on rollback so an old confirmation can never authorize a new action.
type Host struct {
	palette           paletteRelease
	catalog           catalogPage
	mu                sync.RWMutex
	current, previous release
	disabled          bool
	pinned            bool
	active            context.Context
	cancel            context.CancelFunc
}

func New() *Host {
	r, err := parse(builtin, nil)
	if err != nil {
		panic(err)
	}
	h := &Host{catalog: builtinDiscovery()}
	h.activate(r)
	return h
}

func (h *Host) activate(r release) {
	if h.cancel != nil {
		h.cancel()
	}
	r.view.Revision = rand.Text()
	h.current = r
	h.active, h.cancel = context.WithCancel(context.Background())
}

func (h *Host) View() View {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if h.disabled {
		return View{}
	}
	return h.current.view
}

// WithRevision guards the complete write against a concurrent update or
// disable. The caller must enforce account and membership authorization
// separately. The callback must not re-enter Host.
func (h *Host) WithRevision(revision string, fn func() error) error {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if h.disabled || revision == "" || h.current.view.Revision != revision {
		return ErrStale
	}
	return fn()
}

func (h *Host) Install(ctx context.Context, data, logic []byte) error {
	r, err := parse(data, logic)
	if err != nil {
		return err
	}
	h.mu.RLock()
	current, pinned := h.current, h.pinned
	h.mu.RUnlock()
	if pinned {
		return ErrStale
	}
	if r.digest == current.digest {
		return nil
	}
	if slices.Compare(r.number[:], current.number[:]) <= 0 {
		return ErrVersion
	}
	if r.view.HasLogic {
		if _, err := runLogic(ctx, r.logic, 0); err != nil {
			return err
		}
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if h.pinned || current.view.Revision != h.current.view.Revision {
		return ErrStale
	}
	h.previous = h.current
	h.activate(r)
	return nil
}

// Pinning is fail-closed. A rejected release is not a rollback candidate.
// A monitor restart reads the marker before looking at any staged package.
func (h *Host) pinBuiltin(pin bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if pin == h.pinned {
		return
	}
	h.pinned = pin
	if pin {
		h.catalog = builtinDiscovery()
		h.palette = paletteRelease{}
		r, err := parse(builtin, nil)
		if err != nil {
			panic(err)
		}
		h.previous = release{}
		h.activate(r)
	}
}

// Rollback reverts one live activation. Operators should instead use the
// persistent rollback marker to pin the embedded package across restarts.
func (h *Host) Rollback() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.previous.view.ID == "" {
		return errors.New("no previous extension release")
	}
	h.activate(h.previous)
	h.previous = release{}
	return nil
}

func (h *Host) Disable() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.disabled = true
	h.cancel()
}

func (h *Host) Enable() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.disabled {
		h.activate(h.current)
		h.disabled = false
	}
}

// Score returns an optional display calculation, never a library command.
func (h *Host) Score(ctx context.Context, position int32) (int32, error) {
	h.mu.RLock()
	r, active, disabled := h.current, h.active, h.disabled
	h.mu.RUnlock()
	if disabled || !r.view.HasLogic {
		return 0, ErrLogic
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := context.AfterFunc(active, cancel)
	defer stop()
	v, err := runLogic(ctx, r.logic, position)
	if active.Err() != nil {
		return 0, ErrStale
	}
	return v, err
}
