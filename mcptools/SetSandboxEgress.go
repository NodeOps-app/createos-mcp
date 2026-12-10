package mcptools

import "github.com/mark3labs/mcp-go/mcp"

// Input Schema for the SetSandboxEgress tool
const setSandboxEgressInputSchema = `{
  "properties": {
    "id": { "description": "Sandbox identifier (sb-<ulid>).", "type": "string" },
    "egress": {
      "description": "Replaces the outbound allowlist. Entries: host, host:port, *.host, ip, ip:port, cidr, cidr:port, or presets such as @pypi, @npm, @github. [] or [\"*\"] allows all outbound traffic. [\"@off\"] blocks all public egress and must be the only entry.",
      "items": { "type": "string" },
      "type": "array"
    }
  },
  "required": ["id", "egress"],
  "type": "object"
}`

// NewSetSandboxEgressMCPTool creates the MCP Tool instance for SetSandboxEgress
func NewSetSandboxEgressMCPTool() mcp.Tool {
	return mcp.NewToolWithRawSchema(
		"SetSandboxEgress",
		"Replace the outbound network allowlist of a sandbox without restarting it. Rules are enforced on the host, outside the sandbox.",
		[]byte(setSandboxEgressInputSchema),
	)
}
