package core

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

type TimeLock struct {
	FolderPath   string    `json:"folder_path"`
	UnlockTime   time.Time `json:"unlock_time"`
	PasswordHash string    `json:"password_hash"`
	Salt         string    `json:"salt"`
}

func getAppDataPath() string {
	appData, _ := os.UserConfigDir()
	path := filepath.Join(appData, "TimeLock")
	os.MkdirAll(path, 0755)
	return path
}

func GetLocksPath() string {
	return filepath.Join(getAppDataPath(), "locks.json")
}

func LoadLocks() (map[string]TimeLock, error) {
	file, err := os.ReadFile(GetLocksPath())
	if err != nil {
		if os.IsNotExist(err) {
			return make(map[string]TimeLock), nil
		}
		return nil, err
	}
	var locks map[string]TimeLock
	if err := json.Unmarshal(file, &locks); err != nil {
		return make(map[string]TimeLock), nil
	}
	if locks == nil {
		locks = make(map[string]TimeLock)
	}
	return locks, nil
}

func SaveLocks(locks map[string]TimeLock) error {
	data, err := json.MarshalIndent(locks, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(GetLocksPath(), data, 0644)
}

func AddLock(lock TimeLock) error {
	locks, err := LoadLocks()
	if err != nil {
		return err
	}
	normalized := filepath.Clean(lock.FolderPath)
	lock.FolderPath = normalized
	locks[normalized] = lock
	return SaveLocks(locks)
}

func RemoveLock(folderPath string) error {
	locks, err := LoadLocks()
	if err != nil {
		return err
	}
	normalized := filepath.Clean(folderPath)
	delete(locks, normalized)
	return SaveLocks(locks)
}
