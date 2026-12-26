package main

import (
	"bytes"
	"os"
	"os/exec"
	"testing"
)

func TestStorageFlags(t *testing.T) {
	exe, _ := os.Executable()
	c := exec.CommandContext(t.Context(), exe, "-h")
	c.Env = []string{"LIGHTSTACK_CLI_TEST=1"}
	result, _ := c.CombinedOutput()
	for _, s := range []string{"-watch-tree", "-storage-tree", "-watch-storage"} {
		if !bytes.Contains(result, []byte(s)) {
			t.Error("missing", s)
		}
	}
}
