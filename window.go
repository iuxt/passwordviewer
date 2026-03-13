package main

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	windowWidth  = 600
	windowHeight = 250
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
	hwndControlLabel  windows.HWND
	hwndControlValue  windows.HWND
	hwndDebugLabel    windows.HWND
	hwndDebugValue    windows.HWND
)

// Child control IDs
const (
	idCrosshair     = 101
	idInstruction   = 102
	idPasswordLabel = 103
	idPasswordValue = 104
	idControlLabel  = 105
	idControlValue  = 106
)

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

func createChildControls(hInstance windows.Handle) {
	staticClass, _ := windows.UTF16PtrFromString("STATIC")

	// Crosshair area — static without SS_NOTIFY so mouse events pass through to parent
	crosshairText, _ := windows.UTF16PtrFromString("+")
	hwndCrosshair = createStatic(staticClass, crosshairText,
		SS_CENTER|SS_SUNKEN|WS_VISIBLE|WS_CHILD,
		10, 10, 40, 30, idCrosshair, hInstance)

	// Instruction label
	instrText, _ := windows.UTF16PtrFromString("Drag the crosshair to a password field")
	hwndInstruction = createStatic(staticClass, instrText,
		SS_LEFT|WS_VISIBLE|WS_CHILD,
		60, 15, 280, 20, idInstruction, hInstance)

	// Password label
	pwdLabelText, _ := windows.UTF16PtrFromString("Password:")
	hwndPasswordLabel = createStatic(staticClass, pwdLabelText,
		SS_LEFT|WS_VISIBLE|WS_CHILD,
		10, 60, 70, 20, idPasswordLabel, hInstance)

	// Password value
	pwdValueText, _ := windows.UTF16PtrFromString("")
	hwndPasswordValue = createStatic(staticClass, pwdValueText,
		SS_LEFT|WS_VISIBLE|WS_CHILD,
		85, 60, 500, 20, idPasswordValue, hInstance)

	// Control label
	ctrlLabelText, _ := windows.UTF16PtrFromString("Control:")
	hwndControlLabel = createStatic(staticClass, ctrlLabelText,
		SS_LEFT|WS_VISIBLE|WS_CHILD,
		10, 90, 70, 20, idControlLabel, hInstance)

	// Control value
	ctrlValueText, _ := windows.UTF16PtrFromString("")
	hwndControlValue = createStatic(staticClass, ctrlValueText,
		SS_LEFT|WS_VISIBLE|WS_CHILD,
		85, 90, 500, 20, idControlValue, hInstance)

	// Debug label
	dbgLabelText, _ := windows.UTF16PtrFromString("Debug:")
	hwndDebugLabel = createStatic(staticClass, dbgLabelText,
		SS_LEFT|WS_VISIBLE|WS_CHILD,
		10, 120, 70, 20, 107, hInstance)

	// Debug value (multi-line area)
	dbgValueText, _ := windows.UTF16PtrFromString("")
	hwndDebugValue = createStatic(staticClass, dbgValueText,
		SS_LEFT|WS_VISIBLE|WS_CHILD,
		85, 120, 500, 80, 108, hInstance)
}

func createStatic(class, text *uint16, style uintptr, x, y, w, h int, id int, hInstance windows.Handle) windows.HWND {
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

func setWindowText(hwnd windows.HWND, text string) {
	textPtr, _ := windows.UTF16PtrFromString(text)
	procSetWindowTextW.Call(uintptr(hwnd), uintptr(unsafe.Pointer(textPtr)))
}
