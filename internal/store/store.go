package store

import (
	"errors"
	"time"
)

var ErrNotFound = errors.New("short URL not found")

type Record struct {
	URL       string    `json:"url"`
	ExpiresAt time.Time `json:"expires_at"`
}

func (r Record) IsExpired(now time.Time) bool {
	return !r.ExpiresAt.IsZero() && now.After(r.ExpiresAt)
}