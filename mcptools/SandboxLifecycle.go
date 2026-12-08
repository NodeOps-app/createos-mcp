package mcptools

import "github.com/mark3labs/mcp-go/mcp"

// Tools added for the Sandbox endpoint (/sandbox/mcp). Each maps to one
// documented Sandbox REST call (https://createos.sh/docs/Sandbox/REST-API).

const sandboxIDOnlySchema = `{
  "properties": {
    "id": { "description": "Sandbox identifier (sb-<ulid>).", "type": "string" }
  },
  "required": ["id"],
  "type": "object"
}`

const forkSandboxInputSchema = `{
  "properties": {
    "id": { "description": "Id of the source sandbox. It must be paused.", "type": "string" },
    "body": {
      "properties": {
        "start_paused": { "description": "Keep the new sandbox paused instead of resuming it. Default false.", "type": "boolean" },
        "egress": { "description": "Outbound allowlist for the new sandbox, same format as set_sandbox_egress.", "items": { "type": "string" }, "type": "array" },
        "ingress_enabled": { "description": "Enable public ingress on the new sandbox.", "type": "boolean" },
        "envs": { "additionalProperties": { "type": "string" }, "description": "A nonempty map replaces the inherited environment. Omit to inherit.", "type": "object" }
      },
      "type": "object"
    }
  },
  "required": ["id"],
  "type": "object"
}`

const setSandboxEgressInputSchema = `{
  "properties": {
    "id": { "description": "Sandbox identifier (sb-<ulid>).", "type": "string" },
    "egress": {
      "description": "Replaces the outbound allowlist. Entries: host, host:port, *.host, ip, ip:port, cidr, cidr:port, or presets such as @pypi, @npm, @github. [] or [\"*\"] allows all outbound traffic. [\"@off\"] blocks all public egress and must be the only entry.",
      "items": { "type": "string" },
      "type": "array"
    }
  },
  "required": ["id", "egress"],
  "type": "object"
}`

const writeSandboxFileInputSchema = `{
  "properties": {
    "id": { "description": "Sandbox identifier (sb-<ulid>).", "type": "string" },
    "path": { "description": "Absolute path inside the sandbox, for example /workspace/main.py. Parent directories are created.", "type": "string" },
    "content": { "description": "File content.", "type": "string" },
    "encoding": { "description": "utf8 (default) or base64 for binary content.", "enum": ["utf8", "base64"], "type": "string" }
  },
  "required": ["id", "path", "content"],
  "type": "object"
}`

const readSandboxFileInputSchema = `{
  "properties": {
    "id": { "description": "Sandbox identifier (sb-<ulid>).", "type": "string" },
    "path": { "description": "Absolute path of the file inside the sandbox.", "type": "string" }
  },
  "required": ["id", "path"],
  "type": "object"
}`

const emptyInputSchema = `{ "properties": {}, "type": "object" }`

func NewPauseSandboxMCPTool() mcp.Tool {
	return mcp.NewToolWithRawSchema("PauseSandbox",
		"Pause a running sandbox. Memory and disk are kept, and it can be resumed or forked later.",
		[]byte(sandboxIDOnlySchema))
}

func NewResumeSandboxMCPTool() mcp.Tool {
	return mcp.NewToolWithRawSchema("ResumeSandbox",
		"Resume a paused sandbox from where it stopped. The call returns before the sandbox is running; poll the sandbox until its status is running.",
		[]byte(sandboxIDOnlySchema))
}

func NewForkSandboxMCPTool() mcp.Tool {
	return mcp.NewToolWithRawSchema("ForkSandbox",
		"Copy a paused sandbox into a new, independent sandbox with its own id. Attached disks are not copied.",
		[]byte(forkSandboxInputSchema))
}

func NewGetSandboxEgressMCPTool() mcp.Tool {
	return mcp.NewToolWithRawSchema("GetSandboxEgress",
		"Read the outbound network allowlist of a sandbox. An empty list means outbound traffic is open.",
		[]byte(sandboxIDOnlySchema))
}

func NewSetSandboxEgressMCPTool() mcp.Tool {
	return mcp.NewToolWithRawSchema("SetSandboxEgress",
		"Replace the outbound network allowlist of a sandbox without restarting it. Rules are enforced on the host, outside the sandbox.",
		[]byte(setSandboxEgressInputSchema))
}

func NewWriteSandboxFileMCPTool() mcp.Tool {
	return mcp.NewToolWithRawSchema("WriteSandboxFile",
		"Write a file inside a sandbox, replacing it if it exists.",
		[]byte(writeSandboxFileInputSchema))
}

func NewReadSandboxFileMCPTool() mcp.Tool {
	return mcp.NewToolWithRawSchema("ReadSandboxFile",
		"Read a file from inside a sandbox, up to 1 MiB. Binary files are returned as base64.",
		[]byte(readSandboxFileInputSchema))
}

func NewListSandboxShapesMCPTool() mcp.Tool {
	return mcp.NewToolWithRawSchema("ListSandboxShapes",
		"List the sandbox sizes (vCPU and memory) you can pass as shape when creating a sandbox.",
		[]byte(emptyInputSchema))
}

func NewListSandboxImagesMCPTool() mcp.Tool {
	return mcp.NewToolWithRawSchema("ListSandboxImages",
		"List the base images you can pass as rootfs when creating a sandbox.",
		[]byte(emptyInputSchema))
}
