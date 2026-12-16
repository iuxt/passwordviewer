package main

import (
	"golang.org/x/sys/windows"
)

const statusTimerID = 1

// statusBase is the status text to restore after a transient "Copied" flash.
var statusBase string

// onCommand dispatches WM_COMMAND: button clicks, IsDialogMessage's Enter (IDOK),
// and accelerator commands.
func onCommand(wParam uintptr) {
	switch loword(wParam) {
	case idCopyButton, IDOK:
		onCopy()
	case idClearButton:
		onClear()
	case idTopmostCheck:
		onTopmostToggle()
	case idSelectAll:
		onSelectAll()
	}
}

// onCopy copies the revealed password to the clipboard.
func onCopy() {
	text := getWindowText(hwndPasswordValue)
	if text == "" {
		setStatusFlash("Nothing to copy")
		return
	}
	if err := copyToClipboard(text); err != nil {
		setStatusFlash("Copy failed: " + err.Error())
		return
	}
	selectAllIn(hwndPasswordValue)
	setStatusFlash("Copied to clipboard ✓")
}

// onClear wipes the result fields.
func onClear() {
	setWindowText(hwndPasswordValue, "")
	setWindowText(hwndControlValue, "")
	setStatus("Cleared")
}

func onTopmostToggle() {
	ret, _, _ := procSendMessageW.Call(uintptr(hwndTopmostCheck), uintptr(BM_GETCHECK), 0, 0)
	setTopmost(ret == BST_CHECKED)
}

func setTopmost(on bool) {
	hwndAfter := hwndNotopmost
	if on {
		hwndAfter = hwndTopmost
	}
	procSetWindowPos.Call(uintptr(hwndMain), hwndAfter, 0, 0, 0, 0,
		uintptr(SWP_NOMOVE|SWP_NOSIZE|SWP_NOACTIVATE))
}

// onSelectAll selects all text in the value field that has focus (password by default).
func onSelectAll() {
	target := hwndPasswordValue
	focus, _, _ := procGetFocus.Call()
	if windows.HWND(focus) == hwndControlValue {
		target = hwndControlValue
	}
	procSetFocus.Call(uintptr(target))
	selectAllIn(target)
}

func selectAllIn(hwnd windows.HWND) {
	procSendMessageW.Call(uintptr(hwnd), uintptr(EM_SETSEL), 0, ^uintptr(0))
}

// setStatus sets the persistent status text (also used after a flash ends).
func setStatus(text string) {
	statusBase = text
	procKillTimer.Call(uintptr(hwndMain), uintptr(statusTimerID))
	setWindowText(hwndStatusValue, text)
}

// setStatusFlash shows a transient status text, then reverts to the base status.
func setStatusFlash(text string) {
	setWindowText(hwndStatusValue, text)
	procSetTimer.Call(uintptr(hwndMain), uintptr(statusTimerID), 1800, 0)
}

func onStatusTimer() {
	procKillTimer.Call(uintptr(hwndMain), uintptr(statusTimerID))
	setWindowText(hwndStatusValue, statusBase)
}
