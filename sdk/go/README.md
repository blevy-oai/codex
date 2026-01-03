# Codex Go SDK

Embed the Codex agent in your Go workflows and apps.

The Go SDK wraps the `codex` CLI. It spawns the process and exchanges JSONL events over stdin/stdout.

## Quickstart

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/openai/codex/sdk/go"
)

func main() {
	client, err := codex.New(codex.CodexOptions{})
	if err != nil {
		log.Fatal(err)
	}

	thread := client.StartThread(nil)
	turn, err := thread.Run(context.Background(), codex.TextInput("Diagnose the test failure and propose a fix"), nil)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(turn.FinalResponse)
	fmt.Println(thread.ID())
}
```

You can also run the examples in `sdk/go/examples`:

- `go run ./examples/basic`
- `go run ./examples/streaming`
- `go run ./examples/structured_output`

## Streaming

```go
stream, err := thread.RunStreamed(ctx, codex.TextInput("Diagnose the test failure"), nil)
if err != nil {
	return err
}

for ev := range stream.Events {
	switch ev.Type {
	case "item.completed":
		// inspect ev.Item
	case "turn.completed":
		// inspect ev.Usage
	}
}

return stream.Wait()
```

## Structured output

Provide a JSON schema for a single turn via `TurnOptions.OutputSchema`.

```go
schema := map[string]any{
	"type": "object",
	"properties": map[string]any{
		"summary": map[string]any{"type": "string"},
	},
	"required":             []any{"summary"},
	"additionalProperties": false,
}

turn, err := thread.Run(ctx, codex.TextInput("Summarize repository status"), &codex.TurnOptions{
	OutputSchema: schema,
})
```
