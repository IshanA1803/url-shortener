package store

import (
	"sync"
	"time"
)

type MemoryStore struct {
	mu   sync.RWMutex
	urls map[string]Record
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		urls: make(map[string]Record),
	}
}

func (s *MemoryStore) Save(code, longURL string, ttl time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	var expiresAt time.Time
	if ttl > 0 {
		expiresAt = time.Now().Add(ttl)
	}

	s.urls[code] = Record{
		URL:       longURL,
		ExpiresAt: expiresAt,
	}
	return nil
}

func (s *MemoryStore) Get(code string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	rec, ok := s.urls[code]
	if !ok || rec.IsExpired(time.Now()) {
		return "", ErrNotFound
	}
	return rec.URL, nil
}

func (s *MemoryStore) DeleteExpired() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	removed := 0
	for code, rec := range s.urls {
		if rec.IsExpired(now) {
			delete(s.urls, code)
			removed++
		}
	}
	return removed, nil
}