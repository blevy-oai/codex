package codex

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type outputSchemaFile struct {
	path    string
	cleanup func() error
}

func createOutputSchemaFile(schema any) (outputSchemaFile, error) {
	if schema == nil {
		return outputSchemaFile{cleanup: func() error { return nil }}, nil
	}

	data, err := json.Marshal(schema)
	if err != nil {
		return outputSchemaFile{}, err
	}

	var probe map[string]any
	if err := json.Unmarshal(data, &probe); err != nil {
		return outputSchemaFile{}, err
	}
	if probe == nil {
		return outputSchemaFile{}, errors.New("output schema must be a JSON object")
	}

	dir, err := os.MkdirTemp("", "codex-output-schema-")
	if err != nil {
		return outputSchemaFile{}, err
	}
	schemaPath := filepath.Join(dir, "schema.json")
	cleanup := func() error {
		_ = os.RemoveAll(dir)
		return nil
	}

	if err := os.WriteFile(schemaPath, data, 0o600); err != nil {
		_ = cleanup()
		return outputSchemaFile{}, err
	}

	return outputSchemaFile{path: schemaPath, cleanup: cleanup}, nil
}
