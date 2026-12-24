package extensions

import (
	"testing"

	"golang.org/x/sys/windows"
)

func TestExtensionDirectoryMapping(t *testing.T) {
	for _, kind := range []uint32{windows.DRIVE_UNKNOWN, windows.DRIVE_NO_ROOT_DIR, windows.DRIVE_REMOTE} {
		if localVolume(kind) {
			t.Errorf("accepted drive type %d", kind)
		}
	}
	if !localVolume(windows.DRIVE_FIXED) {
		t.Fatal("fixed drive rejected")
	}
	for _, dir := range []string{`C:stage`, `C:..\stage`, `C:\stage\.. \package`, `C:\stage.\package`, `\\?\C:\stage`, `//example.invalid/share/stage`, `\\example.invalid\share\stage`} {
		if _, _, err := extensionPath(dir); err == nil {
			t.Errorf("unexpected path accepted: %s", dir)
		}
	}
}
