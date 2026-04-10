package core

import (
	"fmt"
	"os"
	"os/exec"
)

// LockFolder uses icacls to deny the current user access to the folder.
func LockFolder(folderPath string) error {
	user := os.Getenv("USERNAME")
	if user == "" {
		return fmt.Errorf("USERNAME environment variable not found")
	}

	// icacls "folder" /deny "USERNAME":(OI)(CI)(F)
	cmd := exec.Command("icacls", folderPath, "/deny", fmt.Sprintf("%s:(OI)(CI)(F)", user))
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to lock folder: %v, output: %s", err, string(output))
	}
	return nil
}

// UnlockFolder uses icacls to remove the deny rule for the current user.
func UnlockFolder(folderPath string) error {
	user := os.Getenv("USERNAME")
	if user == "" {
		return fmt.Errorf("USERNAME environment variable not found")
	}

	// icacls "folder" /remove:d "USERNAME"
	cmd := exec.Command("icacls", folderPath, "/remove:d", user)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to unlock folder: %v, output: %s", err, string(output))
	}
	return nil
}
