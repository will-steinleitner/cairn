// Package main starts the cairn HTTP server.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	embeddingApp "github.com/will-steinleitner/cairn/backend/internal/embedding/application"
	embeddingHttp "github.com/will-steinleitner/cairn/backend/internal/embedding/http"
	"github.com/will-steinleitner/cairn/backend/internal/embedding/openai"
)

const (
	addr         = "127.0.0.1:8090"
	embeddingURL = "http://127.0.0.1:8081"
)

func run(ctx context.Context, logger *slog.Logger) error {
	base, err := url.Parse(embeddingURL)
	if err != nil {
		return fmt.Errorf("parse embedding url: %w", err)
	}

	client := openai.NewClient(base, &http.Client{Timeout: 30 * time.Second})
	embeddingService := embeddingApp.NewEmbeddingService(client)

	rootMux := http.NewServeMux()

	apiMux := http.NewServeMux()
	embeddingHttp.AddEmbeddingRoute(apiMux, logger, embeddingService)
	rootMux.Handle("/api/", http.StripPrefix("/api", apiMux))

	rootMux.Handle("GET /{$}", http.RedirectHandler("/app/", http.StatusFound))

	httpServer := &http.Server{
		Addr:         addr,
		Handler:      rootMux,
		ReadTimeout:  60 * time.Second,
		WriteTimeout: 60 * time.Second,
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		<-ctx.Done()

		logger.Info("shutting down server")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			logger.Error("graceful shutdown", "error", err)
		}
	}()

	logger.Info("listening", "addr", httpServer.Addr)
	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("listen and serve: %w", err)
	}

	<-done
	logger.Info("server stopped")
	return nil
}

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	if err := run(ctx, logger); err != nil {
		logger.Error("run", "error", err)
		os.Exit(1)
	}
}
