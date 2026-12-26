// Package highscore keeps the best score on disk.
package highscore

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Store reads and writes the high score in a JSON file.
type Store struct {
	path string
}

type file struct {
	Score int `json:"score"`
}

// New returns a store that keeps the high score at path.
func New(path string) *Store {
	return &Store{path: path}
}

// DefaultPath is where the high score lives: a "scoundrel" folder in the
// user's config directory (~/Library/Application Support on macOS,
// ~/.config on Linux, %AppData% on Windows).
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "scoundrel", "highscore.json"), nil
}

// Load returns the saved high score. ok is false if none has been saved yet.
func (s *Store) Load() (score int, ok bool, err error) {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	var f file
	if err := json.Unmarshal(data, &f); err != nil {
		return 0, false, fmt.Errorf("reading %s: %w", s.path, err)
	}
	return f.Score, true, nil
}

// Submit records score if it beats the saved high score, or if there is none.
// It returns the high score after the update and whether score set it.
func (s *Store) Submit(score int) (best int, isNew bool, err error) {
	old, ok, err := s.Load()
	if err != nil {
		return 0, false, err
	}
	if ok && score <= old {
		return old, false, nil
	}
	if err := s.save(score); err != nil {
		return old, false, err
	}
	return score, true, nil
}

// save writes the score through a temporary file so a crash can't leave a
// half-written file behind.
func (s *Store) save(score int) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	data, err := json.Marshal(file{Score: score})
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.path), ".highscore-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op once renamed
	if _, err := tmp.Write(append(data, '\n')); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), s.path)
}
