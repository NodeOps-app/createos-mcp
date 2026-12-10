package handler

import (
	"context"
	"fmt"
	"strconv"

	mcputils "github.com/NodeOps-app/createos-mcp/helpers"
	"github.com/mark3labs/mcp-go/mcp"
)

type WaitForSandboxProcessParams struct {
	ID        string  `json:"id"`
	ProcessID string  `json:"process_id"`
	Scope     *string `json:"scope"`
	TimeoutMS *int64  `json:"timeout_ms"`
}

func WaitForSandboxProcessHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	authInfo, args, err := handleRequest(ctx, request)
	if err != nil {
		return nil, err
	}

	params, err := mcputils.ParamsParser[WaitForSandboxProcessParams](args)
	if err != nil {
		return nil, fmt.Errorf("failed to parse parameters: %w", err)
	}

	queryParams := make(map[string]string)
	if params.Scope != nil {
		queryParams["scope"] = *params.Scope
	}
	if params.TimeoutMS != nil {
		queryParams["timeout_ms"] = strconv.FormatInt(*params.TimeoutMS, 10)
	}

	return makeSandboxGetRequest(fmt.Sprintf("/v1/sandboxes/%s/processes/%s/wait", params.ID, params.ProcessID), queryParams, authInfo)
}
