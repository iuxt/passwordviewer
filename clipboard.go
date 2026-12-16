package main

import (
	"errors"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

// copyToClipboard places text on the clipboard as CF_UNICODETEXT.
func copyToClipboard(text string) error {
	u16, err := windows.UTF16FromString(text)
	if err != nil {
		return err
	}
	size := uintptr(len(u16) * 2) // UTF16FromString appends the terminating NUL

	hMem, _, _ := procGlobalAlloc.Call(uintptr(GMEM_MOVEABLE), size)
	if hMem == 0 {
		return errors.New("GlobalAlloc failed")
	}
	p, _, _ := procGlobalLock.Call(hMem)
	if p == 0 {
		procGlobalFree.Call(hMem)
		return errors.New("GlobalLock failed")
	}
	// p is an HGLOBAL pointer returned by GlobalLock; vet's unsafeptr check cannot
	// see that through LazyProc.Call, so this is the one accepted uintptr→Pointer hop.
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(p)), len(u16)), u16)
	runtime.KeepAlive(u16)
	procGlobalUnlock.Call(hMem)

	ret, _, _ := procOpenClipboard.Call(uintptr(hwndMain))
	if ret == 0 {
		procGlobalFree.Call(hMem)
		return errors.New("clipboard is in use by another application")
	}
	defer procCloseClipboard.Call()
	procEmptyClipboard.Call()

	r, _, _ := procSetClipboardData.Call(uintptr(CF_UNICODETEXT), hMem)
	if r == 0 {
		procGlobalFree.Call(hMem)
		return errors.New("SetClipboardData failed")
	}
	return nil // the system now owns hMem
}
