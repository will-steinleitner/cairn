package http

import "github.com/will-steinleitner/cairn/backend/internal/document/domain"

// CreateDocumentRequest is the body of POST /documents.
type CreateDocumentRequest struct {
	Text string `json:"text"`
}

// DocumentResponse describes a stored document.
type DocumentResponse struct {
	UUID       string `json:"uuid"`
	Text       string `json:"text"`
	Dimensions int    `json:"dimensions"`
}

func newDocumentResponse(doc domain.Document) DocumentResponse {
	return DocumentResponse{
		UUID:       doc.UUID,
		Text:       doc.Text,
		Dimensions: len(doc.Embedding),
	}
}
