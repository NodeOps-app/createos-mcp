package handler

import (
	"context"
	"fmt"

	mcputils "github.com/NodeOps-app/createos-mcp/helpers"
	"github.com/mark3labs/mcp-go/mcp"
)

type WriteSandboxProcessInputParams struct {
	ID        string                 `json:"id"`
	ProcessID string                 `json:"process_id"`
	Body      map[string]interface{} `json:"body"`
}

func WriteSandboxProcessInputHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	authInfo, args, err := handleRequest(ctx, request)
	if err != nil {
		return nil, err
	}

	params, err := mcputils.ParamsParser[WriteSandboxProcessInputParams](args)
	if err != nil {
		return nil, fmt.Errorf("failed to parse parameters: %w", err)
	}

	return makeSandboxPostRequest(fmt.Sprintf("/v1/sandboxes/%s/processes/%s/input", params.ID, params.ProcessID), params.Body, authInfo)
}
