package mcputils

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NodeOps-app/createos-mcp/config"
	"github.com/NodeOps-app/createos-mcp/pkg/requestid"
)

func TestClientsUseCreateOSMCPUserAgent(t *testing.T) {
	previousConfig := config.Cfg
	config.Cfg = &config.Config{
		APIBaseUrl:        "https://api.example.com",
		SandboxAPIBaseUrl: "https://sandbox.example.com",
	}
	defer func() { config.Cfg = previousConfig }()

	if got := Client().Header.Get("User-Agent"); got != userAgent {
		t.Errorf("API client User-Agent = %q, want %q", got, userAgent)
	}

	sandboxClient, err := SandboxClient()
	if err != nil {
		t.Fatalf("SandboxClient returned error: %v", err)
	}
	if got := sandboxClient.Header.Get("User-Agent"); got != userAgent {
		t.Errorf("sandbox client User-Agent = %q, want %q", got, userAgent)
	}
}

func TestSandboxPutAndFilePropagateRequestHeaders(t *testing.T) {
	requests := make(chan *http.Request, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests <- r.Clone(r.Context())
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	previousConfig := config.Cfg
	config.Cfg = &config.Config{SandboxAPIBaseUrl: server.URL}
	defer func() { config.Cfg = previousConfig }()

	ctx := requestid.WithContext(context.Background(), "request-123")
	if _, err := SandboxPut(ctx, "/v1/sandboxes/sb-1/egress", map[string]interface{}{"egress": []string{}}, "api-key", "key"); err != nil {
		t.Fatalf("SandboxPut returned error: %v", err)
	}
	if _, err := SandboxFile(ctx, "sb-1", "/tmp/file", []byte("data"), "api-key", "key"); err != nil {
		t.Fatalf("SandboxFile returned error: %v", err)
	}

	for range 2 {
		request := <-requests
		if got := request.Header.Get(requestid.Header); got != "request-123" {
			t.Errorf("X-Request-ID = %q, want %q", got, "request-123")
		}
		if got := request.UserAgent(); got != userAgent {
			t.Errorf("User-Agent = %q, want %q", got, userAgent)
		}
		if got := request.Header.Get("X-Api-Key"); got != "key" {
			t.Errorf("X-Api-Key = %q, want %q", got, "key")
		}
	}
}
