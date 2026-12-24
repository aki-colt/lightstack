package app

import (
	"fmt"
	"os"

	"golang.org/x/sys/windows"
)

func directoryID(f *os.File, info os.FileInfo) (string, error) {
	var st windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(windows.Handle(f.Fd()), &st); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x-%x-%x", st.VolumeSerialNumber, st.FileIndexHigh, st.FileIndexLow), nil
}
