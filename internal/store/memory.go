package store

import (
	"errors"
	"sync"
)

var ErrNotFound = errors.New("short URL not found")

type MemoryStore struct {
	mu   sync.RWMutex
	urls map[string]string
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		urls: make(map[string]string),
	}
}

func (s *MemoryStore) Save(code, longURL string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.urls[code] = longURL
	return nil
}

func (s *MemoryStore) Get(code string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	longURL, ok := s.urls[code]
	if !ok {
		return "", ErrNotFound
	}
	return longURL, nil
}