package handler

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"time"

	"url-shortener/internal/store"
)

type URLStore interface {
	Save(code, longURL string, ttl time.Duration) error
	Get(code string) (string, error)
}

type Handler struct {
	store URLStore
}

func New(s URLStore) *Handler {
	return &Handler{store: s}
}

type shortenRequest struct {
	URL        string `json:"url"`
	TTLSeconds int    `json:"ttl_seconds"`
}

type shortenResponse struct {
	ShortCode string `json:"short_code"`
	ShortURL  string `json:"short_url"`
}

func generateCode() (string, error) {
	b := make([]byte, 3)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func isValidURL(rawURL string) bool {
	u, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return false
	}
	return (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func (h *Handler) Shorten(w http.ResponseWriter, r *http.Request) {
	var req shortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	if !isValidURL(req.URL) {
		http.Error(w, "invalid URL: must include http:// or https://", http.StatusBadRequest)
		return
	}

	if req.TTLSeconds < 0 {
		http.Error(w, "ttl_seconds cannot be negative", http.StatusBadRequest)
		return
	}

	code, err := generateCode()
	if err != nil {
		http.Error(w, "could not generate code", http.StatusInternalServerError)
		return
	}

	ttl := time.Duration(req.TTLSeconds) * time.Second
	if err := h.store.Save(code, req.URL, ttl); err != nil {
		http.Error(w, "could not save URL", http.StatusInternalServerError)
		return
	}

	resp := shortenResponse{
		ShortCode: code,
		ShortURL:  "http://" + r.Host + "/" + code,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

func (h *Handler) Redirect(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")

	longURL, err := h.store.Get(code)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			http.Error(w, "short URL not found", http.StatusNotFound)
			return
		}
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, longURL, http.StatusFound)
}