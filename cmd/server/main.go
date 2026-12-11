package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"url-shortener/internal/handler"
	"url-shortener/internal/middleware"
	"url-shortener/internal/store"
)

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func startCleanupLoop(ctx context.Context, logger *slog.Logger, s *store.FileStore, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			logger.Info("cleanup worker stopped")
			return
		case <-ticker.C:
			removed, err := s.DeleteExpired()
			if err != nil {
				logger.Error("cleanup failed", "error", err)
				continue
			}
			if removed > 0 {
				logger.Info("cleaned up expired URLs", "count", removed)
			}
		}
	}
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	port := getEnv("PORT", "8080")
	storePath := getEnv("STORE_PATH", "urls.json")

	s, err := store.NewFileStore(storePath)
	if err != nil {
		logger.Error("could not initialize store", "path", storePath, "error", err)
		os.Exit(1)
	}

	h := handler.New(s)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /shorten", h.Shorten)
	mux.HandleFunc("GET /{code}", h.Redirect)

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           middleware.Logging(logger, mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		startCleanupLoop(ctx, logger, s, 10*time.Second)
	}()

	errCh := make(chan error, 1)
	go func() {
		logger.Info("server starting", "addr", srv.Addr, "store_path", storePath)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		logger.Error("server failed", "error", err)
		os.Exit(1)
	case <-ctx.Done():
		logger.Info("shutdown signal received, draining connections")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
		os.Exit(1)
	}

	wg.Wait()
	logger.Info("server stopped cleanly")
}