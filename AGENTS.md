# Repository Agent Guidelines

These instructions apply to the entire repository.

## Code organization

- Keep one MCP tool and one HTTP handler per endpoint.
- Put tool definitions in `mcptools/<ToolName>.go` and handlers in
  `handlers/<ToolName>.go`.
- Use PascalCase filenames that match the exported names, such as
  `NewPauseSandboxMCPTool`, `PauseSandboxHandler`, and `PauseSandboxParams`.
- Do not combine unrelated endpoints in category or lifecycle files. Move code
  into a shared helper only when multiple endpoints use it.
- Follow the patterns in neighboring files before introducing a new abstraction.

## API contracts

- Verify every tool schema against both the owning service's API schema and its
  route implementation. Match the HTTP method, path, query parameters, request
  body, defaults, limits, and response behavior.
- Describe parameters clearly. Mark required fields and preserve backend enums,
  formats, ranges, and defaults in the MCP schema.
- Use `sandbox_api_base_url` for sandbox routes. Use `api_base_url` for other
  CreateOS routes.
- Escape values interpolated into URL paths. Use typed parameter structs instead
  of unstructured maps for path and query inputs.
- Do not buffer an open-ended streaming response. Add purpose-built streaming
  support when an endpoint streams data.

## Handlers and outbound requests

- Start handlers with the repository's common request and authentication flow,
  such as `handleRequest` or `GetAuthInfo`.
- Parse inputs with the generic `ParamsParser`.
- Send requests through the shared `make*Request` or `makeSandbox*Request`
  helpers. Do not construct a separate HTTP client inside a handler.
- Pass `authInfo.Context` through direct helper calls. This preserves request
  cancellation and propagates `X-Request-ID`.
- Preserve authentication headers, `X-Request-ID`, and the `CreateOS-MCP`
  `User-Agent` on outbound requests.
- Wrap parsing and request errors with enough context to identify the failed
  operation. Keep error wording consistent with nearby handlers.

## Tool registration and annotations

- Register full-server tools through `addTool`, not `s.AddTool`, so standard
  annotations are applied.
- Give every tool a title and accurate `readOnlyHint`, `destructiveHint`,
  `idempotentHint`, and `openWorldHint` values.
- Add each new tool verb to `kindByVerb`. Add exceptional open-world behavior to
  the explicit override map.
- Add a tool to `sandboxTools` only when it should be exposed by the sandbox-only
  MCP endpoint. Full-server registration does not imply sandbox registration.

## Tests and verification

- Add handler tests that verify the HTTP method, path, query string, body,
  authentication, `User-Agent`, and `X-Request-ID` where applicable.
- Add schema tests for parameter names, types, required fields, enums, and
  constraints.
- Update the full-server tool-count and annotation tests when tools are added or
  removed.
- Format only the files changed for the task. Avoid repository-wide formatting
  that modifies unrelated code.
- Before committing Go changes, run:

  ```sh
  go test ./...
  go vet ./...
  git diff --check
  ```

## Change hygiene

- Keep changes scoped to the requested work. Preserve unrelated tracked and
  untracked files.
- When regenerating code from an API schema, preserve the one-file-per-endpoint
  layout and verify manual sandbox additions. Do not edit unrelated generated
  files.
- Use concise comments for contracts and non-obvious constraints. Do not restate
  what the code already says.
- Use focused commit messages that describe the behavior or convention changed.
