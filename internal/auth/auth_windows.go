package auth

import (
	"context"
	"fmt"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	advapi32       = windows.NewLazySystemDLL("advapi32.dll")
	procLogonUserW = advapi32.NewProc("LogonUserW")
)

const (
	logonInteractive    = 2
	logonNetwork        = 3
	logonProviderDflt   = 0
	errLogonFailure     = syscall.Errno(1326) // ERROR_LOGON_FAILURE: unknown user or bad password
	errAccountRestrict  = syscall.Errno(1327) // ERROR_ACCOUNT_RESTRICTION, e.g. blank passwords
	errLogonTypeDenied  = syscall.Errno(1385) // ERROR_LOGON_TYPE_NOT_GRANTED
	errAccountDisabled  = syscall.Errno(1331)
	errAccountLockedOut = syscall.Errno(1909)
)

func method() string { return "Windows logon" }

func available() error {
	if err := procLogonUserW.Find(); err != nil {
		return ErrUnavailable
	}
	return nil
}

// verify calls LogonUserW for the current account. An interactive logon is
// tried first; if policy does not grant it, a network logon is tried.
// The token is closed straight away: only the answer matters.
func verify(ctx context.Context, domain, name, password string) error {
	u, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return ErrInvalid
	}
	var d *uint16
	if domain != "" {
		if d, err = windows.UTF16PtrFromString(domain); err != nil {
			return ErrInvalid
		}
	}
	pw, err := windows.UTF16FromString(password)
	if err != nil {
		return ErrInvalid
	}
	defer func() {
		for i := range pw {
			pw[i] = 0
		}
	}()
	var last error
	for _, kind := range []uintptr{logonInteractive, logonNetwork} {
		if ctx.Err() != nil {
			return fmt.Errorf("password check timed out")
		}
		var tok windows.Token
		r, _, e := procLogonUserW.Call(uintptr(unsafe.Pointer(u)), uintptr(unsafe.Pointer(d)), uintptr(unsafe.Pointer(&pw[0])),
			kind, logonProviderDflt, uintptr(unsafe.Pointer(&tok)))
		if r != 0 {
			tok.Close()
			return nil
		}
		switch e {
		case errLogonFailure:
			return ErrWrong
		case errLogonTypeDenied:
			last = e
			continue
		case errAccountRestrict:
			return fmt.Errorf("password check refused by account policy (blank passwords cannot be used)")
		case errAccountDisabled:
			return fmt.Errorf("this account is disabled")
		case errAccountLockedOut:
			return fmt.Errorf("this account is locked out by Windows")
		default:
			return fmt.Errorf("password check failed: %v", e)
		}
	}
	return fmt.Errorf("password check failed: %v", last)
}
