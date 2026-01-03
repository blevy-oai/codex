package codex

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
)

type Turn struct {
	Items         []ThreadItem
	FinalResponse string
	Usage         *Usage
}

type EventStream struct {
	Events <-chan ThreadEvent

	done chan struct{}
	err  error
	mu   sync.Mutex
}

func (s *EventStream) Wait() error {
	<-s.done
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.err
}

func (s *EventStream) setErr(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err == nil {
		s.err = err
	}
}

type Thread struct {
	exec    *CodexExec
	options CodexOptions

	mu            sync.Mutex
	id            string
	threadOptions ThreadOptions
}

func newThread(exec *CodexExec, options CodexOptions, threadOptions *ThreadOptions, id string) *Thread {
	var resolved ThreadOptions
	if threadOptions != nil {
		resolved = *threadOptions
	}
	return &Thread{
		exec:          exec,
		options:       options,
		id:            id,
		threadOptions: resolved,
	}
}

func (t *Thread) ID() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.id
}

func (t *Thread) RunStreamed(ctx context.Context, input Input, turnOptions *TurnOptions) (*EventStream, error) {
	var resolved TurnOptions
	if turnOptions != nil {
		resolved = *turnOptions
	}

	schema, err := createOutputSchemaFile(resolved.OutputSchema)
	if err != nil {
		return nil, err
	}

	prompt, images, err := normalizeInput(input)
	if err != nil {
		_ = schema.cleanup()
		return nil, err
	}

	t.mu.Lock()
	threadID := t.id
	t.mu.Unlock()

	args := codexExecArgs{
		Input:                 prompt,
		BaseURL:               t.options.BaseURL,
		APIKey:                t.options.APIKey,
		ThreadID:              threadID,
		Images:                images,
		Model:                 t.threadOptions.Model,
		SandboxMode:           t.threadOptions.SandboxMode,
		WorkingDirectory:      t.threadOptions.WorkingDirectory,
		AdditionalDirectories: t.threadOptions.AdditionalDirectories,
		SkipGitRepoCheck:      t.threadOptions.SkipGitRepoCheck,
		OutputSchemaFile:      schema.path,
		ModelReasoningEffort:  t.threadOptions.ModelReasoningEffort,
		NetworkAccessEnabled:  t.threadOptions.NetworkAccessEnabled,
		WebSearchEnabled:      t.threadOptions.WebSearchEnabled,
		ApprovalPolicy:        t.threadOptions.ApprovalPolicy,
	}

	cmd, stdout, stderr, err := t.exec.start(ctx, args)
	if err != nil {
		_ = schema.cleanup()
		return nil, err
	}

	eventsCh := make(chan ThreadEvent, 16)
	stream := &EventStream{
		Events: eventsCh,
		done:   make(chan struct{}),
	}

	go func() {
		defer close(eventsCh)
		defer close(stream.done)
		defer func() { _ = schema.cleanup() }()

		scanner := bufio.NewScanner(stdout)
		scanner.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)

		canceled := false
	scan:
		for scanner.Scan() {
			line := scanner.Bytes()

			var event ThreadEvent
			if err := json.Unmarshal(line, &event); err != nil {
				stream.setErr(fmt.Errorf("failed to parse event: %w", err))
				break
			}
			event.Raw = append(event.Raw[:0], line...)

			if event.Type == "thread.started" {
				t.mu.Lock()
				t.id = event.ThreadID
				t.mu.Unlock()
			}

			select {
			case eventsCh <- event:
			case <-ctx.Done():
				stream.setErr(ctx.Err())
				canceled = true
				break scan
			}
		}
		scanErr := scanner.Err()
		waitErr := cmd.Wait()
		if canceled {
			return
		}
		if scanErr != nil {
			stream.setErr(scanErr)
			return
		}
		if waitErr != nil {
			stderrText := strings.TrimSpace(stderr.String())
			if stderrText == "" {
				stream.setErr(waitErr)
			} else {
				stream.setErr(errors.New(stderrText))
			}
			return
		}
	}()

	return stream, nil
}

func (t *Thread) Run(ctx context.Context, input Input, turnOptions *TurnOptions) (Turn, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	stream, err := t.RunStreamed(ctx, input, turnOptions)
	if err != nil {
		return Turn{}, err
	}

	var items []ThreadItem
	var finalResponse string
	var usage *Usage
	var turnFailure *ThreadError

	for event := range stream.Events {
		switch event.Type {
		case "item.completed":
			if event.Item != nil {
				if event.Item.Type == "agent_message" && event.Item.AgentMessage != nil {
					finalResponse = event.Item.AgentMessage.Text
				}
				items = append(items, *event.Item)
			}
		case "turn.completed":
			usage = event.Usage
		case "turn.failed":
			turnFailure = event.Error
			cancel()
		case "error":
			cancel()
		}
	}

	if err := stream.Wait(); err != nil {
		return Turn{}, err
	}
	if turnFailure != nil {
		return Turn{}, errors.New(turnFailure.Message)
	}
	return Turn{Items: items, FinalResponse: finalResponse, Usage: usage}, nil
}
