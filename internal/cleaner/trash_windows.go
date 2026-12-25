//go:build windows

package cleaner

import (
	"errors"
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/avik-root/SmartTrash/internal/platform"
)

// recycleBin sends items to the Windows Recycle Bin through the shell, so
// they can be restored from Explorer.
type recycleBin struct{}

func newTrasher(platform.Info) Trasher { return recycleBin{} }

func (recycleBin) Name() string { return "Recycle Bin" }

var (
	shell32          = windows.NewLazySystemDLL("shell32.dll")
	procSHFileOpW    = shell32.NewProc("SHFileOperationW")
	errRestoreManual = errors.New("restore it from the Recycle Bin in Explorer")
)

type shFileOpStruct struct {
	hwnd                  uintptr
	wFunc                 uint32
	pFrom                 *uint16
	pTo                   *uint16
	fFlags                uint16
	fAnyOperationsAborted int32
	hNameMappings         uintptr
	lpszProgressTitle     *uint16
}

const (
	foDelete           = 0x0003
	fofSilent          = 0x0004
	fofNoConfirmation  = 0x0010
	fofAllowUndo       = 0x0040
	fofNoErrorUI       = 0x0400
	fofWantNukeWarning = 0x4000
)

func (recycleBin) Trash(path string) (string, error) {
	from, err := windows.UTF16FromString(path)
	if err != nil {
		return "", err
	}
	from = append(from, 0) // double-NUL terminated list
	op := shFileOpStruct{
		wFunc: foDelete,
		pFrom: &from[0],
		// WANTNUKEWARNING: if an item is too big for the Recycle Bin, Windows
		// asks before deleting it permanently instead of doing it silently.
		fFlags: fofAllowUndo | fofNoConfirmation | fofSilent | fofNoErrorUI | fofWantNukeWarning,
	}
	r, _, _ := procSHFileOpW.Call(uintptr(unsafe.Pointer(&op)))
	if r != 0 {
		return "", fmt.Errorf("Recycle Bin operation failed (code 0x%x)", r)
	}
	if op.fAnyOperationsAborted != 0 {
		return "", errors.New("cancelled")
	}
	return "Recycle Bin", nil
}

func (recycleBin) Restore(string, string) error { return errRestoreManual }

func (recycleBin) Owns(string) bool { return false }

func purgeTrashInfo(string) {}
