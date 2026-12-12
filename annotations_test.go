package main

import (
	"encoding/json"
	"testing"

	"github.com/mark3labs/mcp-go/server"
)

func hasCmdProperty(value any) bool {
	switch value := value.(type) {
	case map[string]any:
		if properties, ok := value["properties"].(map[string]any); ok {
			if _, ok := properties["cmd"]; ok {
				return true
			}
		}
		for _, child := range value {
			if hasCmdProperty(child) {
				return true
			}
		}
	case []any:
		for _, child := range value {
			if hasCmdProperty(child) {
				return true
			}
		}
	}
	return false
}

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
		schema := st.Tool.RawInputSchema
		if schema == nil {
			var err error
			schema, err = json.Marshal(st.Tool.InputSchema)
			if err != nil {
				t.Errorf("%s: marshal input schema: %v", name, err)
				continue
			}
		}
		var input any
		if err := json.Unmarshal(schema, &input); err != nil {
			t.Errorf("%s: parse input schema: %v", name, err)
			continue
		}
		if hasCmdProperty(input) && !*a.DestructiveHint {
			t.Errorf("%s: takes a cmd but is not destructive", name)
		}
		if len(name) >= 64 {
			t.Errorf("%s: name is 64 characters or more", name)
		}
	}
}

func TestFullServerAnnotations(t *testing.T) {
	checkAnnotations(t, NewMCPServer(), 114)

	cases := map[string][3]bool{ // name: {readOnly, destructive, openWorld}
		"WaitForSandboxProcess":    {true, false, false},
		"CloseSandboxProcessStdin": {false, true, false},
		"ResizeSandboxProcessPTY":  {false, true, false},
		"SignalSandboxProcess":     {false, true, false},
		"TerminateSandboxProcess":  {false, true, false},
		"CreateSandboxProcess":     {false, true, true},
		"WriteSandboxProcessInput": {false, true, true},
	}
	server := NewMCPServer()
	for name, want := range cases {
		st := server.GetTool(name)
		if st == nil {
			t.Fatalf("%s not registered", name)
		}
		a := st.Tool.Annotations
		if *a.ReadOnlyHint != want[0] || *a.DestructiveHint != want[1] || *a.OpenWorldHint != want[2] {
			t.Errorf("%s: readOnly=%v destructive=%v openWorld=%v, want %v %v %v", name, *a.ReadOnlyHint, *a.DestructiveHint, *a.OpenWorldHint, want[0], want[1], want[2])
		}
	}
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
