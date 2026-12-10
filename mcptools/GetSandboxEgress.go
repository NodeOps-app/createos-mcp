package mcptools

import "github.com/mark3labs/mcp-go/mcp"

// Input Schema for the GetSandboxEgress tool
const getSandboxEgressInputSchema = `{
  "properties": {
    "id": { "description": "Sandbox identifier (sb-<ulid>).", "type": "string" }
  },
  "required": ["id"],
  "type": "object"
}`

// NewGetSandboxEgressMCPTool creates the MCP Tool instance for GetSandboxEgress
func NewGetSandboxEgressMCPTool() mcp.Tool {
	return mcp.NewToolWithRawSchema(
		"GetSandboxEgress",
		"Read the outbound network allowlist of a sandbox. An empty list means outbound traffic is open.",
		[]byte(getSandboxEgressInputSchema),
	)
}
