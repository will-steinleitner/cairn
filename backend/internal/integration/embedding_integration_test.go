package integration

import (
	"net/http"
	"strings"
	"testing"

	embeddingHttp "github.com/will-steinleitner/cairn/backend/internal/embedding/http"
)

// nomic-embed-text-v1.5 returns 768 dimensions.
const wantDimensions = 768

func TestEmbedEndpoint(t *testing.T) {
	app := startApplication(t)

	tests := []struct {
		name               string
		body               string
		HTTPStatusCode     int
		expectedDimensions int
	}{
		{
			name:               "valid text",
			body:               `{"text":"cairn"}`,
			HTTPStatusCode:     http.StatusOK,
			expectedDimensions: wantDimensions,
		},
		{
			name:           "invalid json",
			body:           "not json",
			HTTPStatusCode: http.StatusBadRequest,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			requireEmbeddingServer(t)

			headers := map[string]string{"Content-Type": "application/json"}
			resp := app.doRequest(t, http.MethodPost, app.baseURL+"/api/embed", strings.NewReader(tc.body), headers)
			defer resp.Body.Close()

			assertStatusCode(t, resp, tc.HTTPStatusCode)

			if tc.HTTPStatusCode != http.StatusOK {
				return
			}

			var body embeddingHttp.EmbedResponse
			decodeJSON(t, resp, &body)

			if body.Dimensions != tc.expectedDimensions {
				t.Fatalf("expected %d dimensions, got %d", tc.expectedDimensions, body.Dimensions)
			}
		})
	}
}

func requireEmbeddingServer(t *testing.T) {
	t.Helper()
	resp, err := http.Get("http://127.0.0.1:8081/health")
	if err != nil {
		t.Fatalf("embedding server not running on 127.0.0.1:8081: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("embedding server not ready: status %d", resp.StatusCode)
	}
}
