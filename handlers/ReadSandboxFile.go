package handler

import (
	"context"
	"encoding/base64"
	"fmt"
	"unicode/utf8"

	mcputils "github.com/NodeOps-app/createos-mcp/helpers"
	"github.com/mark3labs/mcp-go/mcp"
)

const maxSandboxFileReadBytes = 1 << 20

type ReadSandboxFileParams struct {
	ID   string `json:"id"`
	Path string `json:"path"`
}

func ReadSandboxFileHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	authInfo, args, err := handleRequest(ctx, request)
	if err != nil {
		return nil, err
	}

	params, err := mcputils.ParamsParser[ReadSandboxFileParams](args)
	if err != nil {
		return nil, fmt.Errorf("failed to parse parameters: %w", err)
	}
	if params.ID == "" {
		return nil, fmt.Errorf("id is required")
	}
	if params.Path == "" || params.Path[0] != '/' {
		return nil, fmt.Errorf("path must be absolute, for example /workspace/main.py")
	}

	resp, err := mcputils.SandboxFile(authInfo.Context, params.ID, params.Path, nil, authInfo.Method, authInfo.Value)
	if err != nil {
		return nil, err
	}
	data := resp.Body()
	if len(data) > maxSandboxFileReadBytes {
		return nil, fmt.Errorf("%s is %d bytes, over the 1 MiB read limit; run head or tail in the sandbox to read part of it", params.Path, len(data))
	}
	if utf8.Valid(data) {
		return mcp.NewToolResultText(string(data)), nil
	}
	return mcp.NewToolResultText("base64:" + base64.StdEncoding.EncodeToString(data)), nil
}
