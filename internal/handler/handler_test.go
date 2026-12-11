package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"url-shortener/internal/store"
)

func TestShorten(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{
			name:       "valid URL",
			body:       `{"url": "https://go.dev"}`,
			wantStatus: http.StatusCreated,
		},
		{
			name:       "invalid JSON",
			body:       `{"url": `,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "missing scheme",
			body:       `{"url": "go.dev"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "empty URL",
			body:       `{"url": ""}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "valid URL with TTL",
			body:       `{"url": "https://go.dev", "ttl_seconds": 60}`,
			wantStatus: http.StatusCreated,
		},
		{
			name:       "negative TTL",
			body:       `{"url": "https://go.dev", "ttl_seconds": -5}`,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := store.NewMemoryStore()
			h := New(s)

			req := httptest.NewRequest(http.MethodPost, "/shorten", strings.NewReader(tt.body))
			rec := httptest.NewRecorder()

			h.Shorten(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("got status %d, want %d (body: %s)", rec.Code, tt.wantStatus, rec.Body.String())
			}

			if tt.wantStatus == http.StatusCreated {
				var resp shortenResponse
				if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
					t.Fatalf("could not decode JSON response: %v", err)
				}
				if resp.ShortCode == "" || resp.ShortURL == "" {
					t.Errorf("expected non-empty short_code and short_url, got %+v", resp)
				}
			}
		})
	}
}

func TestRedirect(t *testing.T) {
	s := store.NewMemoryStore()
	_ = s.Save("abc123", "https://go.dev", 0)

	h := New(s)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{code}", h.Redirect)

	t.Run("existing code redirects", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/abc123", nil)
		rec := httptest.NewRecorder()

		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusFound {
			t.Fatalf("got status %d, want %d", rec.Code, http.StatusFound)
		}
		if loc := rec.Header().Get("Location"); loc != "https://go.dev" {
			t.Errorf("got Location %q, want %q", loc, "https://go.dev")
		}
	})

	t.Run("missing code returns 404", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/nope", nil)
		rec := httptest.NewRecorder()

		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("got status %d, want %d", rec.Code, http.StatusNotFound)
		}
	})
}