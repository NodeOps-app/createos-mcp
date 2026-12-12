package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// toolKind groups tools by what they do to the user's account, which decides
// the MCP annotation hints. Directories (Claude, ChatGPT) require a title and an
// explicit readOnlyHint or destructiveHint on every tool.
type toolKind int

const (
	readOnly    toolKind = iota // reads state, changes nothing
	additive                    // creates or starts something, removes nothing
	destructive                 // deletes, overwrites, spends credits or runs arbitrary code
)

// Verb prefixes of the tool names registered in server.go. A name that matches
// none of them fails annotate(), so a new tool cannot ship unclassified.
var kindByVerb = []struct {
	verb string
	kind toolKind
}{
	// Before "Create": it starts a caller-chosen command, like Exec.
	{"CreateSandboxProcess", destructive},
	{"Get", readOnly}, {"List", readOnly}, {"Check", readOnly}, {"Download", readOnly}, {"Wait", readOnly},
	{"Create", additive}, {"Add", additive}, {"Attach", additive}, {"Assign", additive},
	{"Deploy", additive}, {"Trigger", additive}, {"Retrigger", additive},
	{"Wakeup", additive}, {"Upload", additive}, {"Unsuspend", additive},
	{"Install", additive}, {"Refresh", additive},
	{"Pause", additive}, {"Resume", additive}, {"Fork", additive},
	{"Read", readOnly}, {"Set", destructive}, {"Write", destructive},
	{"Delete", destructive}, {"Remove", destructive}, {"Revoke", destructive},
	{"Cancel", destructive}, {"Detach", destructive}, {"Suspend", destructive},
	{"Transfer", destructive}, {"Update", destructive}, {"Exec", destructive},
	{"Close", destructive}, {"Resize", destructive}, {"Signal", destructive}, {"Terminate", destructive},
	{"Buy", destructive},
}

// Tools that reach outside CreateOS: they run user code with network access or
// read from GitHub. Everything else only touches the user's CreateOS account.
var openWorldTools = map[string]bool{
	"ExecSandbox":                    true,
	"CreateSandboxProcess":           true,
	"WriteSandboxProcessInput":       true,
	"ForkSandbox":                    true,
	"ResumeSandbox":                  true,
	"CreateSandbox":                  true,
	"CreateDeployment":               true,
	"DeployProjectTemplateViaGithub": true,
	"GetGithubRepositoryContent":     true,
	"ListGithubRepositories":         true,
	"ListGithubRepositoryBranches":   true,
	"InstallGithubApp":               true,
}

func kindOf(name string) (toolKind, error) {
	for _, v := range kindByVerb {
		if strings.HasPrefix(name, v.verb) {
			return v.kind, nil
		}
	}
	return 0, fmt.Errorf("tool %q has no annotation rule; add its verb to kindByVerb", name)
}

var (
	acronymBoundary = regexp.MustCompile(`([A-Z]+)([A-Z][a-z])`)
	wordBoundary    = regexp.MustCompile(`([a-z0-9])([A-Z])`)
)

// titleFromName turns "AttachSandboxDisk" into "Attach sandbox disk" and keeps
// acronyms: "CreateAPIKey" becomes "Create API key".
func titleFromName(name string) string {
	spaced := wordBoundary.ReplaceAllString(acronymBoundary.ReplaceAllString(name, "$1 $2"), "$1 $2")
	words := strings.Fields(spaced)
	for i := 1; i < len(words); i++ {
		if words[i] != strings.ToUpper(words[i]) {
			words[i] = strings.ToLower(words[i])
		}
	}
	return strings.Join(words, " ")
}

// annotate sets title, readOnlyHint, destructiveHint, idempotentHint and
// openWorldHint from the tool's CamelCase name. Call it before renaming a tool
// for the Sandbox endpoint so the renamed tool keeps its class.
func annotate(t mcp.Tool, title string) (mcp.Tool, error) {
	kindName := t.Name
	kind, err := kindOf(kindName)
	if err != nil {
		return t, err
	}
	if title == "" {
		title = titleFromName(kindName)
	}
	t.Annotations = mcp.ToolAnnotation{
		Title:           title,
		ReadOnlyHint:    mcp.ToBoolPtr(kind == readOnly),
		DestructiveHint: mcp.ToBoolPtr(kind == destructive),
		IdempotentHint:  mcp.ToBoolPtr(kind == readOnly),
		OpenWorldHint:   mcp.ToBoolPtr(openWorldTools[kindName]),
	}
	return t, nil
}

// addTool registers a tool on the full server with annotations derived from its name.
func addTool(s *server.MCPServer, t mcp.Tool, h server.ToolHandlerFunc) {
	at, err := annotate(t, "")
	if err != nil {
		panic(err)
	}
	s.AddTool(at, h)
}
