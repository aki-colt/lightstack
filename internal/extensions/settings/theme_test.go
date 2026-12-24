package settings

import "testing"

func TestThemeScope(t *testing.T) {
	for _, key := range []string{"XDG_CONFIG_HOME", "AppData", "HOME"} {
		t.Setenv(key, t.TempDir())
	}
	d := NewDevice("host", "alice")
	if d.Appearance() != "system" || d.SaveAppearance("dark") != nil || d.Appearance() != "dark" || d.Load() != "comfortable" {
		t.Fatal("theme was not persisted independently")
	}
	if NewDevice("host", "bob").Appearance() != "system" || NewDevice("other", "alice").Appearance() != "system" {
		t.Fatal("other profiles changed")
	}
	if d.SaveAppearance("external") == nil || d.Appearance() != "dark" {
		t.Fatal("invalid theme")
	}
	if write(d.key+"-theme", "unknown") != nil || d.Appearance() != "system" {
		t.Fatal("malformed preference")
	}
}
