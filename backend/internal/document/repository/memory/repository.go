// Package memory provides an in-memory document repository.
package memory

import (
	"context"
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
