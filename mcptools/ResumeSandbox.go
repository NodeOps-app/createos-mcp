package mcptools

import "github.com/mark3labs/mcp-go/mcp"

// Input Schema for the ResumeSandbox tool
const resumeSandboxInputSchema = `{
  "properties": {
    "id": { "description": "Sandbox identifier (sb-<ulid>).", "type": "string" }
  },
  "required": ["id"],
  "type": "object"
}`

// NewResumeSandboxMCPTool creates the MCP Tool instance for ResumeSandbox
func NewResumeSandboxMCPTool() mcp.Tool {
	return mcp.NewToolWithRawSchema(
		"ResumeSandbox",
		"Resume a paused sandbox from where it stopped. The call returns before the sandbox is running; poll the sandbox until its status is running.",
		[]byte(resumeSandboxInputSchema),
	)
}
