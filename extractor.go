package main

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Async extraction result storage
var (
	pendingResult extractOutcome
	extracting    bool
)

// extractOutcome is produced on the worker goroutine and applied on the UI thread.
type extractOutcome struct {
	password string // bare password text — the only thing that ends up on the clipboard
	control  string
	status   string
}

func extractAndDisplay(hwnd windows.HWND) {
	if extracting {
		return // don't queue multiple extractions
	}
	extracting = true
	setWindowText(hwndPasswordValue, "")
	setWindowText(hwndControlValue, "")
	setStatus("Reading…")

	// Run extraction in goroutine to avoid blocking the UI thread
	go func() {
		targetClass := getClassName(hwnd)
		isPassword := isPasswordField(hwnd)

		var text, method string
		if isPassword {
			text, method = getPasswordFieldText(hwnd)
		} else {
			text, method = getWindowText(hwnd), "via WM_GETTEXT (plain text control)"
		}

		control := fmt.Sprintf("%s  0x%08X", targetClass, uint32(hwnd))
		if isPassword {
			control += "  ·  password field"
		}
		status := method
		if text == "" {
			status = "(empty)  " + method
		}

		pendingResult = extractOutcome{password: text, control: control, status: status}

		// Notify UI thread to update controls
		procPostMessageW.Call(uintptr(hwndMain), uintptr(WM_APP_EXTRACT_DONE), 0, 0)
	}()
}

// onExtractDone is called on the UI thread when extraction completes.
func onExtractDone() {
	r := pendingResult
	setWindowText(hwndPasswordValue, r.password)
	setWindowText(hwndControlValue, r.control)
	setStatus(r.status)
	// Pre-select the password so Ctrl+C / Enter copies it without clicking first
	selectAllIn(hwndPasswordValue)
	extracting = false
}

// getPasswordFieldText tries multiple approaches to read password text.
// Returns the text and a status string describing the method (or the failure chain).
func getPasswordFieldText(hwnd windows.HWND) (string, string) {
	var dbg string

	// Approach 1: Shellcode injection (32/64-bit aware)
	text, err := readRemoteEditText(hwnd)
	if err == nil && text != "" {
		return text, "via shellcode injection"
	}
	if err != nil {
		dbg += "1.Inject:" + err.Error() + " | "
	} else {
		dbg += "1.Inject:empty | "
	}

	// Approach 2: EM_GETLINE (might bypass password protection)
	if text = getEditLine(hwnd); text != "" {
		return text, "via EM_GETLINE"
	}
	dbg += "2.EM_GETLINE:empty | "

	// Approach 3: Remove ES_PASSWORD style, read, restore
	if text = readViaStyleRemoval(hwnd); text != "" {
		return text, "via ES_PASSWORD style removal"
	}
	dbg += "3.StyleRemoval:empty | "

	// Approach 4: EM_SETPASSWORDCHAR(0) then WM_GETTEXT
	pwChar, _, _ := procSendMessageW.Call(uintptr(hwnd), uintptr(EM_GETPASSWORDCHAR), 0, 0)
	procSendMessageW.Call(uintptr(hwnd), uintptr(EM_SETPASSWORDCHAR), 0, 0)
	text = getWindowText(hwnd)
	procSendMessageW.Call(uintptr(hwnd), uintptr(EM_SETPASSWORDCHAR), pwChar, 0)
	procInvalidateRect.Call(uintptr(hwnd), 0, 1)
	if text != "" {
		return text, "via EM_SETPASSWORDCHAR reset"
	}
	dbg += "4.SetPwdChar:empty"

	return "", dbg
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
	style, _, _ := procGetWindowLongPtrW.Call(uintptr(hwnd), gwlStyle)
	if style == 0 {
		return ""
	}

	if style&ES_PASSWORD == 0 {
		return "" // not a password style, skip
	}

	// Remove ES_PASSWORD
	newStyle := style &^ ES_PASSWORD
	procSetWindowLongPtrW.Call(uintptr(hwnd), gwlStyle, newStyle)

	// Also clear password char
	pwChar, _, _ := procSendMessageW.Call(uintptr(hwnd), uintptr(EM_GETPASSWORDCHAR), 0, 0)
	procSendMessageW.Call(uintptr(hwnd), uintptr(EM_SETPASSWORDCHAR), 0, 0)

	// Now read
	text := getWindowText(hwnd)

	// Restore everything
	procSetWindowLongPtrW.Call(uintptr(hwnd), gwlStyle, style)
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
