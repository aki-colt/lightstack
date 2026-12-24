package paths

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPrivatePaths(t *testing.T) {
	dir := t.TempDir()
	media := filepath.Join(dir, "media")
	if err := os.Mkdir(media, 0700); err != nil {
		t.Fatal(err)
	}
	inside := filepath.Join(media, "key.txt")
	outside := filepath.Join(dir, "media-private.txt")
	for _, name := range []string{inside, outside} {
		if err := os.WriteFile(name, []byte("sample"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Private(media, inside); err == nil {
		t.Fatal("accepted private file under media")
	}
	if _, err := Private(media, outside); err != nil {
		t.Fatal(err)
	}
	if _, err := State(media, filepath.Join(dir, "new.db")); err != nil {
		t.Fatal(err)
	}
	if _, err := State(media, filepath.Join(media, "new.db")); err == nil {
		t.Fatal("accepted new file under media")
	}
	if _, err := Private(media, filepath.Join(dir, "missing")); err == nil {
		t.Fatal("accepted missing TLS file")
	}
	t.Run("symlinks", func(t *testing.T) {
		link := filepath.Join(dir, "linked")
		if err := os.Symlink(media, link); err != nil {
			t.Skip(err)
		}
		if _, err := Private(media, filepath.Join(link, "key.txt")); err == nil {
			t.Fatal("accepted private file under linked media")
		}
		if _, err := State(media, filepath.Join(link, "new.db")); err == nil {
			t.Fatal("accepted new state under linked media")
		}
	})
}
