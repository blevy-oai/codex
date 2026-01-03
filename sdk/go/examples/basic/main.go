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

	thread := client.StartThread(nil)
	turn, err := thread.Run(context.Background(), codex.TextInput("Hello from Go. Summarize this repository."), nil)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(turn.FinalResponse)
	fmt.Println("thread id:", thread.ID())
}
