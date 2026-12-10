package mcputils

import (
	"testing"

	"github.com/NodeOps-app/createos-mcp/config"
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
