package codex

import (
	"encoding/json"
	"testing"
)

func TestThreadItemUnmarshalAgentMessage(t *testing.T) {
	var item ThreadItem
	if err := json.Unmarshal([]byte(`{"id":"1","type":"agent_message","text":"hi"}`), &item); err != nil {
		t.Fatalf("unmarshal returned error: %v", err)
	}
	if item.Type != "agent_message" {
		t.Fatalf("type = %q, want %q", item.Type, "agent_message")
	}
	if item.AgentMessage == nil || item.AgentMessage.Text != "hi" {
		t.Fatalf("agent message = %#v, want text=%q", item.AgentMessage, "hi")
	}
}

func TestThreadEventUnmarshalWithItem(t *testing.T) {
	var event ThreadEvent
	if err := json.Unmarshal([]byte(`{"type":"item.completed","item":{"id":"1","type":"agent_message","text":"ok"}}`), &event); err != nil {
		t.Fatalf("unmarshal returned error: %v", err)
	}
	if event.Type != "item.completed" {
		t.Fatalf("type = %q, want %q", event.Type, "item.completed")
	}
	if event.Item == nil || event.Item.AgentMessage == nil || event.Item.AgentMessage.Text != "ok" {
		t.Fatalf("item = %#v", event.Item)
	}
}
