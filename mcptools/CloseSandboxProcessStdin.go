package mcptools

import "github.com/mark3labs/mcp-go/mcp"

// Input Schema for the CloseSandboxProcessStdin tool
const closeSandboxProcessStdinInputSchema = `{
  "properties": {
    "id": {
      "description": "Sandbox identifier.",
      "type": "string"
    },
    "process_id": {
      "description": "Managed process identifier.",
      "type": "string"
    }
  },
  "required": ["id", "process_id"],
  "type": "object"
}`

// NewCloseSandboxProcessStdinMCPTool creates the MCP Tool instance for CloseSandboxProcessStdin
func NewCloseSandboxProcessStdinMCPTool() mcp.Tool {
	return mcp.NewToolWithRawSchema(
		"CloseSandboxProcessStdin",
		"Close stdin for a managed pipe process.",
		[]byte(closeSandboxProcessStdinInputSchema),
	)
}
