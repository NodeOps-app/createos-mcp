package mcptools

import "github.com/mark3labs/mcp-go/mcp"

// Input Schema for the ListSandboxProcesses tool
const listSandboxProcessesInputSchema = `{
  "properties": {
    "id": {
      "description": "Sandbox identifier.",
      "type": "string"
    }
  },
  "required": ["id"],
  "type": "object"
}`

// NewListSandboxProcessesMCPTool creates the MCP Tool instance for ListSandboxProcesses
func NewListSandboxProcessesMCPTool() mcp.Tool {
	return mcp.NewToolWithRawSchema(
		"ListSandboxProcesses",
		"List managed processes and PTYs in a sandbox.",
		[]byte(listSandboxProcessesInputSchema),
	)
}
