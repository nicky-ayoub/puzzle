//go:build windows

package scores

import (
	"fmt"
	"os"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
)

var processLock sync.Mutex

func lockScoreFile(scorePath string, timeout time.Duration) (func() error, error) {
	if !processLock.TryLock() {
		deadline := time.Now().Add(timeout)
		for !processLock.TryLock() {
			if !time.Now().Before(deadline) {
				return nil, fmt.Errorf("acquire score lock: %w", ErrLockTimeout)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	lockPath := scorePath + ".lock"
	handle, err := windows.CreateFile(
		windows.StringToUTF16Ptr(lockPath),
		windows.GENERIC_READ|windows.GENERIC_WRITE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil,
		windows.OPEN_ALWAYS,
		windows.FILE_ATTRIBUTE_NORMAL,
		0,
	)
	if err != nil {
		processLock.Unlock()
		if os.IsPermission(err) {
			return nil, fmt.Errorf("open score lock: %w: %v", ErrPermission, err)
		}
		return nil, fmt.Errorf("open score lock: %w: %v", ErrLockFailure, err)
	}

	deadline := time.Now().Add(timeout)
	var overlapped windows.Overlapped
	for {
		err = windows.LockFileEx(handle, windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &overlapped)
		if err == nil {
			break
		}
		if err == windows.ERROR_LOCK_VIOLATION || err == syscall.ERROR_IO_PENDING {
			if !time.Now().Before(deadline) {
				windows.CloseHandle(handle)
				processLock.Unlock()
				return nil, fmt.Errorf("acquire score lock: %w", ErrLockTimeout)
			}
			time.Sleep(10 * time.Millisecond)
			continue
		}
		windows.CloseHandle(handle)
		processLock.Unlock()
		return nil, fmt.Errorf("acquire score lock: %w: %v", ErrLockFailure, err)
	}

	var once sync.Once
	unlock := func() error {
		var unlockErr error
		once.Do(func() {
			if err := windows.UnlockFileEx(handle, 0, 1, 0, &overlapped); err != nil {
				unlockErr = fmt.Errorf("release score lock: %w: %v", ErrLockFailure, err)
			}
			if err := windows.CloseHandle(handle); err != nil && unlockErr == nil {
				unlockErr = fmt.Errorf("close score lock: %w: %v", ErrLockFailure, err)
			}
			processLock.Unlock()
		})
		return unlockErr
	}
	return unlock, nil
}
