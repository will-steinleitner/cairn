// Package memory provides an in-memory document repository.
package memory

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/will-steinleitner/cairn/backend/internal/document/domain"
)

// Repository stores documents in memory.
// All data is lost when the server stops.
type Repository struct {
	mu        sync.Mutex
	documents map[string]domain.Document
}

func NewRepository() *Repository {
	return &Repository{
		documents: make(map[string]domain.Document),
	}
}

// Save stores the document, replacing any document with the same ID.
func (r *Repository) Save(_ context.Context, doc domain.Document) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.documents[doc.UUID] = doc
	return nil
}

// Search returns up to opts.Limit documents that are most similar to opts.Embedding,
// sorted by score from highest to lowest.
//
// It returns ErrInvalidSearch if the embedding is empty or the limit is not positive.
func (r *Repository) Search(_ context.Context, opts domain.SearchOptions) ([]domain.SearchResult, error) {
	if len(opts.Embedding) == 0 || opts.Limit <= 0 {
		return nil, domain.ErrInvalidSearch
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	results := make([]domain.SearchResult, 0, len(r.documents))
	for _, doc := range r.documents {
		score, err := domain.CosineSimilarity(opts.Embedding, doc.Embedding)
		if err != nil {
			return nil, fmt.Errorf("score document %s: %w", doc.UUID, err)
		}
		results = append(results, domain.SearchResult{Document: doc, Score: score})
	}

	slices.SortFunc(results, func(a, b domain.SearchResult) int {
		return cmp.Compare(b.Score, a.Score) // highest first
	})

	if len(results) > opts.Limit {
		results = results[:opts.Limit]
	}

	return results, nil
}
