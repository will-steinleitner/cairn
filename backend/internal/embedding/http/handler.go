package http

import (
	"log/slog"
	"net/http"

	"github.com/will-steinleitner/cairn/backend/internal/embedding/application"
	"github.com/will-steinleitner/cairn/backend/internal/server"
)

func handleEmbed(logger *slog.Logger, service *application.EmbeddingService) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req, err := server.Decode[EmbedRequest](r)
		if err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}

		vec, err := service.Document(r.Context(), req.Text)
		if err != nil {
			logger.Error("embed text", "error", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		resp := EmbedResponse{Embedding: vec, Dimensions: len(vec)}
		if err := server.Encode(w, r, http.StatusOK, resp); err != nil {
			logger.Error("encode embed response", "error", err)
		}
	})
}
