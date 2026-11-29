package llm

import (
	"testing"

	"github.com/claytonseraphin/temwen/internal/config"
)

func TestNew(t *testing.T) {
	if _, err := New(config.Model{ID: "qwen-local", Provider: "openai-compatible"}); err != nil {
		t.Fatalf("openai-compatible: unexpected error: %v", err)
	}

	if _, err := New(config.Model{ID: "claude-haiku", Provider: "anthropic"}); err == nil {
		t.Fatal("anthropic: expected an error until it's implemented, got nil")
	}
}
