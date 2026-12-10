package mcptools

import "github.com/mark3labs/mcp-go/mcp"

// Input Schema for the ListSandboxShapes tool
const listSandboxShapesInputSchema = `{ "properties": {}, "type": "object" }`

// NewListSandboxShapesMCPTool creates the MCP Tool instance for ListSandboxShapes
func NewListSandboxShapesMCPTool() mcp.Tool {
	return mcp.NewToolWithRawSchema(
		"ListSandboxShapes",
		"List the sandbox sizes (vCPU and memory) you can pass as shape when creating a sandbox.",
		[]byte(listSandboxShapesInputSchema),
	)
}
