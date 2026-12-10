package handler

import (
	"context"
	"fmt"

	mcputils "github.com/NodeOps-app/createos-mcp/helpers"
	"github.com/mark3labs/mcp-go/mcp"
)

type ForkSandboxParams struct {
	ID   string                 `json:"id"`
	Body map[string]interface{} `json:"body"`
}

func ForkSandboxHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	authInfo, args, err := handleRequest(ctx, request)
	if err != nil {
		return nil, err
	}

	params, err := mcputils.ParamsParser[ForkSandboxParams](args)
	if err != nil {
		return nil, fmt.Errorf("failed to parse parameters: %w", err)
	}
	if params.ID == "" {
		return nil, fmt.Errorf("id is required")
	}
	if params.Body == nil {
		params.Body = map[string]interface{}{}
	}

	return makeSandboxPostRequest(sandboxPath(params.ID, "/fork"), params.Body, authInfo)
}
