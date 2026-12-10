package mcptools

import "github.com/mark3labs/mcp-go/mcp"

// Input Schema for the ReadSandboxFile tool
const readSandboxFileInputSchema = `{
  "properties": {
    "id": { "description": "Sandbox identifier (sb-<ulid>).", "type": "string" },
    "path": { "description": "Absolute path of the file inside the sandbox.", "type": "string" }
  },
  "required": ["id", "path"],
  "type": "object"
}`

// NewReadSandboxFileMCPTool creates the MCP Tool instance for ReadSandboxFile
func NewReadSandboxFileMCPTool() mcp.Tool {
	return mcp.NewToolWithRawSchema(
		"ReadSandboxFile",
		"Read a file from inside a sandbox, up to 1 MiB. Binary files are returned as base64.",
		[]byte(readSandboxFileInputSchema),
	)
}
