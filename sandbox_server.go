package main

import (
	handler "github.com/NodeOps-app/createos-mcp/handlers"
	"github.com/NodeOps-app/createos-mcp/mcptools"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// sandboxTool is one tool on the Sandbox endpoint. Tools reuse the full
// server's definitions under names that match what people search for in
// assistant directories; title overrides the derived title where it reads badly.
type sandboxTool struct {
	name    string
	title   string
	tool    mcp.Tool
	handler server.ToolHandlerFunc
}

func sandboxTools() []sandboxTool {
	return []sandboxTool{
		{"create_sandbox", "Create sandbox", mcptools.NewCreateSandboxMCPTool(), handler.CreateSandboxHandler},
		{"list_sandboxes", "List sandboxes", mcptools.NewListSandboxesMCPTool(), handler.ListSandboxesHandler},
		{"get_sandbox", "Get sandbox", mcptools.NewGetSandboxMCPTool(), handler.GetSandboxHandler},
		{"update_sandbox", "Update sandbox settings", mcptools.NewUpdateSandboxMCPTool(), handler.UpdateSandboxHandler},
		{"run_command_in_sandbox", "Run command in sandbox", mcptools.NewExecSandboxMCPTool(), handler.ExecSandboxHandler},
		{"write_file_in_sandbox", "Write file in sandbox", mcptools.NewWriteSandboxFileMCPTool(), handler.WriteSandboxFileHandler},
		{"read_file_from_sandbox", "Read file from sandbox", mcptools.NewReadSandboxFileMCPTool(), handler.ReadSandboxFileHandler},
		{"pause_sandbox", "Pause sandbox", mcptools.NewPauseSandboxMCPTool(), handler.PauseSandboxHandler},
		{"resume_sandbox", "Resume sandbox", mcptools.NewResumeSandboxMCPTool(), handler.ResumeSandboxHandler},
		{"fork_sandbox", "Fork sandbox", mcptools.NewForkSandboxMCPTool(), handler.ForkSandboxHandler},
		{"get_sandbox_egress", "Get sandbox egress rules", mcptools.NewGetSandboxEgressMCPTool(), handler.GetSandboxEgressHandler},
		{"set_sandbox_egress", "Set sandbox egress rules", mcptools.NewSetSandboxEgressMCPTool(), handler.SetSandboxEgressHandler},
		{"list_sandbox_shapes", "List sandbox sizes", mcptools.NewListSandboxShapesMCPTool(), handler.ListSandboxShapesHandler},
		{"list_sandbox_images", "List sandbox images", mcptools.NewListSandboxImagesMCPTool(), handler.ListSandboxImagesHandler},
		{"delete_sandbox", "Delete sandbox", mcptools.NewDeleteSandboxMCPTool(), handler.DeleteSandboxHandler},
	}
}

// NewSandboxMCPServer returns the Sandbox-only server served at /sandbox/mcp.
func NewSandboxMCPServer() *server.MCPServer {
	s := server.NewMCPServer(
		"CreateOS Sandbox",
		"1.1.0",
		server.WithToolCapabilities(true),
		server.WithLogging(),
	)
	for _, st := range sandboxTools() {
		at, err := annotate(st.tool, st.tool.Name, st.title)
		if err != nil {
			panic(err)
		}
		at.Name = st.name
		s.AddTool(at, st.handler)
	}
	return s
}
