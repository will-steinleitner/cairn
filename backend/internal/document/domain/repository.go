package domain

import (
	"context"
	"errors"
)

var (
	ErrInvalidSearch = errors.New("invalid search options")
	ErrEmptyQuery    = errors.New("search query is empty")
)

type Repository interface {
	// queries
	Search(ctx context.Context, opts SearchOptions) ([]SearchResult, error)

	// commands
	Save(ctx context.Context, doc Document) error
}

// SearchOptions describes a similarity search.
type SearchOptions struct {
	Embedding []float32
	Limit     int
}

// SearchResult is a document that matches a similarity search,
// together with its score.
type SearchResult struct {
	Document Document
	Score    float32
}
