package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NodeOps-app/createos-mcp/config"
)

func TestOAuthDiscoveryUsesCanonicalIssuer(t *testing.T) {
	previous := config.Cfg
	t.Cleanup(func() { config.Cfg = previous })
	const issuer = "https://id.example.test/"
	config.Cfg = &config.Config{
		BaseURL:                       "https://mcp.example.test",
		AuthorizationServerUrl:        issuer,
		AuthorizationEndpoint:         issuer + "oauth2/auth",
		TokenEndpoint:                 issuer + "oauth2/token",
		CodeChallengeMethodsSupported: []string{"S256"},
	}
	prmResponse := httptest.NewRecorder()
	prmMetadataHandler().ServeHTTP(prmResponse,
		httptest.NewRequest(http.MethodGet, "https://mcp.example.test/.well-known/oauth-protected-resource", nil))
	var prm PRMMetadata
	if err := json.Unmarshal(prmResponse.Body.Bytes(), &prm); err != nil {
		t.Fatal(err)
	}
	if prmResponse.Code != http.StatusOK || prm.Resource != config.Cfg.BaseURL ||
		len(prm.AuthorizationServers) != 1 || prm.AuthorizationServers[0] != issuer {
		t.Fatalf("unexpected protected resource metadata: %+v", prm)
	}
	asResponse := httptest.NewRecorder()
	oauthAuthorizationServerHandler().ServeHTTP(asResponse,
		httptest.NewRequest(http.MethodGet, issuer+".well-known/oauth-authorization-server", nil))
	var metadata OAuthAuthorizationServerMetadata
	if err := json.Unmarshal(asResponse.Body.Bytes(), &metadata); err != nil {
		t.Fatal(err)
	}
	if asResponse.Code != http.StatusOK || metadata.Issuer != prm.AuthorizationServers[0] {
		t.Fatalf("discovered issuer %q does not match advertised issuer %q", metadata.Issuer, prm.AuthorizationServers[0])
	}
	if metadata.RegistrationEndpoint != issuer+"register" ||
		metadata.AuthorizationEndpoint != config.Cfg.AuthorizationEndpoint ||
		metadata.TokenEndpoint != config.Cfg.TokenEndpoint {
		t.Fatalf("unexpected OAuth endpoints: %+v", metadata)
	}
}
