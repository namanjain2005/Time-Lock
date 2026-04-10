package core

import (
	"log"
	"time"
)

// StartWatcher starts the background watcher for active locks.
// This is called when the daemon starts (e.g. on Windows Startup).
func StartWatcher() {
	locks, err := LoadLocks()
	if err != nil || len(locks) == 0 {
		return // No locks to watch
	}

	for _, lock := range locks {
		go WatchLock(lock)
	}
}

// WatchLock waits until the lock expires, then unlocks it.
func WatchLock(lock TimeLock) {
	now := time.Now()
	if now.After(lock.UnlockTime) {
		// Already expired, unlock immediately
		err := UnlockFolder(lock.FolderPath)
		if err == nil {
			RemoveLock(lock.FolderPath)
		} else {
			log.Printf("Failed to unlock %s: %v", lock.FolderPath, err)
		}
		return
	}

	// Wait for expiration
	duration := lock.UnlockTime.Sub(now)
	time.Sleep(duration)

	err := UnlockFolder(lock.FolderPath)
	if err == nil {
		RemoveLock(lock.FolderPath)
	} else {
		log.Printf("Failed to unlock %s: %v", lock.FolderPath, err)
	}
}
