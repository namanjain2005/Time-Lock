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

	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func hashPassword(password, salt string) string {
	hash := sha256.Sum256([]byte(password + salt))
	return hex.EncodeToString(hash[:])
}

func main() {
	if len(os.Args) > 1 {
		arg := os.Args[1]
		if arg == "--daemon" {
			core.StartWatcher()
			select {} // block forever
		} else if arg == "--install" {
			core.RegisterContextMenu()
			core.RegisterStartup()
			fmt.Println("Installed context menu and startup successfully.")
			return
		} else if arg == "--uninstall" {
			core.UnregisterContextMenu()
			fmt.Println("Uninstalled context menu successfully.")
			return
		}

		// Otherwise, it's a folder path from context menu
		folderPath := arg
		handleFolderGui(folderPath)
		return
	}

	// No args -> show some info
	myApp := app.New()
	myWindow := myApp.NewWindow("Time-Lock Settings")

	installBtn := widget.NewButton("Install Context Menu & Startup", func() {
		err1 := core.RegisterContextMenu()
		err2 := core.RegisterStartup()
		if err1 == nil && err2 == nil {
			dialog.ShowInformation("Success", "Registered context menu and startup successfully.", myWindow)
		} else {
			dialog.ShowError(fmt.Errorf("Errors: %v, %v", err1, err2), myWindow)
		}
	})

	myWindow.SetContent(container.NewVBox(
		widget.NewLabel("Time-Lock Application"),
		installBtn,
	))
	myWindow.ShowAndRun()
}

func handleFolderGui(folderPath string) {
	locks, _ := core.LoadLocks()
	normalized := filepath.Clean(folderPath)
	lock, exists := locks[normalized]

	myApp := app.New()

	if exists {
		myWindow := myApp.NewWindow("Unlock Folder")
		passEntry := widget.NewPasswordEntry()
		passEntry.SetPlaceHolder("Override Password")

		unlockBtn := widget.NewButton("Unlock", func() {
			if hashPassword(passEntry.Text, lock.Salt) == lock.PasswordHash {
				core.UnlockFolder(lock.FolderPath)
				core.RemoveLock(lock.FolderPath)
				dialog.ShowInformation("Success", "Folder Unlocked!", myWindow)
				time.Sleep(1 * time.Second)
				myWindow.Close()
			} else {
				dialog.ShowError(fmt.Errorf("incorrect password"), myWindow)
			}
		})

		myWindow.SetContent(container.NewVBox(
			widget.NewLabel("Folder is locked until: "+lock.UnlockTime.Format(time.RFC1123)),
			passEntry,
			unlockBtn,
		))
		myWindow.ShowAndRun()

	} else {
		myWindow := myApp.NewWindow("Lock Folder")

		timeEntry := widget.NewEntry()
		timeEntry.SetPlaceHolder("Duration in minutes (e.g. 60)")

		passEntry := widget.NewPasswordEntry()
		passEntry.SetPlaceHolder("Override Master Password")

		lockBtn := widget.NewButton("Lock Folder", func() {
			mins, err := strconv.Atoi(timeEntry.Text)
			if err != nil || mins <= 0 {
				dialog.ShowError(fmt.Errorf("invalid time threshold"), myWindow)
				return
			}
			if passEntry.Text == "" {
				dialog.ShowError(fmt.Errorf("password cannot be empty"), myWindow)
				return
			}

			salt := fmt.Sprintf("%d", time.Now().UnixNano())
			pwdHash := hashPassword(passEntry.Text, salt)

			newLock := core.TimeLock{
				FolderPath:   normalized,
				UnlockTime:   time.Now().Add(time.Duration(mins) * time.Minute),
				PasswordHash: pwdHash,
				Salt:         salt,
			}

			err = core.LockFolder(normalized)
			if err != nil {
				dialog.ShowError(fmt.Errorf("failed to lock: %v", err), myWindow)
				return
			}

			core.AddLock(newLock)

			myWindow.Close()
		})

		myWindow.SetContent(container.NewVBox(
			widget.NewLabel("Locking: "+normalized),
			timeEntry,
			passEntry,
			lockBtn,
		))
		myWindow.ShowAndRun()

		// spawn daemon manually so it watches the new lock instantly
		exePath, _ := os.Executable()
		cmd := exec.Command(exePath, "--daemon")
		cmd.Start()
	}
}
