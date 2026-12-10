//go:build !unix && !windows

package scores

import (
	"fmt"
	"sync"
	"time"
)

var processLock sync.Mutex

func lockScoreFile(_ string, timeout time.Duration) (func() error, error) {
	if !processLock.TryLock() {
		deadline := time.Now().Add(timeout)
		for !processLock.TryLock() {
			if !time.Now().Before(deadline) {
				return nil, fmt.Errorf("acquire score lock: %w", ErrLockTimeout)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	var once sync.Once
	unlock := func() error {
		once.Do(func() {
			processLock.Unlock()
		})
		return nil
	}
	return unlock, nil
}
