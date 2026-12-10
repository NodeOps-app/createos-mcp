package handler

import (
	"context"
	"encoding/base64"
	"fmt"

	mcputils "github.com/NodeOps-app/createos-mcp/helpers"
	"github.com/mark3labs/mcp-go/mcp"
)

type WriteSandboxFileParams struct {
	ID       string `json:"id"`
	Path     string `json:"path"`
	Content  string `json:"content"`
	Encoding string `json:"encoding"`
}

func WriteSandboxFileHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	authInfo, args, err := handleRequest(ctx, request)
	if err != nil {
		return nil, err
	}

	params, err := mcputils.ParamsParser[WriteSandboxFileParams](args)
	if err != nil {
		return nil, fmt.Errorf("failed to parse parameters: %w", err)
	}
	if params.ID == "" {
		return nil, fmt.Errorf("id is required")
	}
	if params.Path == "" || params.Path[0] != '/' {
		return nil, fmt.Errorf("path must be absolute, for example /workspace/main.py")
	}

	data := []byte(params.Content)
	if params.Encoding == "base64" {
		if data, err = base64.StdEncoding.DecodeString(params.Content); err != nil {
			return nil, fmt.Errorf("content is not valid base64: %w", err)
		}
	}
	if _, err := mcputils.SandboxFile(authInfo.Context, params.ID, params.Path, data, authInfo.Method, authInfo.Value); err != nil {
		return nil, err
	}
	return mcp.NewToolResultText(fmt.Sprintf("Wrote %d bytes to %s", len(data), params.Path)), nil
}
