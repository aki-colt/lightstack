package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func invoke(t *testing.T, args ...string) (int, string) {
	t.Helper()
	for _, key := range []string{"LIGHTSTACK_SERVER", "LIGHTSTACK_ACCOUNT", "LIGHTSTACK_INSTANCE"} {
		t.Setenv(key, "")
	}
	var out, stderr bytes.Buffer
	code := run(context.Background(), append([]string{"--json"}, args...), strings.NewReader("canary-test\n"), &out, &stderr)
	if !json.Valid(out.Bytes()) || strings.Contains(out.String()+stderr.String(), "canary-test") {
		t.Fatal("missing JSON or unredacted output")
	}
	return code, out.String()
}
func TestRejectUnsafeArguments(t *testing.T) {
	for _, args := range [][]string{{"--password", "canary-test"}, {"--server", "http://example.invalid", "health"}, {"--media", "m", "--state", "s", "--server", "https://example.invalid", "library", "list"}, {"collections", "delete", "id", "rev"}, {"disk", "list", "../secret"}, {"progress", "set", "key", "-1"}, {"scan", "set", "revision", "null"}, {"bookmarks", "list", "id", "extra"}, {"library", "search", ""}, {"upload", "add", "file", "../x"}} {
		if c, _ := invoke(t, args...); c != 2 {
			t.Errorf("%q: %d", args[0], c)
		}
	}
}
func TestOfflineTerminal(t *testing.T) {
	media := t.TempDir()
	state := filepath.Join(t.TempDir(), "db")
	if err := os.WriteFile(filepath.Join(media, "Cloud.txt"), []byte("Story"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args  []string
		match string
	}{
		{[]string{"library", "search", "cloud"}, "Cloud"},
		{[]string{"collections", "create", "Short books"}, "ok"},
		{[]string{"collections", "list"}, "Short books"},
	} {
		code, s := invoke(t, append([]string{"--media", media, "--state", state}, tc.args...)...)
		if code != 0 || !strings.Contains(s, tc.match) {
			t.Fatal(code, s)
		}
	}
}
