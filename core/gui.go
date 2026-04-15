//go:build windows

package core

import (
	"syscall"
	"unsafe"
)

// ─── Control IDs ─────────────────────────────────────────────────────────────
const (
	idBtnOK     = 101
	idBtnCancel = 102
	idEdit1     = 201
	idEdit2     = 202
)

// ─── Dialog state (one dialog at a time) ─────────────────────────────────────
type dialogState struct {
	edit1Hwnd uintptr
	edit2Hwnd uintptr
	result1   string
	result2   string
	confirmed bool
	mainHwnd  uintptr
}

var dlg dialogState
var classRegistered bool
var dialogClassName = utf16Ptr("TimeLockDialogClass")

// ─── Window class & procedure ────────────────────────────────────────────────

func registerDialogClass() {
	if classRegistered {
		return
	}
	hInstance, _, _ := procGetModuleHandleW.Call(0)
	hCursor, _, _ := procLoadCursorW.Call(0, uintptr(IDC_ARROW))

	wc := WNDCLASSEXW{
		CbSize:        uint32(unsafe.Sizeof(WNDCLASSEXW{})),
		Style:         CS_HREDRAW | CS_VREDRAW,
		LpfnWndProc:   syscall.NewCallback(dialogWndProc),
		HInstance:     hInstance,
		HCursor:       hCursor,
		HbrBackground: COLOR_BTNFACE + 1,
		LpszClassName: dialogClassName,
	}

	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	classRegistered = true
}

func dialogWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	switch msg {
	case WM_COMMAND:
		controlID := int(wParam & 0xFFFF)
		notification := int((wParam >> 16) & 0xFFFF)
		if notification == BN_CLICKED {
			switch controlID {
			case idBtnOK:
				if dlg.edit1Hwnd != 0 {
					dlg.result1 = getWindowText(dlg.edit1Hwnd)
				}
				if dlg.edit2Hwnd != 0 {
					dlg.result2 = getWindowText(dlg.edit2Hwnd)
				}
				dlg.confirmed = true
				procDestroyWindow.Call(hwnd)
			case idBtnCancel:
				dlg.confirmed = false
				procDestroyWindow.Call(hwnd)
			}
		}
	case WM_CLOSE:
		dlg.confirmed = false
		procDestroyWindow.Call(hwnd)
	case WM_DESTROY:
		procPostQuitMessage.Call(0)
	default:
		ret, _, _ := procDefWindowProcW.Call(hwnd, msg, wParam, lParam)
		return ret
	}
	return 0
}

// ─── Window / control creation helpers ───────────────────────────────────────

func createDialogWindow(title string, clientW, clientH int) uintptr {
	registerDialogClass()
	hInstance, _, _ := procGetModuleHandleW.Call(0)

	style := uintptr(WS_OVERLAPPED | WS_CAPTION | WS_SYSMENU | WS_MINIMIZEBOX)

	// Convert desired client-area size → total window size
	winW, winH := adjustWindowSize(clientW, clientH, style, 0)

	screenW, _, _ := procGetSystemMetrics.Call(SM_CXSCREEN)
	screenH, _, _ := procGetSystemMetrics.Call(SM_CYSCREEN)
	x := (int(screenW) - winW) / 2
	y := (int(screenH) - winH) / 2

	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(dialogClassName)),
		uintptr(unsafe.Pointer(utf16Ptr(title))),
		style,
		uintptr(x), uintptr(y), uintptr(winW), uintptr(winH),
		0, 0, hInstance, 0,
	)
	return hwnd
}

func createStatic(parent uintptr, text string, x, y, w, h int) uintptr {
	hInstance, _, _ := procGetModuleHandleW.Call(0)
	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(utf16Ptr("STATIC"))),
		uintptr(unsafe.Pointer(utf16Ptr(text))),
		uintptr(WS_CHILD|WS_VISIBLE|SS_LEFT),
		uintptr(x), uintptr(y), uintptr(w), uintptr(h),
		parent, 0, hInstance, 0,
	)
	return hwnd
}

func createEdit(parent uintptr, x, y, w, h int, id int, password bool) uintptr {
	hInstance, _, _ := procGetModuleHandleW.Call(0)
	style := uintptr(WS_CHILD | WS_VISIBLE | WS_TABSTOP | WS_BORDER | ES_AUTOHSCROLL)
	if password {
		style |= ES_PASSWORD
	}

	hwnd, _, _ := procCreateWindowExW.Call(
		uintptr(WS_EX_CLIENTEDGE),
		uintptr(unsafe.Pointer(utf16Ptr("EDIT"))),
		0,
		style,
		uintptr(x), uintptr(y), uintptr(w), uintptr(h),
		parent, uintptr(id), hInstance, 0,
	)
	return hwnd
}

func createButton(parent uintptr, text string, x, y, w, h int, id int, defBtn bool) uintptr {
	hInstance, _, _ := procGetModuleHandleW.Call(0)
	style := uintptr(WS_CHILD | WS_VISIBLE | WS_TABSTOP | BS_PUSHBUTTON)
	if defBtn {
		style = uintptr(WS_CHILD | WS_VISIBLE | WS_TABSTOP | BS_DEFPUSHBUTTON)
	}

	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(utf16Ptr("BUTTON"))),
		uintptr(unsafe.Pointer(utf16Ptr(text))),
		style,
		uintptr(x), uintptr(y), uintptr(w), uintptr(h),
		parent, uintptr(id), hInstance, 0,
	)
	return hwnd
}

func setFont(hwnd, hFont uintptr) {
	procSendMessageW.Call(hwnd, WM_SETFONT, hFont, 1)
}

func runMessageLoop(mainHwnd uintptr) {
	var msg MSG
	for {
		ret, _, _ := procGetMessageW.Call(
			uintptr(unsafe.Pointer(&msg)),
			0, 0, 0,
		)
		if ret == 0 || int32(ret) == -1 {
			break
		}
		// IsDialogMessage enables Tab-key navigation between controls
		yes, _, _ := procIsDialogMessageW.Call(mainHwnd, uintptr(unsafe.Pointer(&msg)))
		if yes == 0 {
			procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
			procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
		}
	}
}

// ─── Public dialog functions ─────────────────────────────────────────────────

// ShowInfoMsg displays an informational MessageBox.
func ShowInfoMsg(title, msg string) {
	messageBox(0, msg, title, MB_OK|MB_ICONINFORMATION)
}

// ShowErrorMsg displays an error MessageBox.
func ShowErrorMsg(title, msg string) {
	messageBox(0, msg, title, MB_OK|MB_ICONERROR)
}

// ShowLockDialog presents a dialog for locking a folder.
// Returns the duration string, password, and whether the user confirmed.
func ShowLockDialog(folderPath string) (string, string, bool) {
	dlg = dialogState{}

	hwnd := createDialogWindow("Time-Lock \u2014 Lock Folder", 470, 320)
	dlg.mainHwnd = hwnd
	hFont := createFont(16)
	hFontTitle := createFont(20)
	defer procDeleteObject.Call(hFont)
	defer procDeleteObject.Call(hFontTitle)

	y := 15

	// Title
	s := createStatic(hwnd, "Lock Folder", 20, y, 420, 28)
	setFont(s, hFontTitle)
	y += 32

	// Folder path
	s = createStatic(hwnd, folderPath, 20, y, 420, 20)
	setFont(s, hFont)
	y += 35

	// Duration
	s = createStatic(hwnd, "Duration (minutes):", 20, y, 220, 20)
	setFont(s, hFont)
	y += 24
	dlg.edit1Hwnd = createEdit(hwnd, 20, y, 410, 28, idEdit1, false)
	setFont(dlg.edit1Hwnd, hFont)
	y += 40

	// Password
	s = createStatic(hwnd, "Master Password:", 20, y, 220, 20)
	setFont(s, hFont)
	y += 24
	dlg.edit2Hwnd = createEdit(hwnd, 20, y, 410, 28, idEdit2, true)
	setFont(dlg.edit2Hwnd, hFont)
	y += 45

	// Buttons
	b := createButton(hwnd, "Lock", 210, y, 100, 35, idBtnOK, true)
	setFont(b, hFont)
	b = createButton(hwnd, "Cancel", 320, y, 100, 35, idBtnCancel, false)
	setFont(b, hFont)

	procShowWindow.Call(hwnd, SW_SHOW)
	procUpdateWindow.Call(hwnd)
	procSetFocus.Call(dlg.edit1Hwnd)

	runMessageLoop(hwnd)
	return dlg.result1, dlg.result2, dlg.confirmed
}

// ShowUnlockDialog presents a dialog for unlocking a folder.
// Returns the password and whether the user confirmed.
func ShowUnlockDialog(folderPath string, unlockTime string) (string, bool) {
	dlg = dialogState{}

	hwnd := createDialogWindow("Time-Lock \u2014 Unlock Folder", 470, 260)
	dlg.mainHwnd = hwnd
	hFont := createFont(16)
	hFontTitle := createFont(20)
	defer procDeleteObject.Call(hFont)
	defer procDeleteObject.Call(hFontTitle)

	y := 15

	s := createStatic(hwnd, "Unlock Folder", 20, y, 420, 28)
	setFont(s, hFontTitle)
	y += 32

	s = createStatic(hwnd, "Locked until: "+unlockTime, 20, y, 420, 20)
	setFont(s, hFont)
	y += 35

	s = createStatic(hwnd, "Override Password:", 20, y, 220, 20)
	setFont(s, hFont)
	y += 24
	dlg.edit1Hwnd = createEdit(hwnd, 20, y, 410, 28, idEdit1, true)
	dlg.edit2Hwnd = 0
	setFont(dlg.edit1Hwnd, hFont)
	y += 45

	b := createButton(hwnd, "Unlock", 210, y, 100, 35, idBtnOK, true)
	setFont(b, hFont)
	b = createButton(hwnd, "Cancel", 320, y, 100, 35, idBtnCancel, false)
	setFont(b, hFont)

	procShowWindow.Call(hwnd, SW_SHOW)
	procUpdateWindow.Call(hwnd)
	procSetFocus.Call(dlg.edit1Hwnd)

	runMessageLoop(hwnd)
	return dlg.result1, dlg.confirmed
}

// ShowSettingsDialog presents the install / settings dialog.
// Returns true when the user clicks "Install".
func ShowSettingsDialog() bool {
	dlg = dialogState{}

	hwnd := createDialogWindow("Time-Lock \u2014 Settings", 420, 190)
	dlg.mainHwnd = hwnd
	hFont := createFont(16)
	hFontTitle := createFont(22)
	defer procDeleteObject.Call(hFont)
	defer procDeleteObject.Call(hFontTitle)

	y := 20

	s := createStatic(hwnd, "Time-Lock Application", 20, y, 370, 30)
	setFont(s, hFontTitle)
	y += 40

	s = createStatic(hwnd, "Install context menu entry and startup task.", 20, y, 370, 20)
	setFont(s, hFont)
	y += 50

	dlg.edit1Hwnd = 0
	dlg.edit2Hwnd = 0

	b := createButton(hwnd, "Install", 150, y, 100, 35, idBtnOK, true)
	setFont(b, hFont)
	b = createButton(hwnd, "Cancel", 260, y, 100, 35, idBtnCancel, false)
	setFont(b, hFont)

	procShowWindow.Call(hwnd, SW_SHOW)
	procUpdateWindow.Call(hwnd)

	runMessageLoop(hwnd)
	return dlg.confirmed
}
