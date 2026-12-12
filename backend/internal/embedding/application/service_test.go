package application

import (
	"errors"
	"syscall"
	"testing"

	"github.com/will-steinleitner/cairn/backend/internal/embedding/openai"
)

var clientTestEmbedding, _ = openai.NewClient()
var serviceTestEmbedding = NewEmbeddingService(clientTestEmbedding)

// nomic-embed-text-v1.5 returns 768 dimensions.
const wantDimensions = 768

// skipIfServerDown skips the test when llama.cpp is not running.
func skipIfServerDown(t *testing.T, err error) {
	t.Helper()
	if errors.Is(err, syscall.ECONNREFUSED) {
		t.Skip("embedding server not running on 127.0.0.1:8081")
	}
}

func TestDocument(t *testing.T) {
	t.Parallel()

	vec, err := serviceTestEmbedding.Document(t.Context(), "cairn")
	skipIfServerDown(t, err)
	if err != nil {
		t.Fatalf("Document: %v", err)
	}
	if len(vec) != wantDimensions {
		t.Fatalf("len(vec) = %d, want %d", len(vec), wantDimensions)
	}
}

func TestQuery(t *testing.T) {
	t.Parallel()

	vec, err := serviceTestEmbedding.Query(t.Context(), "cairn")
	skipIfServerDown(t, err)
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	if len(vec) != wantDimensions {
		t.Fatalf("len(vec) = %d, want %d", len(vec), wantDimensions)
	}
}
