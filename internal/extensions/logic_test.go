package extensions

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"testing"
	"time"
)

// Re-exec the real worker, just as a server or local owner would.
func TestMain(m *testing.M) {
	if len(os.Args) == 2 && os.Args[1] == "-extension-worker" {
		os.Exit(Worker(os.Stdin, os.Stdout))
	}
	os.Exit(m.Run())
}

// Build a small self-authored Wasm module exporting score(i32) -> i32.
func module(ops ...byte) []byte {
	b := []byte{
		0, 97, 115, 109, 1, 0, 0, 0,
		1, 6, 1, 96, 1, 127, 1, 127,
		3, 2, 1, 0,
		7, 9, 1, 5, 's', 'c', 'o', 'r', 'e', 0, 0,
		10, byte(len(ops) + 4), 1, byte(len(ops) + 2), 0,
	}
	b = append(b, ops...)
	return append(b, 11)
}
func logicManifest(w []byte) []byte {
	return bytes.Replace(version("1.1.0"), []byte("{"), fmt.Appendf(nil, `{"logicAbi":1,"logicSHA256":"%x",`, sha256.Sum256(w)), 1)
}
func TestLogicProcess(t *testing.T) {
	h := New()
	wasm := module(32, 0, 65, 1, 106)
	if err := h.Install(t.Context(), logicManifest(wasm), wasm); err != nil {
		t.Fatal(err)
	}
	if !h.View().HasLogic {
		t.Fatal("missing logic flag")
	}
	wasm[0]++
	if v, err := h.Score(t.Context(), 8); err != nil || v != 9 {
		t.Fatal(v, err)
	}
	if err := h.Rollback(); err != nil {
		t.Fatal(err)
	}
	if _, err := h.Score(t.Context(), 8); err == nil {
		t.Fatal("logic still active")
	}
}
func TestLogicRejection(t *testing.T) {
	h := New()
	old := h.View()
	valid := module(32, 0)
	if h.Install(t.Context(), logicManifest(valid), module(65, 0)) == nil {
		t.Fatal("mismatched hash")
	}
	for name, b := range map[string][]byte{
		"empty":    {},
		"oversize": make([]byte, 128<<10),
		"broken":   {0, 1},
		"trap":     module(0),
		"import":   append(bytes.Clone(valid[:8]), 2, 1, 0),
		"memory":   append(bytes.Clone(valid[:8]), 5, 3, 1, 0, 2),
		"loop":     module(3, 64, 12, 0, 11, 65, 0),
	} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			if h.Install(ctx, logicManifest(b), b) == nil || h.View() != old {
				t.Fatal("bad upgrade accepted")
			}
			if ctx.Err() != nil {
				t.Fatal("failed to enforce worker deadline")
			}
		})
	}
}
