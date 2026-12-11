package store

import (
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestFileStore_PersistsAcrossRestarts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "urls.json")

	s1, err := NewFileStore(path)
	if err != nil {
		t.Fatalf("NewFileStore failed: %v", err)
	}

	if err := s1.Save("abc123", "https://go.dev", 0); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	s2, err := NewFileStore(path)
	if err != nil {
		t.Fatalf("reopening FileStore failed: %v", err)
	}

	got, err := s2.Get("abc123")
	if err != nil {
		t.Fatalf("Get failed after restart: %v", err)
	}
	if got != "https://go.dev" {
		t.Errorf("got %q, want %q", got, "https://go.dev")
	}

	_, err = s2.Get("missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("got error %v, want %v", err, ErrNotFound)
	}
}

func TestFileStore_DeleteExpired(t *testing.T) {
	path := filepath.Join(t.TempDir(), "urls.json")

	s, err := NewFileStore(path)
	if err != nil {
		t.Fatalf("NewFileStore failed: %v", err)
	}

	if err := s.Save("shortlived", "https://go.dev", 20*time.Millisecond); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	time.Sleep(30 * time.Millisecond)

	removed, err := s.DeleteExpired()
	if err != nil {
		t.Fatalf("DeleteExpired failed: %v", err)
	}
	if removed != 1 {
		t.Errorf("got %d removed, want 1", removed)
	}
}