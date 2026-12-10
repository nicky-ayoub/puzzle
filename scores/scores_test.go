package scores

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestStoreUpdateAndGet(t *testing.T) {
	store := New(filepath.Join(t.TempDir(), "scores.json"))
	result, personalBest, err := store.Update("/images/one.png", "classic", 4, 4, 20, 45*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if !personalBest {
		t.Fatal("first result was not a personal best")
	}
	if result.Moves != 20 || result.Elapsed != 45*time.Second {
		t.Fatalf("Update() result = %+v", result)
	}

	got, ok, err := store.Get("/images/one.png", "classic", 4, 4)
	if !ok {
		t.Fatal("Get() did not find stored result")
	}
	if err != nil {
		t.Fatal(err)
	}
	if got.Moves != 20 || got.Elapsed != 45*time.Second {
		t.Fatalf("Get() = %+v", got)
	}

	_, improved, err := store.Update("/images/one.png", "classic", 4, 4, 18, 50*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if !improved {
		t.Fatal("lower move count was not a personal best")
	}
	_, improved, err = store.Update("/images/one.png", "classic", 4, 4, 18, 40*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if !improved {
		t.Fatal("lower tie-break time was not a personal best")
	}
	_, improved, err = store.Update("/images/one.png", "classic", 4, 4, 19, 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if improved {
		t.Fatal("worse result replaced personal best")
	}
}

func TestStoreHandlesMissingAndCorruptData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "scores.json")
	store := New(path)
	if _, ok, err := store.Get("/missing.png", "slider", 3, 3); err != nil {
		t.Fatal(err)
	} else if ok {
		t.Fatal("missing score data returned a result")
	}

	if err := os.WriteFile(path, []byte("{corrupt"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := store.Get("/missing.png", "slider", 3, 3); !errors.Is(err, ErrCorruptData) {
		t.Fatalf("corrupt Get() error = %v, want ErrCorruptData", err)
	} else if ok {
		t.Fatal("corrupt score data returned a result")
	}
	if _, personalBest, err := store.Update("/images/one.png", "slider", 3, 3, 12, 30*time.Second); err != nil {
		t.Fatal(err)
	} else if !personalBest {
		t.Fatal("valid update was rejected after corrupt score data")
	}
}

func TestStoreDistinguishesReadAndWriteFailures(t *testing.T) {
	directory := t.TempDir()
	readStore := New(directory)
	if _, _, err := readStore.Get("/missing.png", "slider", 3, 3); !errors.Is(err, ErrReadFailure) {
		t.Fatalf("reading a directory error = %v, want ErrReadFailure", err)
	}

	blockingFile := filepath.Join(directory, "blocking-file")
	if err := os.WriteFile(blockingFile, []byte("not a directory"), 0o600); err != nil {
		t.Fatal(err)
	}
	writeStore := New(filepath.Join(blockingFile, "scores.json"))
	if _, _, err := writeStore.Get("/images/one.png", "slider", 3, 3); !errors.Is(err, ErrReadFailure) {
		t.Fatalf("reading through a file error = %v, want ErrReadFailure", err)
	}
}

func TestStoreRejectsInvalidUpdates(t *testing.T) {
	store := New(filepath.Join(t.TempDir(), "scores.json"))

	if _, _, err := store.Update("", "slider", 3, 3, 10, time.Second); !errors.Is(err, ErrInvalidData) {
		t.Fatalf("empty image error = %v, want ErrInvalidData", err)
	}
	if _, _, err := store.Update("/images/one.png", "slider", 2, 3, 10, time.Second); !errors.Is(err, ErrInvalidData) {
		t.Fatalf("invalid dimensions error = %v, want ErrInvalidData", err)
	}
	if _, _, err := store.Update("/images/one.png", "slider", 3, 3, -1, time.Second); !errors.Is(err, ErrInvalidData) {
		t.Fatalf("negative moves error = %v, want ErrInvalidData", err)
	}
	if _, _, err := store.Update("/images/one.png", "slider", 3, 3, 10, -time.Second); !errors.Is(err, ErrInvalidData) {
		t.Fatalf("negative elapsed error = %v, want ErrInvalidData", err)
	}
}

func TestStoreReadOnlyDirectoryDoesNotReportSuccess(t *testing.T) {
	directory := t.TempDir()
	if err := os.Chmod(directory, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(directory, 0o700)
	})

	store := New(filepath.Join(directory, "scores.json"))
	_, personalBest, err := store.Update("/images/one.png", "slider", 3, 3, 10, time.Second)
	if err == nil {
		if personalBest {
			t.Fatal("read-only directory update reported a personal best")
		}
		t.Skip("current process can write despite directory mode; read-only assertion requires an unprivileged process")
	}
	if !errors.Is(err, ErrPermission) && !errors.Is(err, ErrWriteFailure) {
		t.Fatalf("read-only directory error = %v, want permission or write failure", err)
	}
	if personalBest {
		t.Fatal("failed read-only update reported a personal best")
	}
}

func TestStoreInterruptedWriteLeavesNoTemporaryFile(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "scores.json")
	if err := os.WriteFile(path, []byte(`{"version":1,"records":`), 0o600); err != nil {
		t.Fatal(err)
	}

	store := New(path)
	if _, personalBest, err := store.Update("/images/one.png", "slider", 3, 3, 10, time.Second); err != nil {
		t.Fatal(err)
	} else if !personalBest {
		t.Fatal("update after interrupted write was not recovered")
	}

	matches, err := filepath.Glob(filepath.Join(directory, ".best_scores-*.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 0 {
		t.Fatalf("temporary score files remain after update: %s", strings.Join(matches, ", "))
	}

	if _, ok, err := store.Get("/images/one.png", "slider", 3, 3); err != nil {
		t.Fatal(err)
	} else if !ok {
		t.Fatal("recovered update was not persisted")
	}
}

func TestStoreRejectsInvalidRecordsAndUnsupportedVersion(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "scores.json")

	if err := os.WriteFile(path, []byte(`{"version":99,"records":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	store := New(path)
	if _, _, err := store.Get("/missing.png", "slider", 3, 3); !errors.Is(err, ErrUnsupportedVersion) {
		t.Fatalf("unsupported version error = %v, want ErrUnsupportedVersion", err)
	}

	if err := os.WriteFile(path, []byte(`{"version":1,"records":{"bad":{"moves":-1,"elapsed_ms":-1,"updated_at":-1}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.Get("/missing.png", "slider", 3, 3); !errors.Is(err, ErrCorruptData) {
		t.Fatalf("invalid record error = %v, want ErrCorruptData", err)
	}
}

func TestStoreStableIdentityFollowsMovedAndRenamedImage(t *testing.T) {
	directory := t.TempDir()
	originalDirectory := filepath.Join(directory, "original")
	movedDirectory := filepath.Join(directory, "moved")
	if err := os.Mkdir(originalDirectory, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(movedDirectory, 0o700); err != nil {
		t.Fatal(err)
	}
	content := []byte("same image bytes")
	originalPath := filepath.Join(originalDirectory, "photo.png")
	movedPath := filepath.Join(movedDirectory, "renamed.jpg")
	if err := os.WriteFile(originalPath, content, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(movedPath, content, 0o600); err != nil {
		t.Fatal(err)
	}

	store := New(filepath.Join(directory, "scores.json"))
	if _, personalBest, err := store.Update(originalPath, "slider", 4, 4, 20, 45*time.Second); err != nil {
		t.Fatal(err)
	} else if !personalBest {
		t.Fatal("first moved-image result was not a personal best")
	}

	result, ok, err := store.Get(movedPath, "slider", 4, 4)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("moved and renamed image did not retain personal best")
	}
	if result.Moves != 20 || result.Elapsed != 45*time.Second {
		t.Fatalf("moved Get() = %+v", result)
	}
}

func TestStoreStableIdentitySeparatesDifferentContent(t *testing.T) {
	directory := t.TempDir()
	firstPath := filepath.Join(directory, "first.png")
	secondPath := filepath.Join(directory, "second.png")
	if err := os.WriteFile(firstPath, []byte("first"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(secondPath, []byte("second"), 0o600); err != nil {
		t.Fatal(err)
	}

	store := New(filepath.Join(directory, "scores.json"))
	if _, _, err := store.Update(firstPath, "classic", 3, 3, 10, time.Second); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := store.Get(secondPath, "classic", 3, 3); err != nil {
		t.Fatal(err)
	} else if ok {
		t.Fatal("different image content shared a personal best")
	}
}

func TestStoreStableKeysIncludeModeAndDimensions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "image.png")
	if err := os.WriteFile(path, []byte("image"), 0o600); err != nil {
		t.Fatal(err)
	}
	keys := []string{
		stableKey(path, "slider", 3, 3),
		stableKey(path, "classic", 3, 3),
		stableKey(path, "slider", 4, 4),
	}
	seen := make(map[string]bool)
	for _, key := range keys {
		if seen[key] {
			t.Fatal("stable identity omitted mode or dimensions")
		}
		seen[key] = true
	}
}

func TestStoreMigratesLegacyAbsolutePathRecord(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "image.png")
	if err := os.WriteFile(path, []byte("stable image"), 0o600); err != nil {
		t.Fatal(err)
	}
	storePath := filepath.Join(directory, "scores.json")
	legacyIdentity := legacyKey(path, "classic", 3, 3)
	data := fileData{
		Version: formatVersion,
		Records: map[string]Result{
			legacyIdentity: {
				Moves:     12,
				ElapsedMS: int64((30 * time.Second) / time.Millisecond),
				UpdatedAt: 100,
			},
		},
	}
	content, err := json.Marshal(data)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(storePath, content, 0o600); err != nil {
		t.Fatal(err)
	}

	store := New(storePath)
	result, ok, err := store.Get(path, "classic", 3, 3)
	if err != nil {
		t.Fatal(err)
	}
	if !ok || result.Moves != 12 {
		t.Fatalf("legacy Get() = %+v, ok=%t", result, ok)
	}

	if _, personalBest, err := store.Update(path, "classic", 3, 3, 15, time.Minute); err != nil {
		t.Fatal(err)
	} else if personalBest {
		t.Fatal("worse migrated legacy result was a personal best")
	}

	migrated, ok, err := store.Get(path, "classic", 3, 3)
	if err != nil {
		t.Fatal(err)
	}
	if !ok || migrated.Moves != 12 {
		t.Fatalf("migrated Get() = %+v, ok=%t", migrated, ok)
	}
	dataAfter, err := store.load()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := dataAfter.Records[legacyIdentity]; ok {
		t.Fatal("legacy absolute-path record was not removed after migration")
	}
}

func TestConcurrentStoreUpdatesPreserveBestAndUnrelatedRecords(t *testing.T) {
	directory := t.TempDir()
	imagePath := filepath.Join(directory, "image.png")
	if err := os.WriteFile(imagePath, []byte("concurrent image"), 0o600); err != nil {
		t.Fatal(err)
	}
	storePath := filepath.Join(directory, "scores.json")
	const workers = 24

	var wait sync.WaitGroup
	errorsCh := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wait.Add(1)
		go func(moveCount int) {
			defer wait.Done()
			store := New(storePath)
			_, _, err := store.Update(imagePath, "slider", 4, 4, moveCount, time.Duration(moveCount)*time.Second)
			errorsCh <- err
		}(workers - i)
	}
	wait.Wait()
	close(errorsCh)
	for err := range errorsCh {
		if err != nil {
			t.Fatalf("concurrent Update() error = %v", err)
		}
	}

	store := New(storePath)
	result, ok, err := store.Get(imagePath, "slider", 4, 4)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("concurrent update did not persist a result")
	}
	if result.Moves != 1 {
		t.Fatalf("concurrent personal best Moves = %d, want 1", result.Moves)
	}

	if _, _, err := New(storePath).Update(
		filepath.Join(directory, "other.png"),
		"classic",
		3,
		3,
		7,
		20*time.Second,
	); err != nil {
		t.Fatal(err)
	}
	result, ok, err = New(storePath).Get(imagePath, "slider", 4, 4)
	if err != nil {
		t.Fatal(err)
	}
	if !ok || result.Moves != 1 {
		t.Fatalf("unrelated update lost concurrent result: %+v, ok=%t", result, ok)
	}
}

func TestSecondStoreRefreshesExternalUpdate(t *testing.T) {
	directory := t.TempDir()
	imagePath := filepath.Join(directory, "image.png")
	if err := os.WriteFile(imagePath, []byte("same content"), 0o600); err != nil {
		t.Fatal(err)
	}
	storePath := filepath.Join(directory, "scores.json")
	first := New(storePath)
	second := New(storePath)

	if _, _, err := first.Update(imagePath, "classic", 3, 3, 18, 40*time.Second); err != nil {
		t.Fatal(err)
	}
	result, ok, err := second.Get(imagePath, "classic", 3, 3)
	if err != nil {
		t.Fatal(err)
	}
	if !ok || result.Moves != 18 {
		t.Fatalf("second Store stale Get() = %+v, ok=%t", result, ok)
	}

	if _, _, err := first.Update(imagePath, "classic", 3, 3, 12, 35*time.Second); err != nil {
		t.Fatal(err)
	}
	result, ok, err = second.Get(imagePath, "classic", 3, 3)
	if err != nil {
		t.Fatal(err)
	}
	if !ok || result.Moves != 12 {
		t.Fatalf("second Store did not refresh external update: %+v, ok=%t", result, ok)
	}
}

func TestScoreLockTimesOutWhenContended(t *testing.T) {
	directory := t.TempDir()
	storePath := filepath.Join(directory, "scores.json")
	unlock, err := lockScoreFile(storePath, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := unlock(); err != nil {
			t.Error(err)
		}
	}()

	_, err = lockScoreFile(storePath, 40*time.Millisecond)
	if !errors.Is(err, ErrLockTimeout) {
		t.Fatalf("contended lock error = %v, want ErrLockTimeout", err)
	}
}

func TestStoreReplacesExistingScoreFile(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "scores.json")
	if err := os.WriteFile(path, []byte(`{"version":1,"records":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	store := New(path)
	if _, personalBest, err := store.Update("/images/one.png", "slider", 3, 3, 10, time.Second); err != nil {
		t.Fatal(err)
	} else if !personalBest {
		t.Fatal("replacement update was not a personal best")
	}

	if _, ok, err := store.Get("/images/one.png", "slider", 3, 3); err != nil {
		t.Fatal(err)
	} else if !ok {
		t.Fatal("replacement score file did not retain the update")
	}
}

func TestStoreCleansStaleTemporaryFiles(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "scores.json")
	stalePath := filepath.Join(directory, ".best_scores-stale.json")
	if err := os.WriteFile(stalePath, []byte("partial"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, "keep.txt"), []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}

	store := New(path)
	if _, _, err := store.Update("/images/one.png", "classic", 3, 3, 8, time.Second); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(stalePath); !os.IsNotExist(err) {
		t.Fatalf("stale temporary file remains: %v", err)
	}
	if _, err := os.Stat(filepath.Join(directory, "keep.txt")); err != nil {
		t.Fatalf("cleanup removed unrelated file: %v", err)
	}

	matches, err := filepath.Glob(filepath.Join(directory, ".best_scores-*.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 0 {
		t.Fatalf("temporary score files remain after update: %v", matches)
	}
}
