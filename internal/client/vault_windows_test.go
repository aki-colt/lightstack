package client

import (
	"crypto/rand"
	"os"
	"testing"
)

func TestWindowsDeviceVaultRoundTrip(t *testing.T) {
	if os.Getenv("LIGHTSTACK_TEST_WINDOWS_VAULT") != "1" {
		t.Skip("set LIGHTSTACK_TEST_WINDOWS_VAULT=1 for a disposable Credential Manager entry")
	}
	v := windowsVault("Lightstack/device-test/" + rand.Text())
	defer func() {
		if err := v.save(""); err != nil {
			t.Error("could not remove synthetic entry", err)
		}
	}()
	for _, s := range []string{rand.Text(), rand.Text(), ""} {
		if err := v.save(s); err != nil {
			t.Fatal("synthetic credential write failed", err)
		}
		if got, err := v.load(); err != nil || got != s {
			t.Fatal("synthetic credential mismatch", err)
		}
	}
}
