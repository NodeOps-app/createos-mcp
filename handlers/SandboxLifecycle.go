package handler

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/url"
	"unicode/utf8"

	mcputils "github.com/NodeOps-app/createos-mcp/helpers"
	"github.com/mark3labs/mcp-go/mcp"
)

const maxSandboxFileReadBytes = 1 << 20

type sandboxIDParams struct {
	ID   string                 `json:"id"`
	Body map[string]interface{} `json:"body"`
}

func parseSandboxID(ctx context.Context, request mcp.CallToolRequest) (*AuthInfo, *sandboxIDParams, error) {
	authInfo, args, err := handleRequest(ctx, request)
	if err != nil {
		return nil, nil, err
	}
	params, err := mcputils.ParamsParser[sandboxIDParams](args)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse parameters: %w", err)
	}
	if params.ID == "" {
		return nil, nil, fmt.Errorf("id is required")
	}
	return authInfo, params, nil
}

func sandboxPath(id, suffix string) string {
	return fmt.Sprintf("/v1/sandboxes/%s%s", url.PathEscape(id), suffix)
}

func sandboxAction(action string) func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		authInfo, params, err := parseSandboxID(ctx, request)
		if err != nil {
			return nil, err
		}
		body := params.Body
		if body == nil {
			body = map[string]interface{}{}
		}
		return makeSandboxPostRequest(sandboxPath(params.ID, "/"+action), body, authInfo)
	}
}

var (
	PauseSandboxHandler  = sandboxAction("pause")
	ResumeSandboxHandler = sandboxAction("resume")
	ForkSandboxHandler   = sandboxAction("fork")
)

func GetSandboxEgressHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	authInfo, params, err := parseSandboxID(ctx, request)
	if err != nil {
		return nil, err
	}
	return makeSandboxGetRequest(sandboxPath(params.ID, "/egress"), nil, authInfo)
}

type setSandboxEgressParams struct {
	ID     string   `json:"id"`
	Egress []string `json:"egress"`
}

func SetSandboxEgressHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	authInfo, args, err := handleRequest(ctx, request)
	if err != nil {
		return nil, err
	}
	params, err := mcputils.ParamsParser[setSandboxEgressParams](args)
	if err != nil {
		return nil, fmt.Errorf("failed to parse parameters: %w", err)
	}
	if params.ID == "" {
		return nil, fmt.Errorf("id is required")
	}
	egress := params.Egress
	if egress == nil {
		egress = []string{}
	}
	resp, err := mcputils.SandboxPut(sandboxPath(params.ID, "/egress"), map[string]interface{}{"egress": egress}, authInfo.Method, authInfo.Value)
	if err != nil {
		return nil, err
	}
	return mcp.NewToolResultText(string(resp.Body())), nil
}

type sandboxFileParams struct {
	ID       string `json:"id"`
	Path     string `json:"path"`
	Content  string `json:"content"`
	Encoding string `json:"encoding"`
}

func parseSandboxFile(ctx context.Context, request mcp.CallToolRequest) (*AuthInfo, *sandboxFileParams, error) {
	authInfo, args, err := handleRequest(ctx, request)
	if err != nil {
		return nil, nil, err
	}
	params, err := mcputils.ParamsParser[sandboxFileParams](args)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse parameters: %w", err)
	}
	if params.ID == "" || params.Path == "" {
		return nil, nil, fmt.Errorf("id and path are required")
	}
	if params.Path[0] != '/' {
		return nil, nil, fmt.Errorf("path must be absolute, for example /workspace/main.py")
	}
	return authInfo, params, nil
}

func WriteSandboxFileHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	authInfo, params, err := parseSandboxFile(ctx, request)
	if err != nil {
		return nil, err
	}
	data := []byte(params.Content)
	if params.Encoding == "base64" {
		if data, err = base64.StdEncoding.DecodeString(params.Content); err != nil {
			return nil, fmt.Errorf("content is not valid base64: %w", err)
		}
	}
	if _, err := mcputils.SandboxFile(params.ID, params.Path, data, authInfo.Method, authInfo.Value); err != nil {
		return nil, err
	}
	return mcp.NewToolResultText(fmt.Sprintf("Wrote %d bytes to %s", len(data), params.Path)), nil
}

func ReadSandboxFileHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	authInfo, params, err := parseSandboxFile(ctx, request)
	if err != nil {
		return nil, err
	}
	resp, err := mcputils.SandboxFile(params.ID, params.Path, nil, authInfo.Method, authInfo.Value)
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

func ListSandboxShapesHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	authInfo, err := GetAuthInfo(ctx, request)
	if err != nil {
		return nil, err
	}
	return makeSandboxGetRequest("/v1/shapes", nil, authInfo)
}

func ListSandboxImagesHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	authInfo, err := GetAuthInfo(ctx, request)
	if err != nil {
		return nil, err
	}
	return makeSandboxGetRequest("/v1/rootfs", nil, authInfo)
}
