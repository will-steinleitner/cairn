package http

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/will-steinleitner/cairn/backend/internal/embedding/application"
	"github.com/will-steinleitner/cairn/backend/internal/embedding/openai"
)

// nomic-embed-text-v1.5 returns 768 dimensions.
const wantDimensions = 768

// skipIfServerNotReady skips the test when llama.cpp is not running or still loading.
func skipIfServerNotReady(t *testing.T) {
	t.Helper()
	resp, err := http.Get("http://127.0.0.1:8081/health")
	if err != nil {
		t.Skip("embedding server not running on 127.0.0.1:8081")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Skipf("embedding server not ready: status %d", resp.StatusCode)
	}
}

func TestHandleEmbedReturnsExpectedDimensions(t *testing.T) {
	t.Parallel()
	skipIfServerNotReady(t)

	client, err := openai.NewClient()
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	service := application.NewEmbeddingService(client)
	logger := slog.New(slog.DiscardHandler)

	req := httptest.NewRequest(http.MethodPost, "/embed", strings.NewReader(`{"text":"cairn"}`))
	rec := httptest.NewRecorder()

	handleEmbed(logger, service).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var resp EmbedResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.Dimensions != wantDimensions {
		t.Fatalf("Dimensions = %d, want %d", resp.Dimensions, wantDimensions)
	}
}

func TestHandleEmbedRejectsInvalidBody(t *testing.T) {
	t.Parallel()

	client, err := openai.NewClient()
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	service := application.NewEmbeddingService(client)
	logger := slog.New(slog.DiscardHandler)

	req := httptest.NewRequest(http.MethodPost, "/embed", strings.NewReader("not json"))
	rec := httptest.NewRecorder()

	handleEmbed(logger, service).ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}
