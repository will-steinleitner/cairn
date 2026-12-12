// Package integration contains all integration tests against the HTTP API.
package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	embeddingApp "github.com/will-steinleitner/cairn/backend/internal/embedding/application"
	embeddingHttp "github.com/will-steinleitner/cairn/backend/internal/embedding/http"
	"github.com/will-steinleitner/cairn/backend/internal/embedding/openai"
)

const clientTimeout = 30 * time.Second

type testApplication struct {
	baseURL string
	client  *http.Client
}

func startApplication(t *testing.T) testApplication {
	t.Helper()

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))

	embeddingClient, err := openai.NewClient()
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	embeddingService := embeddingApp.NewEmbeddingService(embeddingClient)

	root := http.NewServeMux()
	api := http.NewServeMux()
	embeddingHttp.AddEmbeddingRoute(api, logger, embeddingService)
	root.Handle("/api/", http.StripPrefix("/api", api))

	testServer := httptest.NewServer(root)
	t.Cleanup(testServer.Close)

	client := testServer.Client()
	client.Timeout = clientTimeout

	return testApplication{
		baseURL: testServer.URL,
		client:  client,
	}
}

// doRequest makes an HTTP request and returns the response.
// The caller is responsible for closing resp.Body.
func (a testApplication) doRequest(t *testing.T, method, endpoint string, body io.Reader, headers map[string]string) *http.Response {
	t.Helper()

	req, err := http.NewRequestWithContext(context.Background(), method, endpoint, body)
	if err != nil {
		t.Fatalf("failed to prepare request: %v", err)
	}

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	resp, err := a.client.Do(req)
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}

	return resp
}

// doPostRequest makes a POST request with JSON body and returns the response.
func (a testApplication) doPostRequest(t *testing.T, endpoint string, body any) *http.Response {
	t.Helper()

	jsonBody, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("failed to marshal request body: %v", err)
	}

	headers := map[string]string{"Content-Type": "application/json"}
	return a.doRequest(t, http.MethodPost, endpoint, bytes.NewBuffer(jsonBody), headers)
}
