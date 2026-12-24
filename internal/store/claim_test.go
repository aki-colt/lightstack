package store

import (
	"errors"
	"testing"
)

func TestPreparedPageConflict(t *testing.T) {
	s := mustStore(t, "sqlite", ":memory:")
	ctx := t.Context()
	p, e := s.ClaimAt(ctx, "a", "b", 0)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.Save(ctx, "a", "b", p.Epoch, 1, 1); e != nil {
		t.Fatal(e)
	}
	if _, e = s.ClaimAt(ctx, "a", "b", 0); !errors.Is(e, ErrConflict) {
		t.Fatal(e)
	}
	if _, e = s.Save(ctx, "a", "b", p.Epoch, 2, 2); e != nil {
		t.Fatal("failed claim displaced active writer", e)
	}
}
