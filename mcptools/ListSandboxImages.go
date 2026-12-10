package mcptools

import "github.com/mark3labs/mcp-go/mcp"

// Input Schema for the ListSandboxImages tool
const listSandboxImagesInputSchema = `{ "properties": {}, "type": "object" }`

// NewListSandboxImagesMCPTool creates the MCP Tool instance for ListSandboxImages
func NewListSandboxImagesMCPTool() mcp.Tool {
	return mcp.NewToolWithRawSchema(
		"ListSandboxImages",
		"List the base images you can pass as rootfs when creating a sandbox.",
		[]byte(listSandboxImagesInputSchema),
	)
}
