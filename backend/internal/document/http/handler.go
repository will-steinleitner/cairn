// Package http exposes the document use cases over HTTP.
package http

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/will-steinleitner/cairn/backend/internal/document/application"
	"github.com/will-steinleitner/cairn/backend/internal/document/domain"
	"github.com/will-steinleitner/cairn/backend/internal/server"
)

func handleCreateDocument(logger *slog.Logger, service *application.DocumentService) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req, err := server.Decode[CreateDocumentRequest](r)
		if err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}

		doc, err := service.Create(r.Context(), req.Text)
		if errors.Is(err, domain.ErrEmptyText) {
			http.Error(w, "text must not be empty", http.StatusBadRequest)
			return
		}
		if err != nil {
			logger.Error("create document", "error", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		resp := newDocumentResponse(doc)

		if err := server.Encode(w, r, http.StatusCreated, resp); err != nil {
			logger.Error("encode document response", "error", err)
		}
	})
}

func handleSearchDocuments(logger *slog.Logger, service *application.DocumentService) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		results, err := service.Search(r.Context(), r.URL.Query().Get("query"))
		if errors.Is(err, domain.ErrEmptyQuery) {
			http.Error(w, "query must not be empty", http.StatusBadRequest)
			return
		}
		if err != nil {
			logger.Error("search documents", "error", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		resp := newSearchDocumentsResponse(results)

		if err := server.Encode(w, r, http.StatusOK, resp); err != nil {
			logger.Error("encode search response", "error", err)
		}
	})
}
