package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/aki-colt/lightstack/internal/accounts"
)

func TestCreateAccountCLI(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "private.json")
	run := func(input string, success bool) {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), exe, "create-account", "reader", file)
		cmd.Env = []string{"LIGHTSTACK_CLI_TEST=1", "SystemRoot=" + os.Getenv("SystemRoot")}
		cmd.Stdin = bytes.NewBufferString(input)
		output, err := cmd.CombinedOutput()
		if (err == nil) != success || success && len(output) > 0 || bytes.Contains(output, []byte("sample")) {
			t.Fatal("unexpected enrollment result")
		}
	}
	run("\n", false)
	run("sample\nextra", false)
	run("sample\r\n", true)
	run("other", false)
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	set, err := accounts.Parse(data)
	if err != nil || bytes.Contains(data, []byte(`"sample"`)) || !set["reader"].Verify("sample") {
		t.Fatal("invalid protected record")
	}
}

func TestAccountStartup(t *testing.T) {
	for _, tc := range []struct{ config, want string }{
		{`{"reader":"x"}`, "set -media"},
		{`{"reader":"山"}`, "set -media"},
		{`{"reader":""}`, "invalid account configuration"},
		{`{"":"x"}`, "invalid account configuration"},
		{`{"reader":"x","guest":""}`, "invalid account configuration"},
		{`{"reader":{"version":99}}`, "invalid account configuration"},
	} {
		exe, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		c := exec.CommandContext(t.Context(), exe)
		c.Env = []string{"LIGHTSTACK_CLI_TEST=1", "SystemRoot=" + os.Getenv("SystemRoot"), "LIGHTSTACK_ACCOUNTS=" + tc.config}
		b, err := c.CombinedOutput()
		if err == nil || !bytes.Contains(b, []byte(tc.want)) || bytes.Contains(b, []byte(tc.config)) {
			t.Errorf("unexpected startup result, expected %s", tc.want)
		}
	}
}
