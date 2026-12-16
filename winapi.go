package main

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// Window messages
const (
	WM_CREATE         = 0x0001
	WM_DESTROY        = 0x0002
	WM_PAINT          = 0x000F
	WM_SETCURSOR      = 0x0020
	WM_GETTEXT        = 0x000D
	WM_GETTEXTLENGTH  = 0x000E
	WM_LBUTTONDOWN    = 0x0201
	WM_MOUSEMOVE      = 0x0200
	WM_LBUTTONUP      = 0x0202
	WM_SETFONT        = 0x0030
	WM_COMMAND        = 0x0111
	WM_TIMER          = 0x0113
	WM_CTLCOLORSTATIC = 0x0138

	EM_GETPASSWORDCHAR = 0x00D2
	EM_SETPASSWORDCHAR = 0x00CC
	EM_SETSEL          = 0x00B1
	BM_GETCHECK        = 0x00F0
	BM_SETCHECK        = 0x00F1
	BST_CHECKED        = 1

	// WM_COMMAND from IsDialogMessage when Enter is pressed
	IDOK = 1
)

// Window styles
const (
	WS_OVERLAPPEDWINDOW = 0x00CF0000
	WS_VISIBLE          = 0x10000000
	WS_CHILD            = 0x40000000
	WS_THICKFRAME       = 0x00040000
	WS_MAXIMIZEBOX      = 0x00010000
	WS_CAPTION          = 0x00C00000
	WS_SYSMENU          = 0x00080000
	WS_MINIMIZEBOX      = 0x00020000

	SS_LEFT   = 0x00000000
	SS_CENTER = 0x00000001
	SS_RIGHT  = 0x00000002
	SS_NOTIFY = 0x00000100
	SS_SUNKEN = 0x00001000

	WS_TABSTOP = 0x00010000

	ES_AUTOHSCROLL = 0x0080
	ES_READONLY    = 0x0800
	ES_NOHIDESEL   = 0x0100

	BS_PUSHBUTTON   = 0x00000000
	BS_AUTOCHECKBOX = 0x00000003
)

// SetWindowPos
const (
	hwndTopmost    = ^uintptr(0) // HWND_TOPMOST (-1)
	hwndNotopmost  = ^uintptr(1) // HWND_NOTOPMOST (-2)
	SWP_NOSIZE     = 0x0001
	SWP_NOMOVE     = 0x0002
	SWP_NOACTIVATE = 0x0010
)

// Clipboard / global memory
const (
	GMEM_MOVEABLE  = 0x0002
	CF_UNICODETEXT = 13
)

// Keyboard accelerators
const (
	FVIRTKEY = 0x01
	FCONTROL = 0x08
)

// Fonts
const (
	FW_NORMAL           = 400
	FW_BOLD             = 700
	DEFAULT_CHARSET     = 1
	OUT_DEFAULT_PRECIS  = 0
	CLIP_DEFAULT_PRECIS = 0
	CLEARTYPE_QUALITY   = 5
	TRANSPARENT         = 1
)

// Class styles
const (
	CS_HREDRAW = 0x0002
	CS_VREDRAW = 0x0001
)

// Cursors
const (
	IDC_ARROW = 32512
	IDC_CROSS = 32515
)

// GDI constants
const (
	PS_SOLID   = 0
	NULL_BRUSH = 5
	R2_NOT     = 6
)

// Other
const (
	CW_USEDEFAULT = 0x80000000
	COLOR_WINDOW  = 5
	COLOR_BTNFACE = 15
)

// Process access rights
const (
	PROCESS_VM_READ           = 0x0010
	PROCESS_VM_WRITE          = 0x0020
	PROCESS_VM_OPERATION      = 0x0008
	PROCESS_CREATE_THREAD     = 0x0002
	PROCESS_QUERY_INFORMATION = 0x0400
)

// Memory allocation constants
const (
	MEM_COMMIT             = 0x1000
	MEM_RESERVE            = 0x2000
	MEM_RELEASE            = 0x8000
	PAGE_READWRITE         = 0x04
	PAGE_EXECUTE_READWRITE = 0x40
)

// Edit control
const (
	EM_GETLINE  = 0x00C4
	ES_PASSWORD = 0x0020
	GWL_STYLE   = -16
	// GWL_STYLE as an uintptr (Get/SetWindowLongPtrW take a signed int32 index)
	gwlStyle = ^uintptr(0xF)
)

// Custom messages
const (
	WM_APP              = 0x8000
	WM_APP_EXTRACT_DONE = WM_APP + 1
)

// DLL references
var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")

	// user32 procs
	procRegisterClassExW     = user32.NewProc("RegisterClassExW")
	procCreateWindowExW      = user32.NewProc("CreateWindowExW")
	procDefWindowProcW       = user32.NewProc("DefWindowProcW")
	procGetMessageW          = user32.NewProc("GetMessageW")
	procTranslateMessage     = user32.NewProc("TranslateMessage")
	procDispatchMessageW     = user32.NewProc("DispatchMessageW")
	procPostQuitMessage      = user32.NewProc("PostQuitMessage")
	procSendMessageW         = user32.NewProc("SendMessageW")
	procSetCapture           = user32.NewProc("SetCapture")
	procReleaseCapture       = user32.NewProc("ReleaseCapture")
	procWindowFromPoint      = user32.NewProc("WindowFromPoint")
	procGetWindowRect        = user32.NewProc("GetWindowRect")
	procGetClassNameW        = user32.NewProc("GetClassNameW")
	procLoadCursorW          = user32.NewProc("LoadCursorW")
	procSetCursor            = user32.NewProc("SetCursor")
	procSetWindowTextW       = user32.NewProc("SetWindowTextW")
	procGetCursorPos         = user32.NewProc("GetCursorPos")
	procInvalidateRect       = user32.NewProc("InvalidateRect")
	procRedrawWindow         = user32.NewProc("RedrawWindow")
	procChildWindowFromPoint = user32.NewProc("ChildWindowFromPoint")
	procGetWindowDC          = user32.NewProc("GetWindowDC")
	procReleaseDC            = user32.NewProc("ReleaseDC")
	procShowWindow           = user32.NewProc("ShowWindow")
	procUpdateWindow         = user32.NewProc("UpdateWindow")
	procIsChild              = user32.NewProc("IsChild")
	procGetWindowLongPtrW    = user32.NewProc("GetWindowLongPtrW")
	procSetWindowLongPtrW    = user32.NewProc("SetWindowLongPtrW")

	// kernel32 procs
	procGetModuleHandleW         = kernel32.NewProc("GetModuleHandleW")
	procGetModuleHandleA         = kernel32.NewProc("GetModuleHandleA")
	procGetProcAddress           = kernel32.NewProc("GetProcAddress")
	procOpenProcess              = kernel32.NewProc("OpenProcess")
	procCloseHandle              = kernel32.NewProc("CloseHandle")
	procReadProcessMemory        = kernel32.NewProc("ReadProcessMemory")
	procWriteProcessMemory       = kernel32.NewProc("WriteProcessMemory")
	procVirtualAllocEx           = kernel32.NewProc("VirtualAllocEx")
	procVirtualFreeEx            = kernel32.NewProc("VirtualFreeEx")
	procCreateRemoteThread       = kernel32.NewProc("CreateRemoteThread")
	procWaitForSingleObject      = kernel32.NewProc("WaitForSingleObject")
	procIsWow64Process           = kernel32.NewProc("IsWow64Process")
	procCreateToolhelp32Snapshot = kernel32.NewProc("CreateToolhelp32Snapshot")
	procModule32FirstW           = kernel32.NewProc("Module32FirstW")
	procModule32NextW            = kernel32.NewProc("Module32NextW")

	// user32 (additional)
	procGetWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")
	procPostMessageW             = user32.NewProc("PostMessageW")
	procOpenClipboard            = user32.NewProc("OpenClipboard")
	procCloseClipboard           = user32.NewProc("CloseClipboard")
	procEmptyClipboard           = user32.NewProc("EmptyClipboard")
	procSetClipboardData         = user32.NewProc("SetClipboardData")
	procSetTimer                 = user32.NewProc("SetTimer")
	procKillTimer                = user32.NewProc("KillTimer")
	procSetWindowPos             = user32.NewProc("SetWindowPos")
	procSetFocus                 = user32.NewProc("SetFocus")
	procGetFocus                 = user32.NewProc("GetFocus")
	procGetSysColorBrush         = user32.NewProc("GetSysColorBrush")
	procCreateAcceleratorTableW  = user32.NewProc("CreateAcceleratorTableW")
	procTranslateAcceleratorW    = user32.NewProc("TranslateAcceleratorW")
	procIsDialogMessageW         = user32.NewProc("IsDialogMessageW")

	// kernel32 (clipboard memory)
	procGlobalAlloc  = kernel32.NewProc("GlobalAlloc")
	procGlobalLock   = kernel32.NewProc("GlobalLock")
	procGlobalUnlock = kernel32.NewProc("GlobalUnlock")
	procGlobalFree   = kernel32.NewProc("GlobalFree")

	// gdi32 procs
	procCreatePen      = gdi32.NewProc("CreatePen")
	procSelectObject   = gdi32.NewProc("SelectObject")
	procDeleteObject   = gdi32.NewProc("DeleteObject")
	procRectangle      = gdi32.NewProc("Rectangle")
	procGetStockObject = gdi32.NewProc("GetStockObject")
	procSetROP2        = gdi32.NewProc("SetROP2")
	procCreateFontW    = gdi32.NewProc("CreateFontW")
	procSetTextColor   = gdi32.NewProc("SetTextColor")
	procSetBkMode      = gdi32.NewProc("SetBkMode")
)

// Struct types
type WNDCLASSEX struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     windows.Handle
	HIcon         windows.Handle
	HCursor       windows.Handle
	HbrBackground windows.Handle
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       windows.Handle
}

type MSG struct {
	HWnd    windows.HWND
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      POINT
}

type POINT struct {
	X, Y int32
}

type RECT struct {
	Left, Top, Right, Bottom int32
}

// ACCEL is one entry of a keyboard accelerator table.
type ACCEL struct {
	FVirt byte
	Key   byte
	Cmd   uint16
}

// Helper: RGB color value
func rgb(r, g, b byte) uint32 {
	return uint32(r) | uint32(g)<<8 | uint32(b)<<16
}

// Helper: LOWORD from uintptr
func loword(l uintptr) int32 {
	return int32(int16(l & 0xFFFF))
}

// Helper: HIWORD from uintptr
func hiword(l uintptr) int32 {
	return int32(int16((l >> 16) & 0xFFFF))
}

// Helper: MAKEINTRESOURCE
func makeIntResource(id uintptr) *uint16 {
	return (*uint16)(unsafe.Pointer(id))
}
