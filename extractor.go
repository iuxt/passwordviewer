package main

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Async extraction result storage
var (
	extractResult     string
	extractControlInfo string
	extracting        bool
)

func extractAndDisplay(hwnd windows.HWND) {
	if extracting {
		return // don't queue multiple extractions
	}
	extracting = true
	setWindowText(hwndPasswordValue, "Reading...")
	setWindowText(hwndDebugValue, "")

	// Run extraction in goroutine to avoid blocking the UI thread
	go func() {
		targetClass := getClassName(hwnd)
		isPassword := isPasswordField(hwnd)

		var text string
		if isPassword {
			text = getPasswordFieldText(hwnd)
		} else {
			text = getWindowText(hwnd)
		}

		displayText := text
		if displayText == "" {
			displayText = "(empty)"
		}
		if isPassword {
			displayText = text + "  [PASSWORD]"
		}

		extractResult = displayText
		extractControlInfo = fmt.Sprintf("%s (0x%08X)", targetClass, uint32(hwnd))

		// Notify UI thread to update labels
		procPostMessageW.Call(uintptr(hwndMain), uintptr(WM_APP_EXTRACT_DONE), 0, 0)
	}()
}

// onExtractDone is called on the UI thread when extraction completes.
func onExtractDone() {
	setWindowText(hwndPasswordValue, extractResult)
	setWindowText(hwndControlValue, extractControlInfo)
	extracting = false
}

// getPasswordFieldText tries multiple approaches to read password text.
func getPasswordFieldText(hwnd windows.HWND) string {
	var dbg string

	// Approach 1: Shellcode injection (32/64-bit aware)
	text, err := readRemoteEditText(hwnd)
	if err == nil && text != "" {
		setWindowText(hwndDebugValue, "OK via injection")
		return text
	}
	if err != nil {
		dbg += "1.Inject:" + err.Error() + " | "
	}

	// Approach 2: EM_GETLINE (might bypass password protection)
	text = getEditLine(hwnd)
	if text != "" {
		setWindowText(hwndDebugValue, "OK via EM_GETLINE")
		return text
	}
	dbg += "2.EM_GETLINE:empty | "

	// Approach 3: Remove ES_PASSWORD style, read, restore
	text = readViaStyleRemoval(hwnd)
	if text != "" {
		setWindowText(hwndDebugValue, "OK via StyleRemoval")
		return text
	}
	dbg += "3.StyleRemoval:empty | "

	// Approach 4: EM_SETPASSWORDCHAR(0) then WM_GETTEXT
	pwChar, _, _ := procSendMessageW.Call(uintptr(hwnd), uintptr(EM_GETPASSWORDCHAR), 0, 0)
	procSendMessageW.Call(uintptr(hwnd), uintptr(EM_SETPASSWORDCHAR), 0, 0)
	text = getWindowText(hwnd)
	procSendMessageW.Call(uintptr(hwnd), uintptr(EM_SETPASSWORDCHAR), pwChar, 0)
	procInvalidateRect.Call(uintptr(hwnd), 0, 1)
	if text != "" {
		setWindowText(hwndDebugValue, "OK via SetPwdChar")
		return text
	}
	dbg += "4.SetPwdChar:empty"

	setWindowText(hwndDebugValue, dbg)
	return ""
}

// getEditLine uses EM_GETLINE to read line 0 from an edit control.
func getEditLine(hwnd windows.HWND) string {
	// Buffer: first WORD = buffer size, then the text
	buf := make([]uint16, 1024)
	buf[0] = 1024 // set buffer size in first WORD
	ret, _, _ := procSendMessageW.Call(
		uintptr(hwnd),
		uintptr(EM_GETLINE),
		0, // line 0
		uintptr(unsafe.Pointer(&buf[0])),
	)
	if ret == 0 {
		return ""
	}
	return windows.UTF16ToString(buf[:ret])
}

// readViaStyleRemoval removes ES_PASSWORD style, reads text, restores style.
func readViaStyleRemoval(hwnd windows.HWND) string {
	// Get current style
	style, _, _ := procGetWindowLongPtrW.Call(uintptr(hwnd), uintptr(0xFFFFFFF0))
	if style == 0 {
		return ""
	}

	if style&ES_PASSWORD == 0 {
		return "" // not a password style, skip
	}

	// Remove ES_PASSWORD
	newStyle := style &^ ES_PASSWORD
	procSetWindowLongPtrW.Call(uintptr(hwnd), uintptr(0xFFFFFFF0), newStyle)

	// Also clear password char
	pwChar, _, _ := procSendMessageW.Call(uintptr(hwnd), uintptr(EM_GETPASSWORDCHAR), 0, 0)
	procSendMessageW.Call(uintptr(hwnd), uintptr(EM_SETPASSWORDCHAR), 0, 0)

	// Now read
	text := getWindowText(hwnd)

	// Restore everything
	procSetWindowLongPtrW.Call(uintptr(hwnd), uintptr(0xFFFFFFF0), style)
	procSendMessageW.Call(uintptr(hwnd), uintptr(EM_SETPASSWORDCHAR), pwChar, 0)
	procInvalidateRect.Call(uintptr(hwnd), 0, 1)

	return text
}

func getClassName(hwnd windows.HWND) string {
	buf := make([]uint16, 256)
	ret, _, _ := procGetClassNameW.Call(
		uintptr(hwnd),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
	)
	if ret == 0 {
		return "(unknown)"
	}
	return windows.UTF16ToString(buf[:ret])
}

func isPasswordField(hwnd windows.HWND) bool {
	ret, _, _ := procSendMessageW.Call(
		uintptr(hwnd),
		uintptr(EM_GETPASSWORDCHAR),
		0, 0,
	)
	return ret != 0
}

func getWindowText(hwnd windows.HWND) string {
	length, _, _ := procSendMessageW.Call(
		uintptr(hwnd),
		uintptr(WM_GETTEXTLENGTH),
		0, 0,
	)
	if length == 0 {
		return ""
	}

	bufSize := length + 1
	buf := make([]uint16, bufSize)
	procSendMessageW.Call(
		uintptr(hwnd),
		uintptr(WM_GETTEXT),
		bufSize,
		uintptr(unsafe.Pointer(&buf[0])),
	)
	return windows.UTF16ToString(buf)
}
