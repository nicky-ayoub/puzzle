// Package scores stores and compares local puzzle personal bests.
package scores

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"time"
)

const (
	formatVersion = 1
	maxRecords    = 1000
)

var (
	// ErrCorruptData indicates that score data could not be decoded.
	ErrCorruptData = errors.New("corrupt score data")
	// ErrUnsupportedVersion indicates that score data uses an unknown format.
	ErrUnsupportedVersion = errors.New("unsupported score data version")
	// ErrPermission indicates that score data could not be accessed due to permissions.
	ErrPermission = errors.New("score data permission denied")
	// ErrReadFailure indicates that score data could not be read.
	ErrReadFailure = errors.New("score data read failure")
	// ErrWriteFailure indicates that score data could not be written.
	ErrWriteFailure = errors.New("score data write failure")
	// ErrInvalidData indicates that a score field or update argument is invalid.
	ErrInvalidData = errors.New("invalid score data")
	// ErrLockTimeout indicates that the score file remained locked.
	ErrLockTimeout = errors.New("score data lock timeout")
	// ErrLockFailure indicates that a score file lock could not be acquired or released.
	ErrLockFailure = errors.New("score data lock failure")
)

const lockTimeout = 5 * time.Second

// Result describes a completed puzzle result.
type Result struct {
	Moves     int           `json:"moves"`
	Elapsed   time.Duration `json:"-"`
	ElapsedMS int64         `json:"elapsed_ms"`
	UpdatedAt int64         `json:"updated_at"`
}

type fileData struct {
	Version int               `json:"version"`
	Records map[string]Result `json:"records"`
}

// Store persists personal best results to a local JSON file.
type Store struct {
	path string
}

// New creates a score store at path.
func New(path string) *Store {
	return &Store{path: path}
}

// Default creates a score store in the OS user configuration directory.
func Default() (*Store, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("resolve user config directory: %w", err)
	}
	return New(filepath.Join(configDir, "puzzle", "best_scores.json")), nil
}

// Get returns the best result for an identity.
func (s *Store) Get(imagePath, mode string, rows, cols int) (Result, bool, error) {
	if s == nil || s.path == "" {
		return Result{}, false, nil
	}
	if err := validateIdentity(imagePath, mode, rows, cols); err != nil {
		return Result{}, false, err
	}
	data, err := s.load()
	if err != nil {
		return Result{}, false, err
	}
	identity := stableKey(imagePath, mode, rows, cols)
	result, ok := data.Records[identity]
	if !ok {
		result, ok = data.Records[legacyKey(imagePath, mode, rows, cols)]
	}
	if ok {
		result.Elapsed = time.Duration(result.ElapsedMS) * time.Millisecond
	}
	return result, ok, nil
}

// Update records a result and reports whether it is a personal best.
func (s *Store) Update(imagePath, mode string, rows, cols, moves int, elapsed time.Duration) (result Result, personalBest bool, err error) {
	if s == nil || s.path == "" {
		return Result{}, false, nil
	}
	if err := validateIdentity(imagePath, mode, rows, cols); err != nil {
		return Result{}, false, err
	}
	if err := validateUpdate(moves, elapsed); err != nil {
		return Result{}, false, err
	}
	directory := filepath.Dir(s.path)
	if err := os.MkdirAll(directory, 0o700); err != nil {
		if os.IsPermission(err) {
			return Result{}, false, fmt.Errorf("create score directory: %w: %v", ErrPermission, err)
		}
		return Result{}, false, fmt.Errorf("create score directory: %w: %v", ErrWriteFailure, err)
	}
	unlock, err := lockScoreFile(s.path, lockTimeout)
	if err != nil {
		return Result{}, false, err
	}
	defer func() {
		if unlockErr := unlock(); unlockErr != nil {
			result = Result{}
			personalBest = false
			err = unlockErr
		}
	}()
	if err := cleanupStaleScoreTemps(directory); err != nil {
		return Result{}, false, err
	}

	return s.updateLocked(imagePath, mode, rows, cols, moves, elapsed)
}

func (s *Store) updateLocked(imagePath, mode string, rows, cols, moves int, elapsed time.Duration) (Result, bool, error) {
	data, err := s.load()
	if err != nil {
		if !errors.Is(err, ErrCorruptData) && !errors.Is(err, ErrUnsupportedVersion) {
			return Result{}, false, err
		}
		data = fileData{Version: formatVersion, Records: make(map[string]Result)}
	}
	now := time.Now().Unix()
	identity := stableKey(imagePath, mode, rows, cols)
	previous, exists := data.Records[identity]
	migratedLegacy := false
	legacyIdentity := legacyKey(imagePath, mode, rows, cols)
	if !exists {
		legacyResult, legacyExists := data.Records[legacyIdentity]
		if legacyExists {
			previous = legacyResult
			exists = true
			migratedLegacy = true
			data.Records[identity] = legacyResult
			delete(data.Records, legacyIdentity)
		}
	}
	personalBest := !exists || moves < previous.Moves ||
		(moves == previous.Moves && elapsed < time.Duration(previous.ElapsedMS)*time.Millisecond)
	if !personalBest {
		result := previous
		result.Elapsed = time.Duration(result.ElapsedMS) * time.Millisecond
		if migratedLegacy {
			if err := s.save(data); err != nil {
				return Result{}, false, err
			}
		}
		return result, false, nil
	}

	result := Result{
		Moves:     moves,
		Elapsed:   elapsed,
		ElapsedMS: elapsed.Milliseconds(),
		UpdatedAt: now,
	}
	data.Records[identity] = result
	delete(data.Records, legacyIdentity)
	s.limitRecords(data)
	if err := s.save(data); err != nil {
		return Result{}, false, err
	}
	result.Elapsed = elapsed
	return result, true, nil
}

func (s *Store) load() (fileData, error) {
	data := fileData{Version: formatVersion, Records: make(map[string]Result)}
	content, err := os.ReadFile(s.path)
	if os.IsNotExist(err) {
		return data, nil
	}
	if err != nil {
		if os.IsPermission(err) {
			return fileData{}, fmt.Errorf("read score data: %w: %v", ErrPermission, err)
		}
		return fileData{}, fmt.Errorf("read score data: %w: %v", ErrReadFailure, err)
	}
	if err := json.Unmarshal(content, &data); err != nil {
		return fileData{Version: formatVersion, Records: make(map[string]Result)}, ErrCorruptData
	}
	if data.Records == nil {
		data.Records = make(map[string]Result)
	}
	if data.Version != formatVersion {
		return fileData{Version: formatVersion, Records: make(map[string]Result)}, ErrUnsupportedVersion
	}
	if err := validateRecords(data.Records); err != nil {
		return fileData{Version: formatVersion, Records: make(map[string]Result)}, err
	}
	return data, nil
}

func validateRecords(records map[string]Result) error {
	for identity, result := range records {
		if len(identity) != 64 {
			return ErrCorruptData
		}
		if _, err := hex.DecodeString(identity); err != nil {
			return ErrCorruptData
		}
		if result.Moves < 0 || result.ElapsedMS < 0 || result.UpdatedAt < 0 {
			return ErrCorruptData
		}
		if result.ElapsedMS > math.MaxInt64/int64(time.Millisecond) {
			return ErrCorruptData
		}
	}
	return nil
}

func (s *Store) save(data fileData) error {
	data.Version = formatVersion
	directory := filepath.Dir(s.path)
	if err := os.MkdirAll(directory, 0o700); err != nil {
		if os.IsPermission(err) {
			return fmt.Errorf("create score directory: %w: %v", ErrPermission, err)
		}
		return fmt.Errorf("create score directory: %w: %v", ErrWriteFailure, err)
	}
	content, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("encode score data: %w: %v", ErrInvalidData, err)
	}
	temp, err := os.CreateTemp(directory, ".best_scores-*.json")
	if err != nil {
		if os.IsPermission(err) {
			return fmt.Errorf("create temporary score file: %w: %v", ErrPermission, err)
		}
		return fmt.Errorf("create temporary score file: %w: %v", ErrWriteFailure, err)
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)
	written, err := temp.Write(content)
	if err == nil && written != len(content) {
		err = io.ErrShortWrite
	}
	if err != nil {
		temp.Close()
		if os.IsPermission(err) {
			return fmt.Errorf("write score data: %w: %v", ErrPermission, err)
		}
		return fmt.Errorf("write score data: %w: %v", ErrWriteFailure, err)
	}
	if err := temp.Sync(); err != nil {
		temp.Close()
		if os.IsPermission(err) {
			return fmt.Errorf("sync score data: %w: %v", ErrPermission, err)
		}
		return fmt.Errorf("sync score data: %w: %v", ErrWriteFailure, err)
	}
	if err := temp.Close(); err != nil {
		if os.IsPermission(err) {
			return fmt.Errorf("close temporary score file: %w: %v", ErrPermission, err)
		}
		return fmt.Errorf("close temporary score file: %w: %v", ErrWriteFailure, err)
	}
	if err := replaceFile(tempPath, s.path); err != nil {
		if os.IsPermission(err) {
			return fmt.Errorf("replace score data: %w: %v", ErrPermission, err)
		}
		return fmt.Errorf("replace score data: %w: %v", ErrWriteFailure, err)
	}
	return nil
}

func (s *Store) limitRecords(data fileData) {
	if len(data.Records) <= maxRecords {
		return
	}
	identities := make([]string, 0, len(data.Records))
	for identity := range data.Records {
		identities = append(identities, identity)
	}
	sort.Slice(identities, func(i, j int) bool {
		left := data.Records[identities[i]].UpdatedAt
		right := data.Records[identities[j]].UpdatedAt
		if left == right {
			return identities[i] < identities[j]
		}
		return left > right
	})
	for _, identity := range identities[maxRecords:] {
		delete(data.Records, identity)
	}
}

func cleanupStaleScoreTemps(directory string) error {
	entries, err := os.ReadDir(directory)
	if err != nil {
		if os.IsPermission(err) {
			return fmt.Errorf("read score directory: %w: %v", ErrPermission, err)
		}
		return fmt.Errorf("read score directory: %w: %v", ErrWriteFailure, err)
	}
	for _, entry := range entries {
		if entry.IsDir() || len(entry.Name()) < len(".best_scores-") ||
			entry.Name()[:len(".best_scores-")] != ".best_scores-" ||
			filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		path := filepath.Join(directory, entry.Name())
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			if os.IsPermission(err) {
				return fmt.Errorf("remove stale score temporary file: %w: %v", ErrPermission, err)
			}
			return fmt.Errorf("remove stale score temporary file: %w: %v", ErrWriteFailure, err)
		}
	}
	return nil
}

func validateIdentity(imagePath, mode string, rows, cols int) error {
	if imagePath == "" {
		return fmt.Errorf("%w: image path is empty", ErrInvalidData)
	}
	if mode != "slider" && mode != "classic" {
		return fmt.Errorf("%w: unsupported mode", ErrInvalidData)
	}
	if rows < 3 || rows > 15 || cols < 3 || cols > 15 {
		return fmt.Errorf("%w: board dimensions out of range", ErrInvalidData)
	}
	return nil
}

func validateUpdate(moves int, elapsed time.Duration) error {
	if moves < 0 {
		return fmt.Errorf("%w: moves must be non-negative", ErrInvalidData)
	}
	if elapsed < 0 || elapsed.Milliseconds() > math.MaxInt64/int64(time.Millisecond) {
		return fmt.Errorf("%w: elapsed time out of range", ErrInvalidData)
	}
	return nil
}

func stableKey(imagePath, mode string, rows, cols int) string {
	identity, err := os.ReadFile(imagePath)
	if err == nil {
		sum := sha256.Sum256(identity)
		identity = []byte(fmt.Sprintf("content:%x", sum))
	} else {
		identity = []byte("path:" + filepath.Clean(imagePath))
	}
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s\x00%s\x00%d\x00%d", identity, mode, rows, cols)))
	return fmt.Sprintf("%x", sum)
}

func legacyKey(imagePath, mode string, rows, cols int) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s\x00%s\x00%d\x00%d", imagePath, mode, rows, cols)))
	return fmt.Sprintf("%x", sum)
}
