package main

import (
	"context"
	"github.com/aki-colt/lightstack/internal/wire"
	"testing"
)

type recordingBackend struct{ commands []wire.Command }

func (b *recordingBackend) Run(_ context.Context, c wire.Command) (wire.Reply, error) {
	b.commands = append(b.commands, c)
	return wire.Reply{}, nil
}
func TestDispatchCapturesAccountAndShelfBeforeWorker(t *testing.T) {
	for _, op := range []string{"add", "preview", "unlink", "collections.edit", "library", "metadata"} {
		b := &recordingBackend{}
		x := &screen{api: b, data: wire.Reply{Shelf: "first"}}
		work := x.command(wire.Command{Op: op})
		x.api = &recordingBackend{}
		x.data.Shelf = "next"
		if _, err := work(); err != nil || len(b.commands) != 1 {
			t.Fatal(op, err)
		}
		want := "first"
		if op == "library" || op == "metadata" {
			want = ""
		}
		if got := b.commands[0].Shelf; got != want {
			t.Fatal(op, got)
		}
	}
}
