package store

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestMemoryStore_SaveAndGet(t *testing.T) {
	s := NewMemoryStore()

	if err := s.Save("abc123", "https://go.dev", 0); err != nil {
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

func TestMemoryStore_ExpirationAndCleanup(t *testing.T) {
	s := NewMemoryStore()

	if err := s.Save("temp", "https://go.dev", 20*time.Millisecond); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	time.Sleep(30 * time.Millisecond)

	if _, err := s.Get("temp"); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound for expired URL, got %v", err)
	}

	removed, err := s.DeleteExpired()
	if err != nil {
		t.Fatalf("DeleteExpired failed: %v", err)
	}
	if removed != 1 {
		t.Errorf("got %d removed, want 1", removed)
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

			if err := s.Save(code, url, 0); err != nil {
				t.Errorf("Save failed: %v", err)
			}
			if _, err := s.Get(code); err != nil {
				t.Errorf("Get failed: %v", err)
			}
		}(i)
	}

	wg.Wait()
}