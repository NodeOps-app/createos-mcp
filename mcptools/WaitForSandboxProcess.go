package mcptools

import "github.com/mark3labs/mcp-go/mcp"

// Input Schema for the WaitForSandboxProcess tool
const waitForSandboxProcessInputSchema = `{
  "properties": {
    "id": {
      "description": "Sandbox identifier.",
      "type": "string"
    },
    "process_id": {
      "description": "Managed process identifier.",
      "type": "string"
    },
    "scope": {
      "default": "leader",
      "description": "Wait for the leader or the complete process tree.",
      "enum": ["leader", "tree"],
      "type": "string"
    },
    "timeout_ms": {
      "default": 30000,
      "description": "Maximum long-poll duration. Zero or omitted uses 30000 ms.",
      "maximum": 30000,
      "minimum": 0,
      "type": "integer"
    }
  },
  "required": ["id", "process_id"],
  "type": "object"
}`

// NewWaitForSandboxProcessMCPTool creates the MCP Tool instance for WaitForSandboxProcess
func NewWaitForSandboxProcessMCPTool() mcp.Tool {
	return mcp.NewToolWithRawSchema(
		"WaitForSandboxProcess",
		"Long-poll until a managed process leader or complete process tree exits.",
		[]byte(waitForSandboxProcessInputSchema),
	)
}
