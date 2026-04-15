//go:build windows

package core

import (
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	advapi32 = syscall.NewLazyDLL("advapi32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")

	// user32 procs
	procRegisterClassExW    = user32.NewProc("RegisterClassExW")
	procCreateWindowExW     = user32.NewProc("CreateWindowExW")
	procShowWindow          = user32.NewProc("ShowWindow")
	procUpdateWindow        = user32.NewProc("UpdateWindow")
	procGetMessageW         = user32.NewProc("GetMessageW")
	procTranslateMessage    = user32.NewProc("TranslateMessage")
	procDispatchMessageW    = user32.NewProc("DispatchMessageW")
	procDefWindowProcW      = user32.NewProc("DefWindowProcW")
	procPostQuitMessage     = user32.NewProc("PostQuitMessage")
	procSendMessageW        = user32.NewProc("SendMessageW")
	procMessageBoxW         = user32.NewProc("MessageBoxW")
	procGetWindowTextW      = user32.NewProc("GetWindowTextW")
	procGetWindowTextLengthW = user32.NewProc("GetWindowTextLengthW")
	procDestroyWindow       = user32.NewProc("DestroyWindow")
	procSetFocus            = user32.NewProc("SetFocus")
	procLoadCursorW         = user32.NewProc("LoadCursorW")
	procGetSystemMetrics    = user32.NewProc("GetSystemMetrics")
	procSetProcessDPIAware  = user32.NewProc("SetProcessDPIAware")
	procIsDialogMessageW    = user32.NewProc("IsDialogMessageW")
	procAdjustWindowRectEx  = user32.NewProc("AdjustWindowRectEx")

	// kernel32 procs
	procGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
	procLocalFree        = kernel32.NewProc("LocalFree")

	// gdi32 procs
	procCreateFontW  = gdi32.NewProc("CreateFontW")
	procDeleteObject = gdi32.NewProc("DeleteObject")

	// advapi32 procs - registry
	procRegCreateKeyExW = advapi32.NewProc("RegCreateKeyExW")
	procRegSetValueExW  = advapi32.NewProc("RegSetValueExW")
	procRegDeleteKeyW   = advapi32.NewProc("RegDeleteKeyW")
	procRegCloseKey     = advapi32.NewProc("RegCloseKey")

	// advapi32 procs - ACL / security
	procGetNamedSecurityInfoW = advapi32.NewProc("GetNamedSecurityInfoW")
	procSetNamedSecurityInfoW = advapi32.NewProc("SetNamedSecurityInfoW")
	procSetEntriesInAclW      = advapi32.NewProc("SetEntriesInAclW")
)

// ─── Window message constants ────────────────────────────────────────────────
const (
	WM_CREATE  = 0x0001
	WM_DESTROY = 0x0002
	WM_CLOSE   = 0x0010
	WM_SETFONT = 0x0030
	WM_COMMAND = 0x0111

	BN_CLICKED = 0

	ES_PASSWORD    = 0x0020
	ES_AUTOHSCROLL = 0x0080

	WS_OVERLAPPED  = 0x00000000
	WS_CAPTION     = 0x00C00000
	WS_SYSMENU     = 0x00080000
	WS_MINIMIZEBOX = 0x00020000
	WS_VISIBLE     = 0x10000000
	WS_CHILD       = 0x40000000
	WS_TABSTOP     = 0x00010000
	WS_GROUP       = 0x00020000
	WS_BORDER      = 0x00800000

	WS_EX_CLIENTEDGE = 0x00000200

	CS_HREDRAW = 0x0002
	CS_VREDRAW = 0x0001

	SW_SHOW = 5

	IDC_ARROW = 32512

	SM_CXSCREEN = 0
	SM_CYSCREEN = 1

	BS_PUSHBUTTON    = 0x00000000
	BS_DEFPUSHBUTTON = 0x00000001

	SS_LEFT = 0x00000000

	MB_OK              = 0x00000000
	MB_OKCANCEL        = 0x00000001
	MB_ICONERROR       = 0x00000010
	MB_ICONINFORMATION = 0x00000040
	MB_ICONWARNING     = 0x00000030
	IDOK               = 1
	IDCANCEL           = 2

	EM_SETPASSWORDCHAR = 0x00CC

	COLOR_BTNFACE = 15
)

// ─── Registry constants ─────────────────────────────────────────────────────
const (
	HKEY_CURRENT_USER       uintptr = 0x80000001
	KEY_ALL_ACCESS          uint32  = 0xF003F
	REG_SZ                  uint32  = 1
	REG_OPTION_NON_VOLATILE uint32  = 0
	ERROR_SUCCESS           uint32  = 0
	ERROR_FILE_NOT_FOUND    uint32  = 2
)

// ─── Security / ACL constants ───────────────────────────────────────────────
const (
	SE_FILE_OBJECT            = 1
	DACL_SECURITY_INFORMATION = 0x00000004

	// ACCESS_MODE enum
	DENY_ACCESS   = 3
	REVOKE_ACCESS = 4

	GENERIC_ALL = 0x10000000

	OBJECT_INHERIT_ACE    = 0x1
	CONTAINER_INHERIT_ACE = 0x2

	TRUSTEE_IS_NAME = 0
	TRUSTEE_IS_USER = 1
	NO_MULTIPLE_TRUSTEE = 0
)

// ─── Win32 structures ───────────────────────────────────────────────────────

type WNDCLASSEXW struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type MSG struct {
	Hwnd    uintptr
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

type TRUSTEE_W struct {
	MultipleTrusteeOperation uint32
	MultipleTrustee          *TRUSTEE_W
	TrusteeForm             uint32
	TrusteeType             uint32
	TrusteeName             *uint16
}

type EXPLICIT_ACCESS_W struct {
	AccessPermissions uint32
	AccessMode        uint32
	Inheritance       uint32
	Trustee           TRUSTEE_W
}

// ─── Helper functions ───────────────────────────────────────────────────────

// utf16Ptr converts a Go string to a *uint16 (null-terminated UTF-16).
func utf16Ptr(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

// getWindowText reads the text content from a Win32 control.
func getWindowText(hwnd uintptr) string {
	if hwnd == 0 {
		return ""
	}
	length, _, _ := procGetWindowTextLengthW.Call(hwnd)
	if length == 0 {
		return ""
	}
	buf := make([]uint16, length+1)
	procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), length+1)
	return syscall.UTF16ToString(buf)
}

// messageBox is a thin wrapper around the Win32 MessageBoxW.
func messageBox(hwnd uintptr, text, caption string, flags uint32) int {
	ret, _, _ := procMessageBoxW.Call(
		hwnd,
		uintptr(unsafe.Pointer(utf16Ptr(text))),
		uintptr(unsafe.Pointer(utf16Ptr(caption))),
		uintptr(flags),
	)
	return int(ret)
}

// createFont creates a "Segoe UI" font at the given size (logical units).
func createFont(size int) uintptr {
	fontName := utf16Ptr("Segoe UI")
	hFont, _, _ := procCreateFontW.Call(
		uintptr(-size), // negative = character-height (em-height)
		0, 0, 0,
		400, // FW_NORMAL
		0, 0, 0,
		1, // DEFAULT_CHARSET
		0, 0,
		5, // CLEARTYPE_QUALITY
		0,
		uintptr(unsafe.Pointer(fontName)),
	)
	return hFont
}

// adjustWindowSize calculates the total window size (including title bar,
// borders, etc.) needed to get the desired client-area dimensions.
func adjustWindowSize(clientW, clientH int, style, exStyle uintptr) (int, int) {
	r := RECT{0, 0, int32(clientW), int32(clientH)}
	procAdjustWindowRectEx.Call(
		uintptr(unsafe.Pointer(&r)),
		style,
		0, // no menu
		exStyle,
	)
	return int(r.Right - r.Left), int(r.Bottom - r.Top)
}

// SetDPIAware marks the process as DPI-aware so the UI isn't blurry.
func SetDPIAware() {
	procSetProcessDPIAware.Call()
}
