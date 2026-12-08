package http

type EmbedRequest struct {
	Text string `json:"text"`
}

type EmbedResponse struct {
	Embedding  []float32 `json:"embedding"`
	Dimensions int       `json:"dimensions"`
}
