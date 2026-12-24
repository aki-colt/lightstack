package settings

import (
	"encoding/json/v2"
	"runtime"
	"testing"
)

func TestDeviceDensity(t *testing.T) {
	if runtime.GOOS != "js" {
		t.Setenv("XDG_CONFIG_HOME", t.TempDir())
		t.Setenv("AppData", t.TempDir())
		t.Setenv("HOME", t.TempDir())
	}
	d := NewDevice("server-b", "alice")
	if d.Load() != "comfortable" {
		t.Fatal("missing default")
	}
	if err := d.Save("compact"); err != nil {
		t.Fatal(err)
	}
	if d.Save("invalid") == nil || NewDevice("server-b", "alice").Load() != "compact" {
		t.Fatal("bad write or persist")
	}
	if NewDevice("server-b", "bob").Load() != "comfortable" || NewDevice("server-c", "alice").Load() != "comfortable" {
		t.Fatal("device state escaped scope")
	}
}

func TestAccount(t *testing.T) {
	if (Account{Sort: "recent"}).Validate() != nil || (Account{Sort: "compact"}).Validate() == nil {
		t.Fatal("invalid sort contract")
	}
	var account Account
	if json.Unmarshal([]byte(`{"Enabled":true,"Sort":"title","density":"compact"}`), &account, json.RejectUnknownMembers(true)) == nil {
		t.Fatal("device data accepted")
	}
}
