package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/claytonseraphin/temwen/internal/config"
)

const defaultAnthropicURL = "https://api.anthropic.com/v1/messages"

type AnthropicClient struct {
	model  config.Model
	url    string
	apiKey string
	http   *http.Client
}

type anthropicResponse struct {
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`

	StopReason string `json:"stop_reason"`
	// Usage: with caching, input_tokens counts only the uncached part of the
	// prompt; the cached part is in the two cache fields (0 when absent).
	Usage struct {
		InputTokens              int `json:"input_tokens"`
		OutputTokens             int `json:"output_tokens"`
		CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
		CacheReadInputTokens     int `json:"cache_read_input_tokens"`
	} `json:"usage"`
}

// systemBlock is a text block of the top-level system field. CacheControl,
// when set, marks the end of the prefix the API caches.
type systemBlock struct {
	Type         string        `json:"type"`
	Text         string        `json:"text"`
	CacheControl *cacheControl `json:"cache_control,omitempty"`
}

type cacheControl struct {
	Type string `json:"type"` // "ephemeral": the default 5-minute cache, refreshed by each hit
}

func NewAnthropicClient(m config.Model) (*AnthropicClient, error) {
	key := os.Getenv(m.APIKeyEnv)
	if key == "" {
		return nil, fmt.Errorf("model %s: environment variable %s is not set", m.ID, m.APIKeyEnv)
	}
	url := m.URL
	if url == "" {
		url = defaultAnthropicURL
	}
	return &AnthropicClient{
		model:  m,
		url:    url,
		apiKey: key,
		http:   &http.Client{Timeout: m.Timeout.Duration},
	}, nil
}

// requestBody builds the Messages API request for messages. System messages
// go in the top-level system field as one text block, marked for caching
// unless the model turns caching off: the system prompt is the same on every
// call of a run, while the user message changes.
func (c *AnthropicClient) requestBody(messages []Message) map[string]any {
	var system []string
	var msgs []Message
	for _, m := range messages {
		if m.Role == "system" {
			system = append(system, m.Content)
		} else {
			msgs = append(msgs, m)
		}
	}

	body := map[string]any{
		"model":      c.model.Model,
		"messages":   msgs,
		"max_tokens": c.model.MaxTokens,
	}
	if len(system) > 0 {
		block := systemBlock{Type: "text", Text: strings.Join(system, "\n\n")}
		if c.model.CacheEnabled() {
			block.CacheControl = &cacheControl{Type: "ephemeral"}
		}
		body["system"] = []systemBlock{block}
	}
	for k, v := range c.model.Extra {
		body[k] = v
	}

	if c.model.Temperature != nil {
		body["temperature"] = *c.model.Temperature
	}
	return body
}

func (c *AnthropicClient) Chat(ctx context.Context, messages []Message) (Reply, error) {
	payload, err := json.Marshal(c.requestBody(messages))
	if err != nil {
		return Reply{}, fmt.Errorf("encode request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(payload))
	if err != nil {
		return Reply{}, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("Content-Type", "application/json")

	start := time.Now()
	resp, err := c.http.Do(req)
	if err != nil {
		return Reply{}, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return Reply{}, fmt.Errorf("status %d: %s", resp.StatusCode, msg)
	}

	var out anthropicResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return Reply{}, fmt.Errorf("decode response: %w", err)
	}

	var text []string
	for _, block := range out.Content {
		if block.Type == "text" {
			text = append(text, block.Text)
		}
	}
	if len(text) == 0 {
		return Reply{}, fmt.Errorf("model returned no text (stop_reason=%s); is thinking using up max_tokens?", out.StopReason)
	}

	return Reply{
		Content:          strings.Join(text, ""),
		FinishReason:     finishReason(out.StopReason),
		InputTokens:      out.Usage.InputTokens,
		OutputTokens:     out.Usage.OutputTokens,
		CacheWriteTokens: out.Usage.CacheCreationInputTokens,
		CacheReadTokens:  out.Usage.CacheReadInputTokens,
		Latency:          time.Since(start),
	}, nil
}

// finishReason maps Anthropic stop reasons onto the OpenAI-style values
// the rest of Temwen checks ("stop" and "length").
func finishReason(stop string) string {
	switch stop {
	case "end_turn", "stop_sequence":
		return "stop"
	case "max_tokens":
		return "length"
	default:
		return stop
	}
}
