package main

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	windowWidth  = 640
	windowHeight = 246
	className    = "PasswordViewerClass"
	windowTitle  = "Password Viewer"
)

// Child control HWNDs
var (
	hwndMain          windows.HWND
	hwndCrosshair     windows.HWND
	hwndInstruction   windows.HWND
	hwndPasswordLabel windows.HWND
	hwndPasswordValue windows.HWND
	hwndCopyButton    windows.HWND
	hwndClearButton   windows.HWND
	hwndControlLabel  windows.HWND
	hwndControlValue  windows.HWND
	hwndStatusValue   windows.HWND
	hwndTopmostCheck  windows.HWND
	hwndHint          windows.HWND

	uiFont        uintptr
	monoFont      uintptr
	crosshairFont uintptr
	hAccel        uintptr
)

// Child control IDs
const (
	idCrosshair     = 101
	idInstruction   = 102
	idPasswordLabel = 103
	idPasswordValue = 104
	idControlLabel  = 105
	idControlValue  = 106
	idCopyButton    = 107
	idClearButton   = 108
	idStatusValue   = 109
	idTopmostCheck  = 110
	idHint          = 111
	idSelectAll     = 1001 // Ctrl+A accelerator command
)

// Keyboard accelerators: Ctrl+A selects all text in the focused value field.
var accelTable = []ACCEL{
	{FVirt: FVIRTKEY | FCONTROL, Key: 'A', Cmd: idSelectAll},
}

func registerWindowClass(hInstance windows.Handle) error {
	classNamePtr, err := windows.UTF16PtrFromString(className)
	if err != nil {
		return err
	}

	cursor, _, _ := procLoadCursorW.Call(0, uintptr(IDC_ARROW))

	wc := WNDCLASSEX{
		CbSize:        uint32(unsafe.Sizeof(WNDCLASSEX{})),
		Style:         CS_HREDRAW | CS_VREDRAW,
		LpfnWndProc:   windows.NewCallback(wndProc),
		HInstance:     hInstance,
		HCursor:       windows.Handle(cursor),
		HbrBackground: windows.Handle(COLOR_BTNFACE + 1),
		LpszClassName: classNamePtr,
	}

	ret, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	if ret == 0 {
		return err
	}
	return nil
}

func createMainWindow(hInstance windows.Handle) (windows.HWND, error) {
	classNamePtr, _ := windows.UTF16PtrFromString(className)
	titlePtr, _ := windows.UTF16PtrFromString(windowTitle)

	// Fixed-size window: caption + sysmenu + minimizebox (no resize, no maximize)
	style := uintptr(WS_CAPTION | WS_SYSMENU | WS_MINIMIZEBOX | WS_VISIBLE)

	ret, _, err := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(classNamePtr)),
		uintptr(unsafe.Pointer(titlePtr)),
		style,
		uintptr(CW_USEDEFAULT), uintptr(CW_USEDEFAULT),
		uintptr(windowWidth), uintptr(windowHeight),
		0, 0,
		uintptr(hInstance),
		0,
	)
	if ret == 0 {
		return 0, err
	}

	hwndMain = windows.HWND(ret)
	return hwndMain, nil
}

// createAccelerators builds the keyboard accelerator table (Ctrl+A → select all).
func createAccelerators() {
	ret, _, _ := procCreateAcceleratorTableW.Call(
		uintptr(unsafe.Pointer(&accelTable[0])),
		uintptr(len(accelTable)),
	)
	hAccel = ret
}

// createFonts builds the fonts used by the controls.
func createFonts() {
	nameUI, _ := windows.UTF16PtrFromString("Segoe UI")
	nameMono, _ := windows.UTF16PtrFromString("Consolas")
	uiFont = createFont(-14, FW_NORMAL, nameUI)
	monoFont = createFont(-17, FW_NORMAL, nameMono)
	crosshairFont = createFont(-24, FW_BOLD, nameUI)
}

func createFont(height int32, weight uint32, face *uint16) uintptr {
	ret, _, _ := procCreateFontW.Call(
		uintptr(uint32(height)), 0, 0, 0, uintptr(weight),
		0, 0, 0,
		uintptr(DEFAULT_CHARSET), uintptr(OUT_DEFAULT_PRECIS), uintptr(CLIP_DEFAULT_PRECIS),
		uintptr(CLEARTYPE_QUALITY), 0,
		uintptr(unsafe.Pointer(face)),
	)
	return ret
}

func createChildControls(hInstance windows.Handle) {
	createFonts()

	staticClass, _ := windows.UTF16PtrFromString("STATIC")
	editClass, _ := windows.UTF16PtrFromString("EDIT")
	buttonClass, _ := windows.UTF16PtrFromString("BUTTON")

	// Crosshair area — static without SS_NOTIFY so mouse events pass through to parent
	crosshairText, _ := windows.UTF16PtrFromString("+")
	hwndCrosshair = createControl(staticClass, crosshairText,
		SS_CENTER|SS_SUNKEN|WS_VISIBLE|WS_CHILD,
		14, 14, 44, 36, idCrosshair, hInstance)

	// Instruction label
	instrText, _ := windows.UTF16PtrFromString("Drag the crosshair onto a password field, then release")
	hwndInstruction = createControl(staticClass, instrText,
		SS_LEFT|WS_VISIBLE|WS_CHILD,
		68, 22, 440, 20, idInstruction, hInstance)

	// Password row: label + read-only edit (selectable / copyable) + buttons
	pwdLabelText, _ := windows.UTF16PtrFromString("Password:")
	hwndPasswordLabel = createControl(staticClass, pwdLabelText,
		SS_RIGHT|WS_VISIBLE|WS_CHILD,
		14, 62, 68, 22, idPasswordLabel, hInstance)

	hwndPasswordValue = createControl(editClass, nil,
		ES_READONLY|ES_AUTOHSCROLL|ES_NOHIDESEL|WS_TABSTOP|WS_VISIBLE|WS_CHILD,
		88, 60, 340, 26, idPasswordValue, hInstance)

	copyText, _ := windows.UTF16PtrFromString("Copy")
	hwndCopyButton = createControl(buttonClass, copyText,
		BS_PUSHBUTTON|WS_TABSTOP|WS_VISIBLE|WS_CHILD,
		438, 59, 82, 26, idCopyButton, hInstance)

	clearText, _ := windows.UTF16PtrFromString("Clear")
	hwndClearButton = createControl(buttonClass, clearText,
		BS_PUSHBUTTON|WS_TABSTOP|WS_VISIBLE|WS_CHILD,
		526, 59, 82, 26, idClearButton, hInstance)

	// Control row: label + read-only edit
	ctrlLabelText, _ := windows.UTF16PtrFromString("Control:")
	hwndControlLabel = createControl(staticClass, ctrlLabelText,
		SS_RIGHT|WS_VISIBLE|WS_CHILD,
		14, 92, 68, 22, idControlLabel, hInstance)

	hwndControlValue = createControl(editClass, nil,
		ES_READONLY|ES_AUTOHSCROLL|ES_NOHIDESEL|WS_TABSTOP|WS_VISIBLE|WS_CHILD,
		88, 90, 520, 26, idControlValue, hInstance)

	// Status / debug info (two lines)
	statusText, _ := windows.UTF16PtrFromString("Ready")
	hwndStatusValue = createControl(staticClass, statusText,
		SS_LEFT|WS_VISIBLE|WS_CHILD,
		88, 126, 520, 40, idStatusValue, hInstance)

	// Bottom row: always-on-top toggle + keyboard hints
	topmostText, _ := windows.UTF16PtrFromString("Always on top")
	hwndTopmostCheck = createControl(buttonClass, topmostText,
		BS_AUTOCHECKBOX|WS_TABSTOP|WS_VISIBLE|WS_CHILD,
		14, 172, 130, 22, idTopmostCheck, hInstance)

	hintText, _ := windows.UTF16PtrFromString("Ctrl+A select all  ·  Ctrl+C copy  ·  Enter copies password")
	hwndHint = createControl(staticClass, hintText,
		SS_RIGHT|WS_VISIBLE|WS_CHILD,
		150, 172, 458, 22, idHint, hInstance)

	// Fonts: UI font everywhere, monospace for the password, large bold crosshair
	for _, h := range []windows.HWND{
		hwndInstruction, hwndPasswordLabel, hwndPasswordValue,
		hwndCopyButton, hwndClearButton,
		hwndControlLabel, hwndControlValue,
		hwndStatusValue, hwndTopmostCheck, hwndHint,
	} {
		setControlFont(h, uiFont)
	}
	setControlFont(hwndPasswordValue, monoFont)
	setControlFont(hwndCrosshair, crosshairFont)

	// Stay above other windows by default so the result is visible right after a drag
	procSendMessageW.Call(uintptr(hwndTopmostCheck), uintptr(BM_SETCHECK), uintptr(BST_CHECKED), 0)
	setTopmost(true)
}

// createControl creates a child window of the main window.
func createControl(class, text *uint16, style uintptr, x, y, w, h int, id int, hInstance windows.Handle) windows.HWND {
	ret, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(class)),
		uintptr(unsafe.Pointer(text)),
		style,
		uintptr(x), uintptr(y), uintptr(w), uintptr(h),
		uintptr(hwndMain),
		uintptr(id),
		uintptr(hInstance),
		0,
	)
	return windows.HWND(ret)
}

func setControlFont(hwnd windows.HWND, font uintptr) {
	if hwnd == 0 || font == 0 {
		return
	}
	procSendMessageW.Call(uintptr(hwnd), uintptr(WM_SETFONT), font, 1)
}

func setWindowText(hwnd windows.HWND, text string) {
	textPtr, _ := windows.UTF16PtrFromString(text)
	procSetWindowTextW.Call(uintptr(hwnd), uintptr(unsafe.Pointer(textPtr)))
}
