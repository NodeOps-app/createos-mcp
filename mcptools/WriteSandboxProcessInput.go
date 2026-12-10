package mcptools

import "github.com/mark3labs/mcp-go/mcp"

// Input Schema for the WriteSandboxProcessInput tool
const writeSandboxProcessInputSchema = `{
  "properties": {
    "id": {
      "description": "Sandbox identifier.",
      "type": "string"
    },
    "process_id": {
      "description": "Managed process identifier.",
      "type": "string"
    },
    "body": {
      "properties": {
        "data_base64": {
          "description": "Bytes to write, encoded as base64.",
          "type": "string"
        }
      },
      "required": ["data_base64"],
      "type": "object"
    }
  },
  "required": ["id", "process_id", "body"],
  "type": "object"
}`

// NewWriteSandboxProcessInputMCPTool creates the MCP Tool instance for WriteSandboxProcessInput
func NewWriteSandboxProcessInputMCPTool() mcp.Tool {
	return mcp.NewToolWithRawSchema(
		"WriteSandboxProcessInput",
		"Write base64-encoded bytes to a managed process stdin or PTY.",
		[]byte(writeSandboxProcessInputSchema),
	)
}
