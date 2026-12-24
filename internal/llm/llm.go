package llm

import (
	"context"
	"fmt"
	"time"

	"github.com/claytonseraphin/temwen/internal/config"
)

type Message struct {
	Role    string `json:"role"` //system user, or assistant
	Content string `json:"content"`
}

type Reply struct {
	Content      string
	FinishReason string
	InputTokens  int // with caching: the uncached part of the prompt only
	OutputTokens int
	// CacheWriteTokens and CacheReadTokens are the prompt tokens written to
	// and read from the prompt cache (Anthropic only; 0 otherwise).
	CacheWriteTokens int
	CacheReadTokens  int
	Latency          time.Duration
}

type ChatModel interface {
	Chat(ctx context.Context, messages []Message) (Reply, error)
}

func New(m config.Model) (ChatModel, error) {
	switch m.Provider {
	case "openai-compatible":
		return NewOpenAIClient(m), nil
	case "anthropic":
		c, err := NewAnthropicClient(m)
		if err != nil {
			return nil, err
		}
		return c, nil
	default:
		return nil, fmt.Errorf("model %s: provider %q not supported yet", m.ID, m.Provider)
	}
}
