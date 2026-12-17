// Package http exposes the document use cases over HTTP.
package http

import (
	"log/slog"
	"net/http"

	"github.com/will-steinleitner/cairn/backend/internal/document/application"
)

// AddDocumentRoute registers the document routes on mux.
func AddDocumentRoute(mux *http.ServeMux, logger *slog.Logger, service *application.DocumentService) {
	mux.Handle(http.MethodPost+" /documents", handleCreateDocument(logger, service))
	mux.Handle(http.MethodGet+" /documents", handleSearchDocuments(logger, service))
}
