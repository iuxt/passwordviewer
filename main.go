package main

import (
	"runtime"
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

	case WM_COMMAND:
		onCommand(wParam)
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
		// Crosshair cursor while hovering the crosshair control (child statics
		// forward WM_SETCURSOR to their parent) and while dragging.
		if dragging || windows.HWND(wParam) == hwndCrosshair {
			procSetCursor.Call(crosshairCur)
			return 1
		}

	case WM_CTLCOLORSTATIC:
		// Secondary text (hint, instruction, status) renders in gray on the window background
		if ctl := windows.HWND(lParam); ctl == hwndStatusValue || ctl == hwndHint || ctl == hwndInstruction {
			procSetTextColor.Call(wParam, uintptr(rgb(0x59, 0x59, 0x59)))
			procSetBkMode.Call(wParam, uintptr(TRANSPARENT))
			brush, _, _ := procGetSysColorBrush.Call(uintptr(COLOR_BTNFACE + 1))
			return brush
		}

	case WM_TIMER:
		if wParam == statusTimerID {
			onStatusTimer()
			return 0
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
	// Win32 message queues are per thread, and this is the thread that creates the
	// window — so the message pump must stay on it. GetMessageW blocks, and the
	// scheduler retakes its P while blocked; on return the goroutine can land on a
	// different thread, whose queue holds none of our messages. The pump then waits
	// forever on an empty queue and Windows ghosts the window as "Not Responding".
	runtime.LockOSThread()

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

	createAccelerators()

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
		// Accelerators (Ctrl+A), then dialog navigation (Tab focus traversal, Enter → copy)
		if hAccel != 0 {
			accel, _, _ := procTranslateAcceleratorW.Call(uintptr(hwnd), hAccel, uintptr(unsafe.Pointer(&msg)))
			if accel != 0 {
				continue
			}
		}
		dialog, _, _ := procIsDialogMessageW.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&msg)))
		if dialog != 0 {
			continue
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
}
