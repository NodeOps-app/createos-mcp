package mcptools

import "github.com/mark3labs/mcp-go/mcp"

// Input Schema for the WriteSandboxFile tool
const writeSandboxFileInputSchema = `{
  "properties": {
    "id": { "description": "Sandbox identifier (sb-<ulid>).", "type": "string" },
    "path": { "description": "Absolute path inside the sandbox, for example /workspace/main.py. Parent directories are created.", "type": "string" },
    "content": { "description": "File content.", "type": "string" },
    "encoding": { "description": "utf8 (default) or base64 for binary content.", "enum": ["utf8", "base64"], "type": "string" }
  },
  "required": ["id", "path", "content"],
  "type": "object"
}`

// NewWriteSandboxFileMCPTool creates the MCP Tool instance for WriteSandboxFile
func NewWriteSandboxFileMCPTool() mcp.Tool {
	return mcp.NewToolWithRawSchema(
		"WriteSandboxFile",
		"Write a file inside a sandbox, replacing it if it exists.",
		[]byte(writeSandboxFileInputSchema),
	)
}
