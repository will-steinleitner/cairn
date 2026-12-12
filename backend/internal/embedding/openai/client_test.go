package openai

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
)

// nomic-embed-text-v1.5 returns 768 dimensions.
const wantDimensions = 768

// skipIfServerNotReady skips the test when llama.cpp is not running or still loading.
func skipIfServerNotReady(t *testing.T) {
	t.Helper()
	resp, err := http.Get(embeddingURL + "/health")
	if err != nil {
		t.Skip("embedding server not running on 127.0.0.1:8081")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Skipf("embedding server not ready: status %d", resp.StatusCode)
	}
}

func TestEmbedReturnsExpectedDimensions(t *testing.T) {
	t.Parallel()
	skipIfServerNotReady(t)

	client, err := NewClient()
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	vec, err := client.Embed(t.Context(), "cairn")
	if err != nil {
		t.Fatalf("Embed: %v", err)
	}
	if len(vec) != wantDimensions {
		t.Fatalf("len(vec) = %d, want %d", len(vec), wantDimensions)
	}
}

func TestEmbedSendsExpectedRequest(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want %s", r.Method, http.MethodPost)
		}
		if r.URL.Path != "/v1/embeddings" {
			t.Errorf("path = %s, want /v1/embeddings", r.URL.Path)
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("Content-Type = %q, want application/json", got)
		}

		var req embedRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode request: %v", err)
		}
		if req.Input != "cairn" {
			t.Errorf("Input = %q, want %q", req.Input, "cairn")
		}

		w.Write([]byte(`{"data":[{"embedding":[0.1,0.2]}]}`))
	}))
	defer srv.Close()

	client, err := NewClient()
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	client.base, _ = url.Parse(srv.URL)

	if _, err := client.Embed(t.Context(), "cairn"); err != nil {
		t.Fatalf("Embed: %v", err)
	}
}

func TestEmbed(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		handler http.HandlerFunc
		want    []float32
		wantErr string
	}{
		{
			name: "returns first embedding",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Write([]byte(`{"data":[{"embedding":[0.1,0.2,0.3]},{"embedding":[9,9,9]}]}`))
			},
			want: []float32{0.1, 0.2, 0.3},
		},
		{
			name: "empty data",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Write([]byte(`{"data":[]}`))
			},
			wantErr: "no embeddings",
		},
		{
			name: "bad status",
			handler: func(w http.ResponseWriter, r *http.Request) {
				http.Error(w, "model not loaded", http.StatusServiceUnavailable)
			},
			wantErr: "503 Service Unavailable: model not loaded",
		},
		{
			name: "invalid json",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Write([]byte("not json"))
			},
			wantErr: "decode response",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			srv := httptest.NewServer(tt.handler)
			defer srv.Close()

			client, err := NewClient()
			if err != nil {
				t.Fatalf("NewClient: %v", err)
			}
			client.base, _ = url.Parse(srv.URL)

			vec, err := client.Embed(t.Context(), "cairn")
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want error containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Embed: %v", err)
			}
			if !slices.Equal(vec, tt.want) {
				t.Fatalf("vec = %v, want %v", vec, tt.want)
			}
		})
	}
}
