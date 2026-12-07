package store

import (
	"errors"
	"fmt"
	"sync"
	"testing"
)

func TestMemoryStore_SaveAndGet(t *testing.T) {
	s := NewMemoryStore()

	if err := s.Save("abc123", "https://go.dev"); err != nil {
		t.Fatalf("expected no error on Save, got %v", err)
	}

	got, err := s.Get("abc123")
	if err != nil {
		t.Fatalf("expected no error on Get, got %v", err)
	}

	if got != "https://go.dev" {
		t.Errorf("got %q, want %q", got, "https://go.dev")
	}
}

func TestMemoryStore_GetNotFound(t *testing.T) {
	s := NewMemoryStore()

	_, err := s.Get("missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("got error %v, want %v", err, ErrNotFound)
	}
}

func TestMemoryStore_ConcurrentAccess(t *testing.T) {
	s := NewMemoryStore()
	var wg sync.WaitGroup

	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			code := fmt.Sprintf("code-%d", n)
			url := fmt.Sprintf("https://example.com/%d", n)

			if err := s.Save(code, url); err != nil {
				t.Errorf("Save failed: %v", err)
			}
			if _, err := s.Get(code); err != nil {
				t.Errorf("Get failed: %v", err)
			}
		}(i)
	}

	wg.Wait()
}