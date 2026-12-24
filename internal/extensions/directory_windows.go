package extensions

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

func extensionPath(dir string) (string, []string, error) {
	invalid := errors.New("use a local Windows volume without mapped drives, device paths or ambiguous names")
	vol := filepath.VolumeName(dir)
	if vol != "" && (len(vol) != 2 || !filepath.IsAbs(dir)) {
		return "", nil, invalid
	}
	for part := range strings.SplitSeq(filepath.ToSlash(dir[len(vol):]), "/") {
		if part != "" && part != "." && (strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") || !filepath.IsLocal(part)) {
			return "", nil, invalid
		}
	}
	path, err := filepath.Abs(dir)
	if err != nil {
		return "", nil, invalid
	}
	vol = filepath.VolumeName(path)
	if len(vol) != 2 || vol[1] != ':' {
		return "", nil, invalid
	}
	// Classify the drive root before opening any directory on the volume.
	anchor := vol + "\\"
	drive, err := windows.UTF16PtrFromString(anchor)
	if err != nil || !localVolume(windows.GetDriveType(drive)) {
		return "", nil, invalid
	}
	return anchor, strings.FieldsFunc(path[len(vol):], func(r rune) bool { return r == '\\' }), nil
}

func localVolume(kind uint32) bool {
	switch kind {
	case windows.DRIVE_FIXED, windows.DRIVE_REMOVABLE, windows.DRIVE_RAMDISK, windows.DRIVE_CDROM:
		return true
	default:
		return false
	}
}

// Directory traversal requires only attribute access on each ancestor.
// Hold every handle without delete sharing until the final root is open,
// so a checked directory cannot be replaced with a junction during descent.
func openExtensionTree(anchor string, parts []string) (*os.Root, error) {
	path := anchor
	for _, part := range parts {
		path = filepath.Join(path, part)
		ptr, err := windows.UTF16PtrFromString(path)
		if err != nil {
			return nil, errors.New("invalid extension directory name")
		}
		h, err := windows.CreateFile(ptr, 0, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING,
			windows.FILE_FLAG_OPEN_REPARSE_POINT|windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
		if err != nil {
			return nil, errors.New("cannot inspect extension directory component")
		}
		defer windows.CloseHandle(h)
		var info windows.ByHandleFileInformation
		if windows.GetFileInformationByHandle(h, &info) != nil || info.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY == 0 || info.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
			return nil, errors.New("expected an extension directory without symlinks or junctions in its path")
		}
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return nil, errors.New("cannot open extension directory")
	}
	return root, nil
}
