package handler

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
)

func ListSandboxShapesHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	authInfo, err := GetAuthInfo(ctx, request)
	if err != nil {
		return nil, err
	}
	return makeSandboxGetRequest("/v1/shapes", nil, authInfo)
}
