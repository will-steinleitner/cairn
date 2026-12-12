// Package application contains the embedding use cases of cairn.
package application

import (
	"context"
	"fmt"

	"github.com/will-steinleitner/cairn/backend/internal/embedding/openai"
)

type EmbeddingService struct {
	client *openai.Client
}

func NewEmbeddingService(client *openai.Client) *EmbeddingService {
	return &EmbeddingService{
		client: client,
	}
}

const (
	documentPrefix = "search_document: "
	queryPrefix    = "search_query: "
)

// Document returns the embedding for a text that will be stored and searched.
func (s *EmbeddingService) Document(ctx context.Context, text string) ([]float32, error) {
	vec, err := s.client.Embed(ctx, documentPrefix+text)
	if err != nil {
		return nil, fmt.Errorf("embed document: %w", err)
	}
	return vec, nil
}

// Query returns the embedding for a search query.
func (s *EmbeddingService) Query(ctx context.Context, text string) ([]float32, error) {
	vec, err := s.client.Embed(ctx, queryPrefix+text)
	if err != nil {
		return nil, fmt.Errorf("embed query: %w", err)
	}
	return vec, nil
}
