package mcptools

import "github.com/mark3labs/mcp-go/mcp"

// Input Schema for the ForkSandbox tool
const forkSandboxInputSchema = `{
  "properties": {
    "id": { "description": "Id of the source sandbox. It must be paused.", "type": "string" },
    "body": {
      "properties": {
        "start_paused": { "description": "Keep the new sandbox paused instead of resuming it. Default false.", "type": "boolean" },
        "egress": { "description": "Outbound allowlist for the new sandbox, same format as set_sandbox_egress.", "items": { "type": "string" }, "type": "array" },
        "ingress_enabled": { "description": "Enable public ingress on the new sandbox.", "type": "boolean" },
        "envs": { "additionalProperties": { "type": "string" }, "description": "A nonempty map replaces the inherited environment. Omit to inherit.", "type": "object" }
      },
      "type": "object"
    }
  },
  "required": ["id"],
  "type": "object"
}`

// NewForkSandboxMCPTool creates the MCP Tool instance for ForkSandbox
func NewForkSandboxMCPTool() mcp.Tool {
	return mcp.NewToolWithRawSchema(
		"ForkSandbox",
		"Copy a paused sandbox into a new, independent sandbox with its own id. Attached disks are not copied.",
		[]byte(forkSandboxInputSchema),
	)
}
