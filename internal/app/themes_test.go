package app

import (
	"errors"
	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
	"path/filepath"
	"testing"
)

func TestWebThemeBoundary(t *testing.T) {
	ctx := t.Context()
	a, err := Open(ctx, t.TempDir(), "sqlite", filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	for _, bad := range []wire.Command{{Op: "addons.import", ThemeZIP: []byte("oops")}, {Op: "addons.remove", Item: "missing"}, {Op: "addons.state", Shelf: "other"}} {
		if _, err := a.Run(ctx, "alice", "session", bad); err == nil {
			t.Fatal(bad.Op)
		}
	}
	if _, err := a.Run(ctx, "alice", "session", wire.Command{Op: "addons.select", Stamp: "stale"}); !errors.Is(err, store.ErrConflict) {
		t.Fatal(err)
	}
	for _, user := range []string{"alice", "bob"} {
		r, err := a.Run(ctx, user, "session", wire.Command{Op: "addons.state"})
		if err != nil || string(r.AddonData) != "{}" || r.ThemeRevision != "" {
			t.Fatal(err, r.ThemeRevision)
		}
	}
}
