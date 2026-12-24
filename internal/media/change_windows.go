package media

import (
	"encoding/binary"
	"os"

	"golang.org/x/sys/windows"
)

func changeTime(f *os.File, _ os.FileInfo) int64 {
	// FILE_BASIC_INFO contains four 64-bit times followed by file attributes.
	var info [40]byte
	if windows.GetFileInformationByHandleEx(windows.Handle(f.Fd()), windows.FileBasicInfo, &info[0], uint32(len(info))) != nil {
		return 0
	}
	return int64(binary.LittleEndian.Uint64(info[24:32]))
}
