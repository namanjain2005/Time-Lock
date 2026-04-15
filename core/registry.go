//go:build windows

package core

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

// ─── Low-level registry helpers ──────────────────────────────────────────────

func regCreateKey(hKey uintptr, subKey string) (uintptr, error) {
	subKeyW, _ := syscall.UTF16PtrFromString(subKey)
	var result uintptr
	var disposition uint32

	ret, _, _ := procRegCreateKeyExW.Call(
		hKey,
		uintptr(unsafe.Pointer(subKeyW)),
		0, // reserved
		0, // class
		uintptr(REG_OPTION_NON_VOLATILE),
		uintptr(KEY_ALL_ACCESS),
		0, // security attributes
		uintptr(unsafe.Pointer(&result)),
		uintptr(unsafe.Pointer(&disposition)),
	)
	if uint32(ret) != ERROR_SUCCESS {
		return 0, fmt.Errorf("RegCreateKeyExW failed: error %d", ret)
	}
	return result, nil
}

func regSetStringValue(hKey uintptr, valueName, value string) error {
	valueNameW, _ := syscall.UTF16PtrFromString(valueName)
	valueW, _ := syscall.UTF16FromString(value)

	ret, _, _ := procRegSetValueExW.Call(
		hKey,
		uintptr(unsafe.Pointer(valueNameW)),
		0, // reserved
		uintptr(REG_SZ),
		uintptr(unsafe.Pointer(&valueW[0])),
		uintptr(len(valueW)*2), // byte length including null terminator
	)
	if uint32(ret) != ERROR_SUCCESS {
		return fmt.Errorf("RegSetValueExW failed: error %d", ret)
	}
	return nil
}

func regDeleteKey(hKey uintptr, subKey string) error {
	subKeyW, _ := syscall.UTF16PtrFromString(subKey)
	ret, _, _ := procRegDeleteKeyW.Call(
		hKey,
		uintptr(unsafe.Pointer(subKeyW)),
	)
	code := uint32(ret)
	if code != ERROR_SUCCESS && code != ERROR_FILE_NOT_FOUND {
		return fmt.Errorf("RegDeleteKeyW failed: error %d", ret)
	}
	return nil
}

func regCloseKey(hKey uintptr) {
	procRegCloseKey.Call(hKey)
}

// ─── Public registry operations ──────────────────────────────────────────────

// RegisterContextMenu adds the right-click menu option "Time-Lock" for folders.
func RegisterContextMenu() error {
	exePath, err := os.Executable()
	if err != nil {
		return err
	}

	// HKCU\Software\Classes\Directory\shell\TimeLock
	key, err := regCreateKey(HKEY_CURRENT_USER, `Software\Classes\Directory\shell\TimeLock`)
	if err != nil {
		return fmt.Errorf("failed to create registry key: %v", err)
	}
	defer regCloseKey(key)

	if err := regSetStringValue(key, "", "Time-Lock"); err != nil {
		return err
	}
	if err := regSetStringValue(key, "Icon", exePath); err != nil {
		return err
	}

	// ..\TimeLock\command
	cmdKey, err := regCreateKey(HKEY_CURRENT_USER, `Software\Classes\Directory\shell\TimeLock\command`)
	if err != nil {
		return fmt.Errorf("failed to create command key: %v", err)
	}
	defer regCloseKey(cmdKey)

	// Command when right-clicked: pass the folder path as the argument
	command := fmt.Sprintf(`"%s" "%%1"`, exePath)
	return regSetStringValue(cmdKey, "", command)
}

// UnregisterContextMenu removes the right-click menu option.
func UnregisterContextMenu() error {
	// Delete child key first, then parent
	if err := regDeleteKey(HKEY_CURRENT_USER, `Software\Classes\Directory\shell\TimeLock\command`); err != nil {
		return err
	}
	return regDeleteKey(HKEY_CURRENT_USER, `Software\Classes\Directory\shell\TimeLock`)
}

// RegisterStartup adds the application to Windows Startup so the watcher
// can resume on reboot.
func RegisterStartup() error {
	exePath, err := os.Executable()
	if err != nil {
		return err
	}

	key, err := regCreateKey(HKEY_CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`)
	if err != nil {
		return err
	}
	defer regCloseKey(key)

	// Start silently with --daemon
	command := fmt.Sprintf(`"%s" --daemon`, exePath)
	return regSetStringValue(key, "TimeLockApp", command)
}
