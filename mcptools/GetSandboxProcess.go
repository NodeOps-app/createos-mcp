package mcptools

import "github.com/mark3labs/mcp-go/mcp"

// Input Schema for the GetSandboxProcess tool
const getSandboxProcessInputSchema = `{
  "properties": {
    "id": {
      "description": "Sandbox identifier.",
      "type": "string"
    },
    "process_id": {
      "description": "Managed process identifier returned by CreateSandboxProcess.",
      "type": "string"
    }
  },
  "required": ["id", "process_id"],
  "type": "object"
}`

// NewGetSandboxProcessMCPTool creates the MCP Tool instance for GetSandboxProcess
func NewGetSandboxProcessMCPTool() mcp.Tool {
	return mcp.NewToolWithRawSchema(
		"GetSandboxProcess",
		"Inspect a managed process or PTY, including state and retained output sequence metadata.",
		[]byte(getSandboxProcessInputSchema),
	)
}
