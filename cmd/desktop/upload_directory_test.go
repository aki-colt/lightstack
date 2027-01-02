//go:build !js

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestUploadDirectoryMedia(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "Album")
	for _, d := range []string{"Season", ".hidden", "Part"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0700); err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range []string{"cover.JPG", "Season/episode.mp4", "skip.tmp", "Part/skip.txt", "skip.partial.mp4", ".hidden/test.mp3", "../outside.txt"} {
		if err := os.WriteFile(filepath.Join(dir, file), []byte("fixture"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(parent, filepath.Join(dir, "link")); err != nil {
		t.Log(err)
	}
	files, err := directoryMedia(dir)
	if err != nil || len(files) != 2 {
		t.Fatal(err, len(files))
	}
	paths := map[string]bool{}
	for _, f := range files {
		paths[f.relative+"/"+f.name] = true
	}
	if !paths["Album/Season/episode.mp4"] || !paths["Album/cover.JPG"] {
		t.Fatal(paths)
	}
	for i := 0; i < 515; i++ {
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("%d.txt", i)), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	files, err = directoryMedia(dir)
	if err != nil || len(files) != 513 {
		t.Fatal(err, len(files))
	}
}
