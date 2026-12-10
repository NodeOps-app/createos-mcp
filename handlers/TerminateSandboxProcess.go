package handler

import (
	"context"
	"fmt"
	"strconv"

	mcputils "github.com/NodeOps-app/createos-mcp/helpers"
	"github.com/mark3labs/mcp-go/mcp"
)

type TerminateSandboxProcessParams struct {
	ID        string `json:"id"`
	ProcessID string `json:"process_id"`
	GraceMS   *int   `json:"grace_ms"`
}

func TerminateSandboxProcessHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	authInfo, args, err := handleRequest(ctx, request)
	if err != nil {
		return nil, err
	}

	params, err := mcputils.ParamsParser[TerminateSandboxProcessParams](args)
	if err != nil {
		return nil, fmt.Errorf("failed to parse parameters: %w", err)
	}

	queryParams := make(map[string]string)
	if params.GraceMS != nil {
		queryParams["grace_ms"] = strconv.Itoa(*params.GraceMS)
	}

	return makeSandboxDeleteRequestWithQuery(fmt.Sprintf("/v1/sandboxes/%s/processes/%s", params.ID, params.ProcessID), queryParams, authInfo)
}
