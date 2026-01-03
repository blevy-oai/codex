package codex

import (
	"os"
	"testing"
)

func TestCreateOutputSchemaFileRoundTripAndCleanup(t *testing.T) {
	schema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"answer": map[string]any{"type": "string"},
		},
		"required":             []any{"answer"},
		"additionalProperties": false,
	}

	f, err := createOutputSchemaFile(schema)
	if err != nil {
		t.Fatalf("createOutputSchemaFile returned error: %v", err)
	}
	if f.path == "" {
		t.Fatalf("schema path is empty")
	}
	if _, err := os.Stat(f.path); err != nil {
		t.Fatalf("expected schema file to exist: %v", err)
	}

	_ = f.cleanup()
	if _, err := os.Stat(f.path); err == nil {
		t.Fatalf("expected schema file to be removed")
	}
}
