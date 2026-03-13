package main

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

func wndProc(hwnd windows.HWND, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case WM_CREATE:
		hwndMain = hwnd // Set before creating children — WM_CREATE fires during CreateWindowExW
		hInstance, _, _ := procGetModuleHandleW.Call(0)
		createChildControls(windows.Handle(hInstance))
		initCursors()
		return 0

	case WM_LBUTTONDOWN:
		if isCrosshairHit(lParam) {
			onCrosshairMouseDown()
			return 0
		}

	case WM_MOUSEMOVE:
		onMouseMove()
		if dragging {
			return 0
		}

	case WM_LBUTTONUP:
		if dragging {
			onMouseUp()
			return 0
		}

	case WM_SETCURSOR:
		if dragging {
			procSetCursor.Call(crosshairCur)
			return 1
		}

	case WM_APP_EXTRACT_DONE:
		onExtractDone()
		return 0

	case WM_DESTROY:
		procPostQuitMessage.Call(0)
		return 0
	}

	ret, _, _ := procDefWindowProcW.Call(uintptr(hwnd), uintptr(msg), wParam, lParam)
	return ret
}

func main() {
	hInstance, _, _ := procGetModuleHandleW.Call(0)

	if err := registerWindowClass(windows.Handle(hInstance)); err != nil {
		windows.MessageBox(0, windows.StringToUTF16Ptr("Failed to register window class"), windows.StringToUTF16Ptr("Error"), 0)
		return
	}

	hwnd, err := createMainWindow(windows.Handle(hInstance))
	if err != nil || hwnd == 0 {
		windows.MessageBox(0, windows.StringToUTF16Ptr("Failed to create window"), windows.StringToUTF16Ptr("Error"), 0)
		return
	}

	procShowWindow.Call(uintptr(hwnd), 1)
	procUpdateWindow.Call(uintptr(hwnd))

	var msg MSG
	for {
		ret, _, _ := procGetMessageW.Call(
			uintptr(unsafe.Pointer(&msg)),
			0, 0, 0,
		)
		if ret == 0 || int32(ret) == -1 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
}
