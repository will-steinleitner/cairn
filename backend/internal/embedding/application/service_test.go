package application

import (
	"net/http"
	"testing"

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

func TestDocumentReturnsExpectedDimensions(t *testing.T) {
	t.Parallel()
	skipIfServerNotReady(t)

	client, err := openai.NewClient()
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	service := NewEmbeddingService(client)

	vec, err := service.Document(t.Context(), "cairn")
	if err != nil {
		t.Fatalf("Document: %v", err)
	}
	if len(vec) != wantDimensions {
		t.Fatalf("len(vec) = %d, want %d", len(vec), wantDimensions)
	}
}

func TestQueryReturnsExpectedDimensions(t *testing.T) {
	t.Parallel()
	skipIfServerNotReady(t)

	client, err := openai.NewClient()
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	service := NewEmbeddingService(client)

	vec, err := service.Query(t.Context(), "cairn")
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	if len(vec) != wantDimensions {
		t.Fatalf("len(vec) = %d, want %d", len(vec), wantDimensions)
	}
}
