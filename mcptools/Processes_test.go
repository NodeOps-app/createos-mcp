package mcptools

import (
	"encoding/json"
	"testing"
)

func TestSandboxProcessSchemasAreValidJSON(t *testing.T) {
	schemas := map[string]string{
		"create":    createSandboxProcessInputSchema,
		"get":       getSandboxProcessInputSchema,
		"list":      listSandboxProcessesInputSchema,
		"input":     writeSandboxProcessInputSchema,
		"close":     closeSandboxProcessStdinInputSchema,
		"resize":    resizeSandboxProcessPTYInputSchema,
		"signal":    signalSandboxProcessInputSchema,
		"wait":      waitForSandboxProcessInputSchema,
		"terminate": terminateSandboxProcessInputSchema,
	}

	for name, schema := range schemas {
		t.Run(name, func(t *testing.T) {
			if !json.Valid([]byte(schema)) {
				t.Fatalf("schema is not valid JSON: %s", schema)
			}
		})
	}
}
