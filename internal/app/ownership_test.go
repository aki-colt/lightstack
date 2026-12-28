package app

import (
	"context"
	"path/filepath"
	"testing"
)

func TestSQLiteProfileHasOneOwner(t *testing.T) {
	root := t.TempDir()
	state := filepath.Join(t.TempDir(), "local.db")
	open := func() (*App, error) { return OpenExclusive(context.Background(), root, "sqlite", state) }
	a, err := open()
	if err != nil {
		t.Fatal(err)
	}
	if b, err := open(); err == nil {
		b.Close()
		a.Close()
		t.Fatal("second profile owner")
	}
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	c, err := open()
	if err != nil {
		t.Fatal(err)
	}
	c.Close()
}
