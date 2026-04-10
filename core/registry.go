package core

import (
	"fmt"
	"os"

	"golang.org/x/sys/windows/registry"
)

// RegisterContextMenu adds the right-click menu option "Time-Lock" for folders
func RegisterContextMenu() error {
	exePath, err := os.Executable()
	if err != nil {
		return err
	}

	// Registry Path: HKEY_CURRENT_USER\Software\Classes\Directory\shell\TimeLock
	key, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Classes\Directory\shell\TimeLock`, registry.ALL_ACCESS)
	if err != nil {
		return fmt.Errorf("failed to create registry key: %v", err)
	}
	defer key.Close()

	key.SetStringValue("", "Time-Lock")
	key.SetStringValue("Icon", exePath)

	cmdKey, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Classes\Directory\shell\TimeLock\command`, registry.ALL_ACCESS)
	if err != nil {
		return fmt.Errorf("failed to create command key: %v", err)
	}
	defer cmdKey.Close()

	// Command when right clicked
	// Pass the folder path as the argument
	command := fmt.Sprintf(`"%s" "%%1"`, exePath)
	return cmdKey.SetStringValue("", command)
}

// UnregisterContextMenu removes the right-click menu option
func UnregisterContextMenu() error {
	err := registry.DeleteKey(registry.CURRENT_USER, `Software\Classes\Directory\shell\TimeLock\command`)
	if err != nil && err != registry.ErrNotExist {
		return err
	}
	err = registry.DeleteKey(registry.CURRENT_USER, `Software\Classes\Directory\shell\TimeLock`)
	if err != nil && err != registry.ErrNotExist {
		return err
	}
	return nil
}

// RegisterStartup adds the application to Windows Startup so the watcher can resume on reboot
func RegisterStartup() error {
	exePath, err := os.Executable()
	if err != nil {
		return err
	}

	key, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.ALL_ACCESS)
	if err != nil {
		return err
	}
	defer key.Close()

	// Add --daemon flag to start silently
	command := fmt.Sprintf(`"%s" --daemon`, exePath)
	return key.SetStringValue("TimeLockApp", command)
}
