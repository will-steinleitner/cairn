// Package http exposes the embedding use cases over HTTP.
package http

import (
	"log/slog"
	"net/http"

	"github.com/will-steinleitner/cairn/backend/internal/embedding/application"
)

// AddEmbeddingRoute registers the embedding routes on mux.
func AddEmbeddingRoute(mux *http.ServeMux, logger *slog.Logger, service *application.EmbeddingService) {
	mux.Handle(http.MethodPost+" /embed", handleEmbed(logger, service))
}
