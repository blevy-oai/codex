package codex

import "testing"

func TestNormalizeInputText(t *testing.T) {
	prompt, images, err := normalizeInput(TextInput("hello"))
	if err != nil {
		t.Fatalf("normalizeInput returned error: %v", err)
	}
	if prompt != "hello" {
		t.Fatalf("prompt = %q, want %q", prompt, "hello")
	}
	if len(images) != 0 {
		t.Fatalf("images = %v, want empty", images)
	}
}

func TestNormalizeInputParts(t *testing.T) {
	prompt, images, err := normalizeInput(PartsInput(
		Text("first"),
		Text("second"),
		LocalImage("/tmp/a.png"),
	))
	if err != nil {
		t.Fatalf("normalizeInput returned error: %v", err)
	}
	if prompt != "first\n\nsecond" {
		t.Fatalf("prompt = %q, want %q", prompt, "first\n\nsecond")
	}
	if len(images) != 1 || images[0] != "/tmp/a.png" {
		t.Fatalf("images = %v, want %v", images, []string{"/tmp/a.png"})
	}
}

func TestNormalizeInputRejectsMixed(t *testing.T) {
	_, _, err := normalizeInput(Input{
		Text:  "hello",
		Items: []UserInput{Text("world")},
	})
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}
