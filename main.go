package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	"timelock/core"
)

func hashPassword(password, salt string) string {
	hash := sha256.Sum256([]byte(password + salt))
	return hex.EncodeToString(hash[:])
}

func main() {
	core.SetDPIAware()

	if len(os.Args) > 1 {
		arg := os.Args[1]

		switch {
		case arg == "--daemon":
			core.StartWatcher()
			select {} // block forever

		case arg == "--install":
			err1 := core.RegisterContextMenu()
			err2 := core.RegisterStartup()
			if err1 != nil || err2 != nil {
				core.ShowErrorMsg("Install Error", fmt.Sprintf("Errors: %v, %v", err1, err2))
			} else {
				core.ShowInfoMsg("Success", "Installed context menu and startup successfully.")
			}
			return

		case arg == "--uninstall":
			err := core.UnregisterContextMenu()
			if err != nil {
				core.ShowErrorMsg("Uninstall Error", fmt.Sprintf("Error: %v", err))
			} else {
				core.ShowInfoMsg("Success", "Uninstalled context menu successfully.")
			}
			return

		default:
			// Folder path passed from context menu
			handleFolder(arg)
			return
		}
	}

	// No args → show settings dialog
	showSettingsDialog()
}

func handleFolder(folderPath string) {
	locks, _ := core.LoadLocks()
	normalized := filepath.Clean(folderPath)
	lock, exists := locks[normalized]

	if exists {
		// ── Unlock flow ──────────────────────────────────────────────
		password, ok := core.ShowUnlockDialog(normalized, lock.UnlockTime.Format(time.RFC1123))
		if !ok {
			return
		}

		if hashPassword(password, lock.Salt) == lock.PasswordHash {
			err := core.UnlockFolder(lock.FolderPath)
			if err != nil {
				core.ShowErrorMsg("Error", fmt.Sprintf("Failed to unlock: %v", err))
				return
			}
			core.RemoveLock(lock.FolderPath)
			core.ShowInfoMsg("Success", "Folder unlocked!")
		} else {
			core.ShowErrorMsg("Error", "Incorrect password.")
		}

	} else {
		// ── Lock flow ────────────────────────────────────────────────
		minsStr, password, ok := core.ShowLockDialog(normalized)
		if !ok {
			return
		}

		mins, err := strconv.Atoi(minsStr)
		if err != nil || mins <= 0 {
			core.ShowErrorMsg("Error", "Invalid time threshold.")
			return
		}
		if password == "" {
			core.ShowErrorMsg("Error", "Password cannot be empty.")
			return
		}

		salt := fmt.Sprintf("%d", time.Now().UnixNano())
		pwdHash := hashPassword(password, salt)

		newLock := core.TimeLock{
			FolderPath:   normalized,
			UnlockTime:   time.Now().Add(time.Duration(mins) * time.Minute),
			PasswordHash: pwdHash,
			Salt:         salt,
		}

		err = core.LockFolder(normalized)
		if err != nil {
			core.ShowErrorMsg("Error", fmt.Sprintf("Failed to lock: %v", err))
			return
		}

		core.AddLock(newLock)
		core.ShowInfoMsg("Success", "Folder locked successfully!")

		// Spawn daemon so it watches the new lock immediately
		exePath, _ := os.Executable()
		cmd := exec.Command(exePath, "--daemon")
		cmd.Start()
	}
}

func showSettingsDialog() {
	ok := core.ShowSettingsDialog()
	if ok {
		err1 := core.RegisterContextMenu()
		err2 := core.RegisterStartup()
		if err1 == nil && err2 == nil {
			core.ShowInfoMsg("Success", "Registered context menu and startup successfully.")
		} else {
			core.ShowErrorMsg("Error", fmt.Sprintf("Errors: %v, %v", err1, err2))
		}
	}
}
