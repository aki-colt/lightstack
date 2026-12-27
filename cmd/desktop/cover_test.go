package main

import (
	"github.com/egoist/mygo/ui"
	"image"
	"testing"
)

func TestCoverCache(t *testing.T) {
	var c coverCache
	b := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 4, 4)))
	c.put("a", b)
	for i := 1; i < maxCovers; i++ {
		c.put(string(rune(100+i)), b)
	}
	if c.get("a") != b {
		t.Fatal("miss")
	}
	c.put("next", b)
	if c.get("a") != b || c.get("e") != nil || len(c.entries) != maxCovers {
		t.Fatal("LRU order")
	}
	c.reset()
	if c.get("a") != nil {
		t.Fatal("previous session")
	}
}
func TestCoverFlight(t *testing.T) {
	var c coverCache
	a, first := c.subscribe("same")
	b, second := c.subscribe("same")
	if !first || second || a != b {
		t.Fatal("duplicate load")
	}
	c.release("same", a)
	if a.ctx.Err() != nil {
		t.Fatal("cancelled shared load")
	}
	c.release("same", b)
	if a.ctx.Err() == nil {
		t.Fatal("abandoned work")
	}
	fresh, _ := c.subscribe("same")
	c.reset()
	if fresh.ctx.Err() == nil {
		t.Fatal("logout missed request")
	}
}
