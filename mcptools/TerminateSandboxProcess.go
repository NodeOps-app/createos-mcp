package mcptools

import "github.com/mark3labs/mcp-go/mcp"

// Input Schema for the TerminateSandboxProcess tool
const terminateSandboxProcessInputSchema = `{
  "properties": {
    "id": {
      "description": "Sandbox identifier.",
      "type": "string"
    },
    "process_id": {
      "description": "Managed process identifier.",
      "type": "string"
    },
    "grace_ms": {
      "default": 1000,
      "description": "Grace period before the complete process tree is forcibly terminated.",
      "maximum": 60000,
      "minimum": 0,
      "type": "integer"
    }
  },
  "required": ["id", "process_id"],
  "type": "object"
}`

// NewTerminateSandboxProcessMCPTool creates the MCP Tool instance for TerminateSandboxProcess
func NewTerminateSandboxProcessMCPTool() mcp.Tool {
	return mcp.NewToolWithRawSchema(
		"TerminateSandboxProcess",
		"Terminate a complete managed process tree and return its final details.",
		[]byte(terminateSandboxProcessInputSchema),
	)
}
