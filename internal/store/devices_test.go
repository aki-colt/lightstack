package store

import (
	"crypto/rand"
	"errors"
	"sync"
	"testing"
)

func testDevices(t *testing.T, first, second *Store) {
	t.Helper()
	ctx, scope := t.Context(), rand.Text()
	id, err := first.InstanceID(ctx, scope)
	if err != nil || len(id) != 26 {
		t.Fatal("instance identity", err)
	}
	if got, e := second.InstanceID(ctx, scope); e != nil || got != id {
		t.Fatal("unstable instance identity", e)
	}
	if got, e := second.InstanceID(ctx, scope+"x"); e != nil || got == id {
		t.Fatal("shared mount identity", e)
	}
	d := Device{ID: rand.Text(), User: rand.Text(), Name: "书房 🖥", Digest: rand.Text(), ViewDigest: rand.Text(), CreatedAt: 100, LastUsedAt: 100, ExpiresAt: 200}
	if err := first.IssueDevice(ctx, scope, d); err != nil {
		t.Fatal(err)
	}
	if got, err := second.Device(ctx, scope, d.ID); err != nil || got != d {
		t.Fatal("device not durable", err)
	}
	if _, err := second.Device(ctx, scope+"x", d.ID); !errors.Is(err, ErrConflict) {
		t.Fatal("wrong mount", err)
	}
	if got, err := second.Devices(ctx, scope, d.User+"x", 100); err != nil || len(got) != 0 {
		t.Fatal("cross-account list", err)
	}
	if err := second.RevokeDevice(ctx, scope, d.User+"x", d.ID); !errors.Is(err, ErrConflict) {
		t.Fatal("cross-account revoke", err)
	}
	var wg sync.WaitGroup
	winners := make(chan string, 8)
	for i := range 8 {
		wg.Go(func() {
			db := []*Store{first, second}[i%2]
			fresh := rand.Text()
			if err := db.RotateDevice(ctx, scope, d.ID, d.Digest, fresh, "new-view", 101); err == nil {
				winners <- fresh
			} else if !errors.Is(err, ErrConflict) {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if len(winners) != 1 {
		t.Fatal("unexpected rotation count", len(winners))
	}
	winner := <-winners
	got, err := first.Devices(ctx, scope, d.User, 199)
	if err != nil || len(got) != 1 || got[0].Digest != winner || got[0].ViewDigest != "new-view" || got[0].ExpiresAt != 200 || got[0].LastUsedAt != 101 {
		t.Fatal("rotation changed lifetime or lost update", err)
	}
	if got, err := second.Devices(ctx, scope, d.User, 200); err != nil || len(got) != 0 {
		t.Fatal("expired device listed", err)
	}
	if err := first.RotateDevice(ctx, scope, d.ID, winner, rand.Text(), rand.Text(), 200); !errors.Is(err, ErrConflict) {
		t.Fatal("expired rotation", err)
	}
	invalid := d
	invalid.Digest = ""
	if err := first.SwapDevices(ctx, scope, &invalid, d); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	if got, err := second.Device(ctx, scope, d.ID); err != nil || got.Digest != winner {
		t.Fatal("failed switch signed out old device", err)
	}
	if err := first.RevokeDevice(ctx, scope, d.User, d.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := second.Device(ctx, scope, d.ID); !errors.Is(err, ErrConflict) {
		t.Fatal("revocation not visible", err)
	}
}
