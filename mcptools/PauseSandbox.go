package mcptools

import "github.com/mark3labs/mcp-go/mcp"

// Input Schema for the PauseSandbox tool
const pauseSandboxInputSchema = `{
  "properties": {
    "id": { "description": "Sandbox identifier (sb-<ulid>).", "type": "string" }
  },
  "required": ["id"],
  "type": "object"
}`

// NewPauseSandboxMCPTool creates the MCP Tool instance for PauseSandbox
func NewPauseSandboxMCPTool() mcp.Tool {
	return mcp.NewToolWithRawSchema(
		"PauseSandbox",
		"Pause a running sandbox. Memory and disk are kept, and it can be resumed or forked later.",
		[]byte(pauseSandboxInputSchema),
	)
}
