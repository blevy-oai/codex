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
	stream, err := thread.RunStreamed(context.Background(), codex.TextInput("Stream events for a quick status check."), nil)
	if err != nil {
		log.Fatal(err)
	}

	for ev := range stream.Events {
		fmt.Println(ev.Type)
	}
	if err := stream.Wait(); err != nil {
		log.Fatal(err)
	}
}
