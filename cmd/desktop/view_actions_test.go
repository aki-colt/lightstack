package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func viewActions(t *testing.T, x *screen, win *ui.Tester) (wait, click func(string)) {
	t.Helper()
	wait = func(label string) {
		t.Helper()
		for end := time.Now().Add(2 * time.Second); time.Now().Before(end); {
			win.Frame()
			if !x.busy && win.HasText(label) {
				return
			}
			time.Sleep(time.Millisecond)
		}
		t.Fatalf("missing %s %v", label, win.Texts())
	}
	click = func(label string) {
		t.Helper()
		wait(label)
		if err := win.Click(label); err != nil {
			t.Fatal(err)
		}
		win.Frame()
	}
	return wait, click
}
