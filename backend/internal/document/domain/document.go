// Package domain provides the document model.
package domain

import (
	"errors"
	"strings"
)

var ErrEmptyText = errors.New("document text is empty")

type Document struct {
	// UUID is the unique identifier of the document.
	UUID string

	// Text is the original content of the document.
	Text string

	// Embedding is the vector representation of Text,
	// as returned by the embedding model.
	Embedding []float32
}

// Validate checks whether the document can be stored.
//
// It returns ErrEmptyText if the document has no text.
func (d Document) Validate() error {
	if strings.TrimSpace(d.Text) == "" {
		return ErrEmptyText
	}
	return nil
}
