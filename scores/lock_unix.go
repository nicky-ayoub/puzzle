//go:build unix

package scores

import (
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"golang.org/x/sys/unix"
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
	file, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		processLock.Unlock()
		if os.IsPermission(err) {
			return nil, fmt.Errorf("open score lock: %w: %v", ErrPermission, err)
		}
		return nil, fmt.Errorf("open score lock: %w: %v", ErrLockFailure, err)
	}

	fd := int(file.Fd())
	deadline := time.Now().Add(timeout)
	for {
		err = unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB)
		if err == nil {
			break
		}
		if errors.Is(err, unix.EINTR) {
			continue
		}
		if !errors.Is(err, unix.EWOULDBLOCK) && !errors.Is(err, unix.EAGAIN) {
			file.Close()
			processLock.Unlock()
			if os.IsPermission(err) {
				return nil, fmt.Errorf("acquire score lock: %w: %v", ErrPermission, err)
			}
			return nil, fmt.Errorf("acquire score lock: %w: %v", ErrLockFailure, err)
		}
		if !time.Now().Before(deadline) {
			file.Close()
			processLock.Unlock()
			return nil, fmt.Errorf("acquire score lock: %w", ErrLockTimeout)
		}
		time.Sleep(10 * time.Millisecond)
	}

	var once sync.Once
	unlock := func() error {
		var unlockErr error
		once.Do(func() {
			if err := unix.Flock(fd, unix.LOCK_UN); err != nil {
				unlockErr = fmt.Errorf("release score lock: %w: %v", ErrLockFailure, err)
			}
			if err := file.Close(); err != nil && unlockErr == nil {
				unlockErr = fmt.Errorf("close score lock: %w: %v", ErrLockFailure, err)
			}
			processLock.Unlock()
		})
		return unlockErr
	}
	return unlock, nil
}
