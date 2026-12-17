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

// SearchDocumentsRequest is the body of POST /documents/search.
type SearchDocumentsRequest struct {
	Query string `json:"query"`
	Limit int    `json:"limit"`
}

// SearchDocumentsResponse is the result of a document search.
type SearchDocumentsResponse struct {
	Results []SearchResultResponse `json:"results"`
}

// SearchResultResponse describes one matching document.
type SearchResultResponse struct {
	UUID  string  `json:"uuid"`
	Text  string  `json:"text"`
	Score float32 `json:"score"`
}

func newSearchDocumentsResponse(results []domain.SearchResult) SearchDocumentsResponse {
	resp := SearchDocumentsResponse{
		Results: make([]SearchResultResponse, 0, len(results)),
	}
	for _, r := range results {
		resp.Results = append(resp.Results, SearchResultResponse{
			UUID:  r.Document.UUID,
			Text:  r.Document.Text,
			Score: r.Score,
		})
	}
	return resp
}
