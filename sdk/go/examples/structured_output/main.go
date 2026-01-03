package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	codex "github.com/openai/codex/sdk/go"
)

func main() {
	var codexPath string
	flag.StringVar(&codexPath, "codex", "", "path to the codex executable (optional if codex is on PATH)")
	flag.Parse()

	client, err := codex.New(codex.CodexOptions{CodexPathOverride: codexPath})
	if err != nil {
		log.Fatal(err)
	}

	schema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"summary": map[string]any{"type": "string"},
			"status":  map[string]any{"type": "string", "enum": []any{"ok", "action_required"}},
		},
		"required":             []any{"summary", "status"},
		"additionalProperties": false,
	}

	thread := client.StartThread(nil)
	turn, err := thread.Run(context.Background(), codex.TextInput("Summarize repository status."), &codex.TurnOptions{
		OutputSchema: schema,
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(turn.FinalResponse)
}
