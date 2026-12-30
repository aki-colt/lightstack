package sources

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"

	lua "github.com/yuin/gopher-lua"
	parser "github.com/yuin/gopher-lua/parse"
)

const (
	DefaultServerVMs = 2
	MaxVMs           = 16
)

// A permit accounts for a busy VM, including creation and disposal. Idle VMs
// stay under the same limit and never execute while owned by the pool.
type pool struct {
	slots      chan struct{}
	done       chan struct{}
	mu         sync.Mutex
	idle       []*lease
	ttl        time.Duration
	generation uint64
	closed     bool
}
type lease struct {
	vm         *lua.LState
	generation uint64
	timer      *time.Timer
}

func compile(code string) (*lua.FunctionProto, error) {
	chunk, err := parser.Parse(strings.NewReader(code), "adapter")
	if err != nil {
		return nil, err
	}
	return lua.Compile(chunk, "adapter")
}
func newPool(limit int, ttl time.Duration) *pool {
	p := &pool{slots: make(chan struct{}, limit), done: make(chan struct{}), ttl: ttl}
	if ttl == 0 {
		p.idle = append(p.idle, p.create())
	}
	return p
}
func (p *pool) create() *lease {
	return &lease{vm: lua.NewState(lua.Options{SkipOpenLibs: true, CallStackSize: 32, RegistrySize: 256}), generation: p.generation}
}
func (p *pool) count() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.idle) + len(p.slots)
}
func (p *pool) take(ctx context.Context) (*lease, error) {
	select {
	case <-ctx.Done():
		return nil, timeout
	case <-p.done:
		return nil, unavailable
	case p.slots <- struct{}{}:
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed || ctx.Err() != nil {
		<-p.slots
		return nil, timeout
	}
	if len(p.idle) == 0 {
		return p.create(), nil
	}
	n := len(p.idle) - 1
	v := p.idle[n]
	p.idle = slices.Delete(p.idle, n, n+1)
	if v.timer != nil {
		v.timer.Stop()
		v.timer = nil
	}
	return v, nil
}
func (p *pool) put(v *lease, healthy bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	defer func() { <-p.slots }()
	if !healthy || p.closed || v.generation != p.generation {
		v.vm.Close()
		if !p.closed && p.ttl == 0 {
			p.idle = append(p.idle, p.create())
		}
		return
	}
	p.idle = append(p.idle, v)
	if p.ttl > 0 {
		var timer *time.Timer
		timer = time.AfterFunc(p.ttl, func() {
			p.mu.Lock()
			defer p.mu.Unlock()
			if v.timer != timer {
				return
			}
			if i := slices.Index(p.idle, v); i >= 0 {
				p.idle = slices.Delete(p.idle, i, i+1)
				v.vm.Close()
			}
		})
		v.timer = timer
	}
}
func (p *pool) drain() {
	p.generation++
	for _, v := range p.idle {
		if v.timer != nil {
			v.timer.Stop()
			v.timer = nil
		}
		v.vm.Close()
	}
	p.idle = nil
}
func (p *pool) retire() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.drain()
	if !p.closed && p.ttl == 0 && len(p.slots) == 0 {
		p.idle = append(p.idle, p.create())
	}
}
func (p *pool) close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.closed {
		p.closed = true
		close(p.done)
		p.drain()
	}
}
