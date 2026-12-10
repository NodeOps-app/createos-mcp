package handler

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/NodeOps-app/createos-mcp/config"
	"github.com/mark3labs/mcp-go/mcp"
)

func TestSandboxProcessHandlers(t *testing.T) {
	type receivedRequest struct {
		method string
		path   string
		query  map[string][]string
		header http.Header
		body   map[string]interface{}
	}

	received := make(chan receivedRequest, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bodyBytes, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read request body: %v", err)
		}
		var body map[string]interface{}
		if len(bodyBytes) > 0 && string(bodyBytes) != "null" {
			if err := json.Unmarshal(bodyBytes, &body); err != nil {
				t.Errorf("decode request body: %v", err)
			}
		}
		received <- receivedRequest{
			method: r.Method,
			path:   r.URL.Path,
			query:  r.URL.Query(),
			header: r.Header.Clone(),
			body:   body,
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	previousConfig := config.Cfg
	config.Cfg = &config.Config{SandboxAPIBaseUrl: server.URL}
	defer func() { config.Cfg = previousConfig }()

	tests := []struct {
		name      string
		handler   func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error)
		arguments map[string]interface{}
		method    string
		path      string
		query     map[string][]string
		body      map[string]interface{}
	}{
		{
			name: "create", handler: CreateSandboxProcessHandler,
			arguments: map[string]interface{}{"id": "sb-1", "body": map[string]interface{}{"cmd": "sleep", "args": []string{"10"}}},
			method:    http.MethodPost, path: "/v1/sandboxes/sb-1/processes",
			body: map[string]interface{}{"cmd": "sleep", "args": []interface{}{"10"}},
		},
		{
			name: "list", handler: ListSandboxProcessesHandler,
			arguments: map[string]interface{}{"id": "sb-1"},
			method:    http.MethodGet, path: "/v1/sandboxes/sb-1/processes",
		},
		{
			name: "get", handler: GetSandboxProcessHandler,
			arguments: map[string]interface{}{"id": "sb-1", "process_id": "proc-1"},
			method:    http.MethodGet, path: "/v1/sandboxes/sb-1/processes/proc-1",
		},
		{
			name: "input", handler: WriteSandboxProcessInputHandler,
			arguments: map[string]interface{}{"id": "sb-1", "process_id": "proc-1", "body": map[string]interface{}{"data_base64": "aGkK"}},
			method:    http.MethodPost, path: "/v1/sandboxes/sb-1/processes/proc-1/input",
			body: map[string]interface{}{"data_base64": "aGkK"},
		},
		{
			name: "close stdin", handler: CloseSandboxProcessStdinHandler,
			arguments: map[string]interface{}{"id": "sb-1", "process_id": "proc-1"},
			method:    http.MethodPost, path: "/v1/sandboxes/sb-1/processes/proc-1/stdin/close",
		},
		{
			name: "resize", handler: ResizeSandboxProcessPTYHandler,
			arguments: map[string]interface{}{"id": "sb-1", "process_id": "proc-1", "body": map[string]interface{}{"rows": 40, "cols": 120}},
			method:    http.MethodPost, path: "/v1/sandboxes/sb-1/processes/proc-1/resize",
			body: map[string]interface{}{"rows": float64(40), "cols": float64(120)},
		},
		{
			name: "signal", handler: SignalSandboxProcessHandler,
			arguments: map[string]interface{}{"id": "sb-1", "process_id": "proc-1", "body": map[string]interface{}{"signal": "SIGTERM"}},
			method:    http.MethodPost, path: "/v1/sandboxes/sb-1/processes/proc-1/signal",
			body: map[string]interface{}{"signal": "SIGTERM"},
		},
		{
			name: "wait", handler: WaitForSandboxProcessHandler,
			arguments: map[string]interface{}{"id": "sb-1", "process_id": "proc-1", "scope": "tree", "timeout_ms": 2500},
			method:    http.MethodGet, path: "/v1/sandboxes/sb-1/processes/proc-1/wait",
			query: map[string][]string{"scope": {"tree"}, "timeout_ms": {"2500"}},
		},
		{
			name: "terminate", handler: TerminateSandboxProcessHandler,
			arguments: map[string]interface{}{"id": "sb-1", "process_id": "proc-1", "grace_ms": 500},
			method:    http.MethodDelete, path: "/v1/sandboxes/sb-1/processes/proc-1",
			query: map[string][]string{"grace_ms": {"500"}},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := mcp.CallToolRequest{
				Header: http.Header{"X-Api-Key": []string{"test-key"}},
				Params: mcp.CallToolParams{Arguments: test.arguments},
			}
			result, err := test.handler(context.Background(), request)
			if err != nil {
				t.Fatalf("handler returned error: %v", err)
			}
			if len(result.Content) != 1 {
				t.Fatalf("got %d result content items, want 1", len(result.Content))
			}

			got := <-received
			if got.method != test.method || got.path != test.path {
				t.Errorf("got %s %s, want %s %s", got.method, got.path, test.method, test.path)
			}
			if got.header.Get("X-Api-Key") != "test-key" {
				t.Errorf("API key was not forwarded")
			}
			if !reflect.DeepEqual(got.query, test.query) && !(len(got.query) == 0 && len(test.query) == 0) {
				t.Errorf("got query %#v, want %#v", got.query, test.query)
			}
			if !reflect.DeepEqual(got.body, test.body) {
				t.Errorf("got body %#v, want %#v", got.body, test.body)
			}
		})
	}
}
