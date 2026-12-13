// Package main starts the cairn HTTP server.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	documentApp "github.com/will-steinleitner/cairn/backend/internal/document/application"
	documentHttp "github.com/will-steinleitner/cairn/backend/internal/document/http"
	documentMem "github.com/will-steinleitner/cairn/backend/internal/document/repository/memory"

	embeddingApp "github.com/will-steinleitner/cairn/backend/internal/embedding/application"
	embeddingHttp "github.com/will-steinleitner/cairn/backend/internal/embedding/http"
	"github.com/will-steinleitner/cairn/backend/internal/embedding/openai"
)

const (
	addr = "127.0.0.1:8090"
)

func run(ctx context.Context, logger *slog.Logger) error {
	client, err := openai.NewClient()
	if err != nil {
		return fmt.Errorf("new embedding client: %w", err)
	}

	embeddingService := embeddingApp.NewEmbeddingService(client)
	documentService := documentApp.NewDocumentService(documentMem.NewRepository(), embeddingService)

	rootMux := http.NewServeMux()

	apiMux := http.NewServeMux()
	embeddingHttp.AddEmbeddingRoute(apiMux, logger, embeddingService)
	documentHttp.AddDocumentRoute(apiMux, logger, documentService)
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
