// Package application provides document application services.
package application

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/will-steinleitner/cairn/backend/internal/document/domain"
)

type Embedder interface {
	Document(ctx context.Context, text string) ([]float32, error)
}

type DocumentService struct {
	repo     domain.Repository
	embedder Embedder
}

func NewDocumentService(repo domain.Repository, embedder Embedder) *DocumentService {
	return &DocumentService{
		repo:     repo,
		embedder: embedder,
	}
}

// Create validates, embeds and stores a new document.
// It generates an ID for the document.
//
// It returns an error if the document is invalid, could not be embedded or could not be stored.
func (s *DocumentService) Create(ctx context.Context, text string) (domain.Document, error) {
	doc := domain.Document{Text: text}
	if err := doc.Validate(); err != nil {
		return domain.Document{}, err
	}

	embedding, err := s.embedder.Document(ctx, text)
	if err != nil {
		return domain.Document{}, fmt.Errorf("embed document: %w", err)
	}

	doc.UUID = uuid.New().String()
	doc.Embedding = embedding

	if err := s.repo.Save(ctx, doc); err != nil {
		return domain.Document{}, fmt.Errorf("save document: %w", err)
	}

	return doc, nil
}
