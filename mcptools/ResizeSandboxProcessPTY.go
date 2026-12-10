package mcptools

import "github.com/mark3labs/mcp-go/mcp"

// Input Schema for the ResizeSandboxProcessPTY tool
const resizeSandboxProcessPTYInputSchema = `{
  "properties": {
    "id": {
      "description": "Sandbox identifier.",
      "type": "string"
    },
    "process_id": {
      "description": "Managed PTY process identifier.",
      "type": "string"
    },
    "body": {
      "properties": {
        "rows": { "maximum": 65535, "minimum": 1, "type": "integer" },
        "cols": { "maximum": 65535, "minimum": 1, "type": "integer" }
      },
      "required": ["rows", "cols"],
      "type": "object"
    }
  },
  "required": ["id", "process_id", "body"],
  "type": "object"
}`

// NewResizeSandboxProcessPTYMCPTool creates the MCP Tool instance for ResizeSandboxProcessPTY
func NewResizeSandboxProcessPTYMCPTool() mcp.Tool {
	return mcp.NewToolWithRawSchema(
		"ResizeSandboxProcessPTY",
		"Resize a running managed PTY.",
		[]byte(resizeSandboxProcessPTYInputSchema),
	)
}
