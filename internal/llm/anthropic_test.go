package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/claytonseraphin/temwen/internal/config"
)

func TestAnthropicClientChat(t *testing.T) {
	tests := []struct {
		name    string
		content string // the content blocks of the fake response
		want    string
	}{
		{
			name:    "empty thinking block",
			content: `[{"type": "thinking", "thinking": ""}, {"type": "text", "text": "Bonjou!"}]`,
			want:    "Bonjou!",
		},
		{
			name:    "thinking text never leaks",
			content: `[{"type":"thinking","thinking":"planning..."},{"type":"text","text":"final answer"}]`,
			want:    "final answer",
		},
		{
			name:    "redacted thinking never leaks",
			content: `[{"type":"redacted_thinking","data":"c2VjcmV0"},{"type":"text","text":"final answer"}]`,
			want:    "final answer",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got map[string]any
			var gotKey, gotVersion string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotKey = r.Header.Get("x-api-key")
				gotVersion = r.Header.Get("anthropic-version")
				if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
					t.Errorf("server could not decode request: %v", err)
				}
				w.Write([]byte(`{
			"content": ` + tt.content + `,
			"stop_reason": "end_turn",
			"usage": {"input_tokens": 12, "output_tokens": 3}
		}`))
			}))
			defer server.Close()

			t.Setenv("TEST_ANTHROPIC_KEY", "sk-test")
			client, err := NewAnthropicClient(config.Model{
				ID: "claude-haiku", URL: server.URL, Model: "claude-haiku-5-5",
				APIKeyEnv: "TEST_ANTHROPIC_KEY", MaxTokens: 50,
				Extra: map[string]any{"thinking": map[string]any{"type": "disabled"}},
			})
			if err != nil {
				t.Fatalf("NewAnthropicClient: %v", err)
			}

			reply, err := client.Chat(context.Background(), []Message{
				{Role: "system", Content: "test system prompt"},
				{Role: "user", Content: "Hello"},
			})
			if err != nil {
				t.Fatalf("Chat returned an error: %v", err)
			}

			// The reply: only the text blocks, stop reason mapped.
			if reply.Content != tt.want {
				t.Errorf("Content = %q, want %q", reply.Content, tt.want)
			}
			if reply.FinishReason != "stop" {
				t.Errorf("FinishReason = %q, want stop (end_turn should map to stop)", reply.FinishReason)
			}
			if reply.InputTokens != 12 || reply.OutputTokens != 3 {
				t.Errorf("tokens = %d in / %d out, want 12 / 3", reply.InputTokens, reply.OutputTokens)
			}

			// The request: headers, top-level system, no system role in messages, extra merged.
			if gotKey != "sk-test" || gotVersion == "" {
				t.Errorf("headers: x-api-key=%q anthropic-version=%q", gotKey, gotVersion)
			}
			wantSystem := []any{map[string]any{
				"type": "text", "text": "test system prompt",
				"cache_control": map[string]any{"type": "ephemeral"},
			}}
			if !reflect.DeepEqual(got["system"], wantSystem) {
				t.Errorf("system = %v, want one cached text block at the top level: %v", got["system"], wantSystem)
			}
			sent, _ := got["messages"].([]any)
			if len(sent) != 1 {
				t.Fatalf("sent %d messages, want 1 (the system message must not be in messages)", len(sent))
			}
			if first, _ := sent[0].(map[string]any); first["role"] != "user" {
				t.Errorf("first message role = %v, want user", first["role"])
			}
			if _, ok := got["thinking"]; !ok {
				t.Error("thinking from Extra was not sent")
			}

		})
	}
}

func TestAnthropicClientErrors(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		wantErr string
	}{
		{"server error", 400, `{"type":"error","error":{"type":"invalid_request_error","message":"bad"}}`, "status 400"},
		{"only thinking, cut off", 200, `{"content":[{"type":"thinking","thinking":""}],"stop_reason":"max_tokens"}`, "no text"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
				w.Write([]byte(tt.body))
			}))
			defer server.Close()

			t.Setenv("TEST_ANTHROPIC_KEY", "sk-test")
			client, err := NewAnthropicClient(config.Model{URL: server.URL, Model: "m", APIKeyEnv: "TEST_ANTHROPIC_KEY", MaxTokens: 50})
			if err != nil {
				t.Fatalf("NewAnthropicClient: %v", err)
			}
			_, err = client.Chat(context.Background(), []Message{{Role: "user", Content: "Hello"}})
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected an error containing %q, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestNewAnthropicClientMissingKey(t *testing.T) {
	t.Setenv("TEST_ANTHROPIC_KEY", "")
	_, err := NewAnthropicClient(config.Model{ID: "claude-haiku", APIKeyEnv: "TEST_ANTHROPIC_KEY"})
	if err == nil || !strings.Contains(err.Error(), "TEST_ANTHROPIC_KEY is not set") {
		t.Fatalf("expected a missing-key error, got %v", err)
	}
}

// TestAnthropicRequestBodyCache checks the system block's cache marker: on by
// default, absent with cache: false, and no system field without a system
// message.
func TestAnthropicRequestBodyCache(t *testing.T) {
	off := false
	msgs := []Message{
		{Role: "system", Content: "part one"},
		{Role: "system", Content: "part two"},
		{Role: "user", Content: "Hello"},
	}

	tests := []struct {
		name     string
		cache    *bool
		messages []Message
		want     any // the system field; nil means absent
	}{
		{"cached by default", nil, msgs,
			[]systemBlock{{Type: "text", Text: "part one\n\npart two", CacheControl: &cacheControl{Type: "ephemeral"}}}},
		{"cache off", &off, msgs,
			[]systemBlock{{Type: "text", Text: "part one\n\npart two"}}},
		{"no system message", nil, msgs[2:], nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &AnthropicClient{model: config.Model{Model: "claude-haiku-5-5", MaxTokens: 50, Cache: tt.cache}}
			body := c.requestBody(tt.messages)
			got, ok := body["system"]
			if tt.want == nil {
				if ok {
					t.Errorf("system = %v, want no system field", got)
				}
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("system = %#v, want %#v", got, tt.want)
			}
			if sent, _ := body["messages"].([]Message); len(sent) != 1 || sent[0].Role != "user" {
				t.Errorf("messages = %v, want only the user message", body["messages"])
			}
		})
	}

	// With cache off, the marker must not be in the JSON at all.
	c := &AnthropicClient{model: config.Model{Cache: &off}}
	payload, err := json.Marshal(c.requestBody(msgs))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(payload), "cache_control") {
		t.Errorf("payload has cache_control with cache off: %s", payload)
	}
}

func TestAnthropicClientCacheUsage(t *testing.T) {
	tests := []struct {
		name                string
		usage               string
		wantIn, wantOut     int
		wantWrite, wantRead int
	}{
		{"cache write", `{"input_tokens": 40, "output_tokens": 5, "cache_creation_input_tokens": 2840, "cache_read_input_tokens": 0}`, 40, 5, 2840, 0},
		{"cache read", `{"input_tokens": 40, "output_tokens": 5, "cache_creation_input_tokens": 0, "cache_read_input_tokens": 2840}`, 40, 5, 0, 2840},
		{"no cache fields", `{"input_tokens": 12, "output_tokens": 3}`, 12, 3, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Write([]byte(`{"content": [{"type": "text", "text": "ok"}], "stop_reason": "end_turn", "usage": ` + tt.usage + `}`))
			}))
			defer server.Close()

			t.Setenv("TEST_ANTHROPIC_KEY", "sk-test")
			client, err := NewAnthropicClient(config.Model{ID: "m", URL: server.URL, Model: "claude-haiku-5-5", APIKeyEnv: "TEST_ANTHROPIC_KEY", MaxTokens: 50})
			if err != nil {
				t.Fatal(err)
			}
			reply, err := client.Chat(context.Background(), []Message{{Role: "system", Content: "s"}, {Role: "user", Content: "u"}})
			if err != nil {
				t.Fatalf("Chat returned an error: %v", err)
			}
			if reply.InputTokens != tt.wantIn || reply.OutputTokens != tt.wantOut ||
				reply.CacheWriteTokens != tt.wantWrite || reply.CacheReadTokens != tt.wantRead {
				t.Errorf("usage = in %d, out %d, write %d, read %d; want %d, %d, %d, %d",
					reply.InputTokens, reply.OutputTokens, reply.CacheWriteTokens, reply.CacheReadTokens,
					tt.wantIn, tt.wantOut, tt.wantWrite, tt.wantRead)
			}
		})
	}
}
