package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// Re-enter the actual CLI with a fresh process and no application environment.
func TestMain(m *testing.M) {
	if os.Getenv("LIGHTSTACK_CLI_TEST") == "1" {
		main()
		return
	}
	os.Exit(m.Run())
}

func TestCheckExtensionsCLI(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	samples, err := filepath.Abs("../../internal/extensions")
	if err != nil {
		t.Fatal(err)
	}
	work := t.TempDir()
	invoke := func(code int, want string, args ...string) {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, executable, args...)
		cmd.Dir = work
		cmd.Env = []string{"LIGHTSTACK_CLI_TEST=1", "SystemRoot=" + os.Getenv("SystemRoot"), "TMP=" + work, "TEMP=" + work}
		out, e := cmd.CombinedOutput()
		var exit *exec.ExitError
		if e != nil && !errors.As(e, &exit) {
			t.Fatal(e)
		}
		if cmd.ProcessState.ExitCode() != code || !bytes.Contains(out, []byte(want)) || bytes.Contains(out, []byte("LIGHTSTACK_ACCOUNTS")) {
			t.Fatalf("exit %d, output %q", cmd.ProcessState.ExitCode(), out)
		}
	}
	run := func(code int, want string, args ...string) {
		t.Helper()
		invoke(code, want, append([]string{"-check-extensions"}, args...)...)
	}
	invoke(2, "-check-extensions", "-media", work, "extra", "-check-extensions", samples)
	invoke(2, "-check-extensions", "--", "-check-extensions", samples)
	run(0, "theme.palette", samples)
	run(1, "manifest.json", work)
	run(2, "-check-extensions")
	run(2, "-check-extensions", "")
	run(2, "-check-extensions", samples, "-listen", "127.0.0.1:0")
	run(2, "-check-extensions", samples, "extra")
	if files, e := os.ReadDir(work); e != nil || len(files) != 0 {
		t.Fatal("unexpected output files", e)
	}
}
