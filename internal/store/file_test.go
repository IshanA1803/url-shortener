package store

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestFileStore_PersistsAcrossRestarts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "urls.json")

	s1, err := NewFileStore(path)
	if err != nil {
		t.Fatalf("NewFileStore failed: %v", err)
	}

	if err := s1.Save("abc123", "https://go.dev"); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// Simulate a server restart by opening a new FileStore on the same file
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