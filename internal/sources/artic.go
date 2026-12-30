package sources

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/aki-colt/lightstack/internal/picture"
	"github.com/aki-colt/lightstack/internal/wire"
)

var imageKey = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// Artwork uses only an image identifier from a fresh, account-scoped result.
// Neither a client nor Lua can choose a network location.
func (h *Host) Artwork(ctx context.Context, user, query string, page, index int, expected string) (wire.Hit, []byte, error) {
	key, ok := lookupKey(user, strings.TrimSpace(query), page)
	if !ok || index < 0 || index >= pageSize {
		return wire.Hit{}, nil, invalid
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	p := h.providers["artic"]
	hit, err := p.reserveImage(ctx, key, index, expected, h.now)
	if err != nil {
		return wire.Hit{}, nil, err
	}
	address := "https://www.artic.edu/iiif/2/" + hit.ImageID + "/full/843,/0/default.jpg"
	data, retry, err := h.fetch(ctx, "artic", address, "image/jpeg")
	defer p.finish(key, wire.SourceResult{}, h.now(), retry, nil)
	if err == nil && !picture.Matches(data, ".jpg") {
		err = unavailable
	}
	if ctx.Err() != nil {
		err = timeout
	}
	if err != nil {
		return wire.Hit{}, nil, err
	}
	return hit, data, nil
}

// Wait only for the short gap after a search. Never queue another request
// behind an active one, and recheck cache expiry before leaving the lock.
func (p *provider) reserveImage(ctx context.Context, key cacheKey, index int, expected string, clock func() time.Time) (wire.Hit, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := clock()
	saved, ok := p.cache[key]
	if !ok || !now.Before(saved.expires) || index >= len(saved.result.Hits) || saved.result.Hits[index].ImageID != expected || !imageKey.MatchString(expected) {
		return wire.Hit{}, invalid
	}
	delay := p.next.Sub(now)
	if p.active || delay > time.Second {
		return wire.Hit{}, busy
	}
	if delay > 0 {
		p.active = true
		p.mu.Unlock()
		select {
		case <-ctx.Done():
		case <-time.After(delay):
		}
		p.mu.Lock()
		p.active = false
		now = clock()
	}
	if ctx.Err() != nil {
		return wire.Hit{}, timeout
	}
	if !now.Before(saved.expires) {
		return wire.Hit{}, invalid
	}
	p.active = true
	p.next = now.Add(time.Second)
	return saved.result.Hits[index], nil
}
