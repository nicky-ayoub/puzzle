// Package scores stores and compares local puzzle personal bests.
package scores

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

const (
	formatVersion = 1
	maxRecords    = 1000
)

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
func (s *Store) Get(imagePath, mode string, rows, cols int) (Result, bool) {
	if s == nil || s.path == "" {
		return Result{}, false
	}
	data, err := s.load()
	if err != nil {
		return Result{}, false
	}
	result, ok := data.Records[key(imagePath, mode, rows, cols)]
	if ok {
		result.Elapsed = time.Duration(result.ElapsedMS) * time.Millisecond
	}
	return result, ok
}

// Update records a result and reports whether it is a personal best.
func (s *Store) Update(imagePath, mode string, rows, cols, moves int, elapsed time.Duration) (Result, bool, error) {
	if s == nil || s.path == "" {
		return Result{}, false, nil
	}
	data, err := s.load()
	if err != nil {
		return Result{}, false, err
	}
	now := time.Now().Unix()
	identity := key(imagePath, mode, rows, cols)
	previous, exists := data.Records[identity]
	personalBest := !exists || moves < previous.Moves ||
		(moves == previous.Moves && elapsed < time.Duration(previous.ElapsedMS)*time.Millisecond)
	if !personalBest {
		result := previous
		result.Elapsed = time.Duration(result.ElapsedMS) * time.Millisecond
		return result, false, nil
	}

	result := Result{
		Moves:     moves,
		Elapsed:   elapsed,
		ElapsedMS: elapsed.Milliseconds(),
		UpdatedAt: now,
	}
	data.Records[identity] = result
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
		return fileData{}, fmt.Errorf("read score data: %w", err)
	}
	if err := json.Unmarshal(content, &data); err != nil {
		return fileData{Version: formatVersion, Records: make(map[string]Result)}, nil
	}
	if data.Records == nil {
		data.Records = make(map[string]Result)
	}
	if data.Version != formatVersion {
		data.Records = make(map[string]Result)
	}
	return data, nil
}

func (s *Store) save(data fileData) error {
	data.Version = formatVersion
	directory := filepath.Dir(s.path)
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return fmt.Errorf("create score directory: %w", err)
	}
	content, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("encode score data: %w", err)
	}
	temp, err := os.CreateTemp(directory, ".best_scores-*.json")
	if err != nil {
		return fmt.Errorf("create temporary score file: %w", err)
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)
	if _, err := temp.Write(content); err != nil {
		temp.Close()
		return fmt.Errorf("write score data: %w", err)
	}
	if err := temp.Close(); err != nil {
		return fmt.Errorf("close temporary score file: %w", err)
	}
	if err := os.Rename(tempPath, s.path); err != nil {
		return fmt.Errorf("replace score data: %w", err)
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

func key(imagePath, mode string, rows, cols int) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s\x00%s\x00%d\x00%d", imagePath, mode, rows, cols)))
	return fmt.Sprintf("%x", sum)
}
