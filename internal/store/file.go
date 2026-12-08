package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
)

type FileStore struct {
	mu   sync.RWMutex
	path string
	urls map[string]string
}

func NewFileStore(path string) (*FileStore, error) {
	fs := &FileStore{
		path: path,
		urls: make(map[string]string),
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fs, nil
		}
		return nil, fmt.Errorf("read store file: %w", err)
	}

	if len(data) > 0 {
		if err := json.Unmarshal(data, &fs.urls); err != nil {
			return nil, fmt.Errorf("parse store file: %w", err)
		}
	}

	return fs, nil
}

func (s *FileStore) Save(code, longURL string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	prev, existed := s.urls[code]
	s.urls[code] = longURL

	if err := s.persist(); err != nil {
		if existed {
			s.urls[code] = prev
		} else {
			delete(s.urls, code)
		}
		return err
	}

	return nil
}

func (s *FileStore) Get(code string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	longURL, ok := s.urls[code]
	if !ok {
		return "", ErrNotFound
	}
	return longURL, nil
}

func (s *FileStore) persist() error {
	data, err := json.MarshalIndent(s.urls, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal urls: %w", err)
	}

	tmpPath := s.path + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return fmt.Errorf("write temp file: %w", err)
	}

	if err := os.Rename(tmpPath, s.path); err != nil {
		return fmt.Errorf("replace store file: %w", err)
	}

	return nil
}