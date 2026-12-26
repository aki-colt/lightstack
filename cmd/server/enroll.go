package main

import (
	"bytes"
	"fmt"
	"io"
	"os"

	"github.com/aki-colt/lightstack/internal/accounts"
)

// Read a single password from a pipe. Never accept passwords on the command line.
func enroll(args []string) int {
	info, err := os.Stdin.Stat()
	if len(args) != 2 || err != nil || info.Mode()&os.ModeCharDevice != 0 {
		fmt.Fprintln(os.Stderr, "usage: server create-account <account> <new-file> (password via stdin)")
		return 2
	}
	raw, err := io.ReadAll(io.LimitReader(os.Stdin, 8193))
	defer clear(raw)
	password := bytes.TrimSuffix(bytes.TrimSuffix(raw, []byte("\n")), []byte("\r"))
	if err != nil || len(raw) > 8192 || bytes.ContainsAny(password, "\r\n") {
		fmt.Fprintln(os.Stderr, "expected one password line")
		return 1
	}
	data, err := accounts.Create(args[0], password)
	if err != nil {
		fmt.Fprintln(os.Stderr, "invalid account or password")
		return 1
	}
	f, err := os.OpenFile(args[1], os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot create private account file")
		return 1
	}
	_, err = f.Write(data)
	if closeErr := f.Close(); err != nil || closeErr != nil {
		os.Remove(args[1])
		fmt.Fprintln(os.Stderr, "could not save account")
		return 1
	}
	return 0
}
