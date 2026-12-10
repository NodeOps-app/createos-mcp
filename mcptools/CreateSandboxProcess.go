package mcptools

import "github.com/mark3labs/mcp-go/mcp"

// Input Schema for the CreateSandboxProcess tool
const createSandboxProcessInputSchema = `{
  "properties": {
    "id": {
      "description": "Sandbox identifier.",
      "type": "string"
    },
    "body": {
      "properties": {
        "cmd": {
          "description": "Executable name or path. Required for pipe processes; omit to use the default shell for a PTY.",
          "type": "string"
        },
        "args": {
          "description": "Arguments passed directly to the executable without shell parsing.",
          "items": { "type": "string" },
          "type": "array"
        },
        "cwd": {
          "description": "Working directory inside the sandbox.",
          "type": "string"
        },
        "env": {
          "additionalProperties": { "type": "string" },
          "description": "Environment variables for the process.",
          "type": "object"
        },
        "pty": {
          "description": "Include this object to create a persistent PTY; omit it for separate stdin, stdout, and stderr pipes.",
          "properties": {
            "rows": { "default": 24, "maximum": 65535, "minimum": 1, "type": "integer" },
            "cols": { "default": 80, "maximum": 65535, "minimum": 1, "type": "integer" }
          },
          "type": ["object", "null"]
        }
      },
      "type": "object"
    }
  },
  "required": ["id", "body"],
  "type": "object"
}`

// NewCreateSandboxProcessMCPTool creates the MCP Tool instance for CreateSandboxProcess
func NewCreateSandboxProcessMCPTool() mcp.Tool {
	return mcp.NewToolWithRawSchema(
		"CreateSandboxProcess",
		"Create a persistent managed pipe or PTY process inside a running sandbox.",
		[]byte(createSandboxProcessInputSchema),
	)
}
