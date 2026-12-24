package client

import (
	"context"
	"errors"
	"runtime"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	manager          = windows.NewLazySystemDLL("advapi32.dll")
	readCredential   = manager.NewProc("CredReadW")
	writeCredential  = manager.NewProc("CredWriteW")
	deleteCredential = manager.NewProc("CredDeleteW")
	freeCredential   = manager.NewProc("CredFree")
)

const (
	genericCredential   = 1
	persistLocalMachine = 2
	maxBlob             = 2560
)

// Layout of WinCred's CREDENTIALW. A generic credential with local-machine
// persistence belongs to the current Windows user and does not roam.
type credential struct {
	flags, kind     uint32
	target, comment *uint16
	lastWritten     windows.Filetime
	size            uint32
	blob            *byte
	persist, count  uint32
	attributes      uintptr
	alias, user     *uint16
}

type windowsVault string

func (r *Remote) EnableDeviceStorage() { r.vault = windowsVault(r.target) }

func (v windowsVault) load() (string, error) {
	name, err := windows.UTF16PtrFromString(string(v))
	if err != nil {
		return "", err
	}
	var result *credential
	ok, _, err := readCredential.Call(uintptr(unsafe.Pointer(name)), genericCredential, 0, uintptr(unsafe.Pointer(&result)))
	if ok == 0 {
		if errors.Is(err, windows.ERROR_NOT_FOUND) {
			return "", nil
		}
		return "", err
	}
	defer freeCredential.Call(uintptr(unsafe.Pointer(result)))
	if result == nil || result.blob == nil || result.size == 0 || result.size > maxBlob {
		return "", errors.New("invalid device credential")
	}
	b := unsafe.Slice(result.blob, result.size)
	defer clear(b)
	return string(b), nil
}

func (v windowsVault) save(value string) error {
	target, err := windows.UTF16PtrFromString(string(v))
	if err != nil {
		return err
	}
	if value == "" {
		ok, _, err := deleteCredential.Call(uintptr(unsafe.Pointer(target)), genericCredential, 0)
		if ok == 0 && !errors.Is(err, windows.ERROR_NOT_FOUND) {
			return err
		}
		return nil
	}
	if len(value) > maxBlob {
		return errors.New("invalid device credential")
	}
	b := []byte(value)
	defer clear(b)
	c := credential{target: target, kind: genericCredential, persist: persistLocalMachine, blob: &b[0], size: uint32(len(b))}
	ok, _, err := writeCredential.Call(uintptr(unsafe.Pointer(&c)), 0)
	runtime.KeepAlive(c)
	if ok == 0 {
		return err
	}
	return nil
}

func deviceLock(ctx context.Context, target string) (func(), error) {
	name, err := windows.UTF16PtrFromString("Local\\Lightstack-" + strings.TrimPrefix(target, "Lightstack/device/v1/"))
	if err != nil {
		return nil, ErrStale
	}
	h, err := windows.CreateMutex(nil, false, name)
	if err != nil && !errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		return nil, ErrStale
	}
	runtime.LockOSThread()
	for ctx.Err() == nil {
		status, err := windows.WaitForSingleObject(h, 100)
		if err != nil {
			break
		}
		if status == windows.WAIT_OBJECT_0 || status == windows.WAIT_ABANDONED {
			return func() { windows.ReleaseMutex(h); windows.CloseHandle(h); runtime.UnlockOSThread() }, nil
		}
	}
	windows.CloseHandle(h)
	runtime.UnlockOSThread()
	return nil, ErrStale
}
