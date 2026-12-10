package handler

import (
	"context"
	"fmt"

	mcputils "github.com/NodeOps-app/createos-mcp/helpers"
	"github.com/mark3labs/mcp-go/mcp"
)

type SetSandboxEgressParams struct {
	ID     string   `json:"id"`
	Egress []string `json:"egress"`
}

func SetSandboxEgressHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	authInfo, args, err := handleRequest(ctx, request)
	if err != nil {
		return nil, err
	}

	params, err := mcputils.ParamsParser[SetSandboxEgressParams](args)
	if err != nil {
		return nil, fmt.Errorf("failed to parse parameters: %w", err)
	}
	if params.ID == "" {
		return nil, fmt.Errorf("id is required")
	}
	if params.Egress == nil {
		params.Egress = []string{}
	}

	resp, err := mcputils.SandboxPut(authInfo.Context, sandboxPath(params.ID, "/egress"), map[string]interface{}{"egress": params.Egress}, authInfo.Method, authInfo.Value)
	if err != nil {
		return nil, err
	}
	return mcp.NewToolResultText(string(resp.Body())), nil
}
