package handler

import (
	"context"
	"fmt"

	mcputils "github.com/NodeOps-app/createos-mcp/helpers"
	"github.com/mark3labs/mcp-go/mcp"
)

type GetSandboxProcessParams struct {
	ID        string `json:"id"`
	ProcessID string `json:"process_id"`
}

func GetSandboxProcessHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	authInfo, args, err := handleRequest(ctx, request)
	if err != nil {
		return nil, err
	}

	params, err := mcputils.ParamsParser[GetSandboxProcessParams](args)
	if err != nil {
		return nil, fmt.Errorf("failed to parse parameters: %w", err)
	}

	return makeSandboxGetRequest(fmt.Sprintf("/v1/sandboxes/%s/processes/%s", params.ID, params.ProcessID), nil, authInfo)
}
