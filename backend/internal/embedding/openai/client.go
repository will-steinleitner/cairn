// Package openai provides a client for OpenAI-compatible embedding APIs
// such as llama.cpp, Ollama or OpenAI itself.
// Inspired by https://github.com/ollama/ollama/blob/main/api/client.go
package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const (
	embeddingURL = "http://127.0.0.1:8081"
)

type Client struct {
	base *url.URL
	http *http.Client
}

func NewClient() (*Client, error) {
	base, err := url.Parse(embeddingURL)
	if err != nil {
		return nil, fmt.Errorf("parse embedding url: %w", err)
	}

	return &Client{
		base: base,
		http: &http.Client{Timeout: 30 * time.Second},
	}, nil
}

// Embed returns the embedding vector for the given text.
func (c *Client) Embed(ctx context.Context, text string) ([]float32, error) {
	var res embedResponse
	if err := c.do(ctx, http.MethodPost, "/v1/embeddings", embedRequest{Input: text}, &res); err != nil {
		return nil, err
	}
	if len(res.Data) == 0 {
		return nil, errors.New("response contains no embeddings")
	}
	return res.Data[0].Embedding, nil
}

// do sends reqData as JSON to path and decodes the JSON response into respData.
func (c *Client) do(ctx context.Context, method, path string, reqData, respData any) error {
	body, err := json.Marshal(reqData)
	if err != nil {
		return fmt.Errorf("encode request: %w", err)
	}

	endpoint := c.base.JoinPath(path)
	req, err := http.NewRequestWithContext(ctx, method, endpoint.String(), bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("unexpected status %s: %s", resp.Status, bytes.TrimSpace(msg))
	}

	if err := json.NewDecoder(resp.Body).Decode(respData); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}
