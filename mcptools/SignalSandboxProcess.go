package mcptools

import "github.com/mark3labs/mcp-go/mcp"

// Input Schema for the SignalSandboxProcess tool
const signalSandboxProcessInputSchema = `{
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
        "signal": {
          "description": "Signal sent to the process group or PTY foreground group.",
          "enum": ["SIGHUP", "SIGINT", "SIGQUIT", "SIGKILL", "SIGTERM", "SIGUSR1", "SIGUSR2", "SIGWINCH"],
          "type": "string"
        }
      },
      "required": ["signal"],
      "type": "object"
    }
  },
  "required": ["id", "process_id", "body"],
  "type": "object"
}`

// NewSignalSandboxProcessMCPTool creates the MCP Tool instance for SignalSandboxProcess
func NewSignalSandboxProcessMCPTool() mcp.Tool {
	return mcp.NewToolWithRawSchema(
		"SignalSandboxProcess",
		"Send a signal to a managed process group or PTY foreground group.",
		[]byte(signalSandboxProcessInputSchema),
	)
}
