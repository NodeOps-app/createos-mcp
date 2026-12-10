package oauth

import "testing"

func TestOAuthClientUsesCreateOSMCPUserAgent(t *testing.T) {
	client := NewOAuthClient("https://api.example.com", "token")
	if got := client.Client.Header.Get("User-Agent"); got != userAgent {
		t.Errorf("OAuth client User-Agent = %q, want %q", got, userAgent)
	}
}
