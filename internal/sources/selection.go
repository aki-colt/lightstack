package sources

import "github.com/aki-colt/lightstack/internal/wire"

// CachedHit never initiates a search or extends the result lifetime.
func (h *Host) CachedHit(user, id, query string, page, index int) (wire.Hit, bool) {
	key, ok := lookupKey(user, query, page)
	p := h.providers[id]
	if !ok || p == nil || index < 0 || index >= pageSize {
		return wire.Hit{}, false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	saved, ok := p.cache[key]
	if !ok || !h.now().Before(saved.expires) || saved.result.Status != "ok" || index >= len(saved.result.Hits) {
		return wire.Hit{}, false
	}
	return saved.result.Hits[index], true
}
