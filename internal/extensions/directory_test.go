package extensions

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func assertExtensionDirectoryRejected(t *testing.T, dir string) {
	t.Helper()
	if err := CheckDirectory(dir); err == nil {
		t.Error("startup accepted an unsafe package path")
	}
	if _, err := ValidateDirectory(dir); err == nil {
		t.Error("validator accepted an unsafe package path")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	h := New()
	err := h.Watch(ctx, dir, time.Second, nil)
	if err == nil || errors.Is(err, context.DeadlineExceeded) || h.Theme() != nil {
		t.Error("watcher accepted an unsafe package path")
	}
}

func TestExtensionDirectoryRejectsDotDot(t *testing.T) {
	dir := extensionDirectory(t, map[string][]byte{"theme.json": themeExample})
	if err := os.Mkdir(filepath.Join(dir, "child"), 0700); err != nil {
		t.Fatal(err)
	}
	// Do not call filepath.Join on ".." or the test input will already be clean.
	for _, raw := range []string{"/child/..", "/child/../.", "/child/..//"} {
		assertExtensionDirectoryRejected(t, dir+filepath.FromSlash(raw))
	}
	t.Chdir(filepath.Join(dir, "child"))
	assertExtensionDirectoryRejected(t, "..")
}

func TestExtensionDirectoryRejectsParentLinks(t *testing.T) {
	dir := extensionDirectory(t, map[string][]byte{"theme.json": themeExample})
	target := extensionDirectory(t, map[string][]byte{"theme.json": themeExample})
	stage := filepath.Join(target, "stage")
	if err := os.Mkdir(stage, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stage, "theme.json"), themeExample, 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "alias")
	if err := os.Symlink(target, link); err != nil {
		t.Skip(err)
	}
	for _, path := range []string{link, filepath.Join(link, "stage"), link + filepath.FromSlash("/stage/.."), link + filepath.FromSlash("/..")} {
		assertExtensionDirectoryRejected(t, path)
	}
	t.Chdir(dir)
	assertExtensionDirectoryRejected(t, filepath.FromSlash("./alias/stage"))
}

func TestExtensionDirectoryAcceptsNestedFolders(t *testing.T) {
	dir := extensionDirectory(t, map[string][]byte{"theme.json": themeExample})
	parent := filepath.Dir(dir)
	t.Chdir(parent)
	for _, path := range []string{dir, filepath.Base(dir), "./" + filepath.Base(dir) + "/./"} {
		if _, err := ValidateDirectory(path); err != nil {
			t.Errorf("%s: %v", path, err)
		}
	}
}
