package main

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// Drag state
var (
	dragging       bool
	lastTargetHwnd windows.HWND
	crosshairCur   uintptr
	arrowCur       uintptr
)

func initCursors() {
	crosshairCur, _, _ = procLoadCursorW.Call(0, uintptr(IDC_CROSS))
	arrowCur, _, _ = procLoadCursorW.Call(0, uintptr(IDC_ARROW))
}

func onCrosshairMouseDown() {
	dragging = true
	lastTargetHwnd = 0
	procSetCapture.Call(uintptr(hwndMain))
	procSetCursor.Call(crosshairCur)
}

func onMouseMove() {
	if !dragging {
		return
	}

	var pt POINT
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))

	// WindowFromPoint takes POINT by value — on x64, pack into single uintptr
	packed := uintptr(uint32(pt.X)) | (uintptr(uint32(pt.Y)) << 32)
	targetHwnd, _, _ := procWindowFromPoint.Call(packed)
	target := windows.HWND(targetHwnd)

	// Skip self-targeting
	if isOwnWindow(target) {
		if lastTargetHwnd != 0 {
			removeHighlight(lastTargetHwnd)
			lastTargetHwnd = 0
		}
		return
	}

	if target != lastTargetHwnd {
		if lastTargetHwnd != 0 {
			removeHighlight(lastTargetHwnd)
		}
		if target != 0 {
			drawHighlight(target)
		}
		lastTargetHwnd = target
	}
}

func onMouseUp() {
	if !dragging {
		return
	}

	dragging = false
	procReleaseCapture.Call()
	procSetCursor.Call(arrowCur)

	target := lastTargetHwnd
	if lastTargetHwnd != 0 {
		removeHighlight(lastTargetHwnd)
		lastTargetHwnd = 0
	}

	if target != 0 && !isOwnWindow(target) {
		extractAndDisplay(target)
	}
}

func isOwnWindow(hwnd windows.HWND) bool {
	if hwnd == hwndMain {
		return true
	}
	ret, _, _ := procIsChild.Call(uintptr(hwndMain), uintptr(hwnd))
	return ret != 0
}

func drawHighlight(hwnd windows.HWND) {
	var rect RECT
	procGetWindowRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&rect)))

	dc, _, _ := procGetWindowDC.Call(uintptr(hwnd))
	if dc == 0 {
		return
	}
	defer procReleaseDC.Call(uintptr(hwnd), dc)

	pen, _, _ := procCreatePen.Call(uintptr(PS_SOLID), 3, uintptr(rgb(255, 0, 0)))
	if pen == 0 {
		return
	}
	defer procDeleteObject.Call(pen)

	oldPen, _, _ := procSelectObject.Call(dc, pen)
	defer procSelectObject.Call(dc, oldPen)

	brush, _, _ := procGetStockObject.Call(uintptr(NULL_BRUSH))
	oldBrush, _, _ := procSelectObject.Call(dc, brush)
	defer procSelectObject.Call(dc, oldBrush)

	w := rect.Right - rect.Left
	h := rect.Bottom - rect.Top
	procRectangle.Call(dc, 0, 0, uintptr(w), uintptr(h))
}

func removeHighlight(hwnd windows.HWND) {
	// Invalidate client area + force non-client repaint (RDW_FRAME) to remove highlight fully
	const RDW_INVALIDATE = 0x0001
	const RDW_FRAME = 0x0400
	const RDW_ALLCHILDREN = 0x0080
	procRedrawWindow.Call(uintptr(hwnd), 0, 0, uintptr(RDW_INVALIDATE|RDW_FRAME|RDW_ALLCHILDREN))
}

func isCrosshairHit(lParam uintptr) bool {
	x := loword(lParam)
	y := hiword(lParam)
	pt := POINT{X: x, Y: y}
	child, _, _ := procChildWindowFromPoint.Call(uintptr(hwndMain), uintptr(*(*int64)(unsafe.Pointer(&pt))))
	return windows.HWND(child) == hwndCrosshair
}
