package main

import (
	"testing"

	"github.com/mark3labs/mcp-go/server"
)

func checkAnnotations(t *testing.T, s *server.MCPServer, wantCount int) {
	t.Helper()
	tools := s.ListTools()
	if len(tools) != wantCount {
		t.Fatalf("got %d tools, want %d", len(tools), wantCount)
	}
	for name, st := range tools {
		a := st.Tool.Annotations
		if a.Title == "" {
			t.Errorf("%s: missing title", name)
		}
		if a.ReadOnlyHint == nil || a.DestructiveHint == nil || a.OpenWorldHint == nil {
			t.Errorf("%s: missing hint", name)
			continue
		}
		if *a.ReadOnlyHint && *a.DestructiveHint {
			t.Errorf("%s: read-only and destructive at once", name)
		}
		if len(name) >= 64 {
			t.Errorf("%s: name is 64 characters or more", name)
		}
	}
}

func TestFullServerAnnotations(t *testing.T) {
	checkAnnotations(t, NewMCPServer(), 105)
}

func TestSandboxServerAnnotations(t *testing.T) {
	s := NewSandboxMCPServer()
	checkAnnotations(t, s, len(sandboxTools()))

	cases := map[string][2]bool{ // name: {readOnly, destructive}
		"list_sandboxes":         {true, false},
		"read_file_from_sandbox": {true, false},
		"create_sandbox":         {false, false},
		"pause_sandbox":          {false, false},
		"run_command_in_sandbox": {false, true},
		"set_sandbox_egress":     {false, true},
		"delete_sandbox":         {false, true},
	}
	for name, want := range cases {
		st := s.GetTool(name)
		if st == nil {
			t.Fatalf("%s not registered", name)
		}
		a := st.Tool.Annotations
		if *a.ReadOnlyHint != want[0] || *a.DestructiveHint != want[1] {
			t.Errorf("%s: readOnly=%v destructive=%v, want %v %v", name, *a.ReadOnlyHint, *a.DestructiveHint, want[0], want[1])
		}
	}
}

func TestTitleFromName(t *testing.T) {
	for in, want := range map[string]string{
		"AttachSandboxDisk": "Attach sandbox disk",
		"CreateAPIKey":      "Create API key",
		"ListAPIKeys":       "List API keys",
	} {
		if got := titleFromName(in); got != want {
			t.Errorf("titleFromName(%q) = %q, want %q", in, got, want)
		}
	}
}
