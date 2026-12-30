package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	path := filepath.Join("..", "..", "config", "registry.yaml")

	reg, err := Load(path)
	if err != nil {
		t.Fatalf("Load(%q) returned an error: %v", path, err)
	}

	if len(reg.Models) == 0 {
		t.Fatal("expected models in the registry, got none")
	}
	for id, m := range reg.Models {
		if m.ID != id {
			t.Errorf("model %s: ID = %q, want %q", id, m.ID, id)
		}
	}

	// The real judge prompt must render fully: a leftover placeholder would
	// reach the judge model as literal text.
	if reg.JudgePrompt != "" {
		for id, w := range reg.Witnesses {
			if strings.Contains(w.JudgePromptText, "{{") {
				t.Errorf("witness %s: judge prompt still has a placeholder after rendering", id)
			}
			if !strings.HasPrefix(w.JudgePromptVersion, "judge@") {
				t.Errorf("witness %s: JudgePromptVersion = %q, want judge@<hash>", id, w.JudgePromptVersion)
			}
		}
	}
}

func TestComputePromptVersion(t *testing.T) {
	// The SHA-256 of "abc" is a published test value starting ba7816bf8f01cfea.
	got := ComputePromptVersion("../prompts/witness-1.md", "abc")
	if want := "witness-1@ba7816bf8f01"; got != want {
		t.Errorf("ComputePromptVersion() = %q, want %q", got, want)
	}
	if got == ComputePromptVersion("../prompts/witness-1.md", "abd") {
		t.Error("different prompt text should give a different version")
	}
}

func TestLoadRejectsUnknownKeys(t *testing.T) {
	registry := `default_model: m1
top_typo: x
models:
  m1:
    provider: openai-compatible
    url: http://localhost:8080
    max_token: 250
    id: m1
    extra:
      free_form: true
witnesses:
  w1:
    era: { strat: "1804-01-01" }
    prompt_typo: x
`
	path := filepath.Join(t.TempDir(), "registry.yaml")
	if err := os.WriteFile(path, []byte(registry), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := Load(path)
	if err == nil {
		t.Fatal("expected an error for unknown keys, got nil")
	}
	for _, key := range []string{"top_typo", "max_token", "id", "strat", "prompt_typo"} {
		if !strings.Contains(err.Error(), "field "+key+" not found") {
			t.Errorf("expected error to report %q, got: %v", key, err)
		}
	}
	// extra is a free-form map, so its keys must not be reported.
	if strings.Contains(err.Error(), "free_form") {
		t.Errorf("keys under extra should be allowed, got: %v", err)
	}
}

func TestValidate(t *testing.T) {
	lines := HandoffLines{HT: "ht line", FR: "fr line", EN: "en line"}
	date := func(y int) Date { return Date{time.Date(y, 1, 1, 0, 0, 0, 0, time.UTC)} }
	w1Era := Era{End: date(1804)}
	w2Era := Era{Start: date(1804), End: date(1915)}
	later := func(era string) Handoff { return Handoff{Direction: Later, Era: era, Lines: lines} }
	earlier := func(era string) Handoff { return Handoff{Direction: Earlier, Era: era, Lines: lines} }

	tests := []struct {
		name      string
		witnesses map[string]Witness
		wantErr   string
	}{
		{"valid handoffs both ways", map[string]Witness{
			"w1": {Era: w1Era, Handoff: map[string]Handoff{"w2": later("1804-1915")}},
			"w2": {Era: w2Era, Handoff: map[string]Handoff{"w1": earlier("to-1804"), "w3": later("1915-1986")}},
		}, ""},
		{"no handoff", map[string]Witness{
			"w1": {},
		}, ""},
		{"target with no witness yet", map[string]Witness{
			"w2": {Era: w2Era, Handoff: map[string]Handoff{"w3": later("1915-1986")}},
		}, ""},
		{"hands off to itself", map[string]Witness{
			"w1": {Era: w1Era, Handoff: map[string]Handoff{"w1": later("1804-1915")}},
		}, "witness w1: cannot hand off to itself"},
		{"unknown direction", map[string]Witness{
			"w1": {Era: w1Era, Handoff: map[string]Handoff{"w2": {Direction: "after", Era: "1804-1915", Lines: lines}}},
		}, `witness w1: handoff w2: direction must be "earlier" or "later", got "after"`},
		{"missing direction", map[string]Witness{
			"w1": {Era: w1Era, Handoff: map[string]Handoff{"w2": {Era: "1804-1915", Lines: lines}}},
		}, `witness w1: handoff w2: direction must be "earlier" or "later", got ""`},
		{"two targets on one side", map[string]Witness{
			"w2": {Era: w2Era, Handoff: map[string]Handoff{"w3": later("1915-1986"), "w4": later("1986-")}},
		}, "witness w2: handoffs w3 and w4 are both later"},
		{"handoff without era", map[string]Witness{
			"w1": {Era: w1Era, Handoff: map[string]Handoff{"w2": {Direction: Later, Lines: lines}}},
		}, "witness w1: handoff w2: era is required"},
		{"handoff missing a language", map[string]Witness{
			"w1": {Era: w1Era, Handoff: map[string]Handoff{"w2": {Direction: Later, Era: "1804-1915", Lines: HandoffLines{HT: "ht", EN: "en"}}}},
		}, "witness w1: handoff w2: lines.fr is required"},
		{"earlier with no era start", map[string]Witness{
			"w1": {Era: w1Era, Handoff: map[string]Handoff{"w0": earlier("to-1492")}},
		}, "witness w1: handoff w0 is earlier but the era has no start"},
		{"later with no era end", map[string]Witness{
			"w4": {Era: Era{Start: date(1986)}, Handoff: map[string]Handoff{"w5": later("2030-")}},
		}, "witness w4: handoff w5 is later but the era has no end"},
		{"earlier target is actually later", map[string]Witness{
			"w1": {Era: w1Era},
			"w2": {Era: w2Era, Handoff: map[string]Handoff{"w3": earlier("x")}},
			"w3": {Era: Era{Start: date(1915), End: date(1986)}},
		}, "witness w2: handoff w3 is earlier but w3's era ends after w2's starts"},
		{"later target is actually earlier", map[string]Witness{
			"w1": {Era: w1Era},
			"w2": {Era: w2Era, Handoff: map[string]Handoff{"w1": later("x")}},
		}, "witness w2: handoff w1 is later but w1's era starts before w2's ends"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reg := Registry{Witnesses: tt.witnesses}
			err := reg.validate()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("validate() returned an error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected an error containing %q, got %v", tt.wantErr, err)
			}
		})
	}

}

func TestLoadDefaultMaxWords(t *testing.T) {
	tests := []struct {
		name    string
		field   string // the witness's default_max_words line, if any
		want    int    // MaxWords() after a successful load
		wantErr string
	}{
		{"not set", "", 0, ""},
		{"positive", "default_max_words: 110", 110, ""},
		{"zero", "default_max_words: 0", 0, "witness w1: default_max_words must be greater than 0, got 0"},
		{"negative", "default_max_words: -5", 0, "witness w1: default_max_words must be greater than 0, got -5"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			registry := `default_model: m1
models:
  m1: { provider: openai-compatible, url: "http://localhost:8080", max_tokens: 250 }
witnesses:
  w1:
    prompt: witness-1.md
    ` + tt.field + "\n"
			for name, content := range map[string]string{"registry.yaml": registry, "witness-1.md": "prompt"} {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			reg, err := Load(filepath.Join(dir, "registry.yaml"))
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("expected an error containing %q, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Load returned an error: %v", err)
			}
			if got := reg.Witnesses["w1"].MaxWords(); got != tt.want {
				t.Errorf("MaxWords() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestValidateModels(t *testing.T) {
	// A model that passes every check; each case changes one thing.
	qwen := Model{Provider: "openai-compatible", URL: "http://localhost:8080/v1/chat/completions", MaxTokens: 250}

	// An Anthropic model with the given max_tokens and thinking options.
	thinking := func(maxTokens int, options map[string]any) map[string]Model {
		return map[string]Model{"think": {
			Provider: "anthropic", Model: "claude-haiku-5-5",
			APIKeyEnv: "ANTHROPIC_API_KEY", MaxTokens: maxTokens,
			Extra: map[string]any{"thinking": options},
		}}
	}

	tests := []struct {
		name         string
		defaultModel string
		models       map[string]Model
		wantErr      string // empty means no error expected
	}{
		{
			name:         "valid config",
			defaultModel: "qwen-local",
			models: map[string]Model{
				"qwen-local": qwen,
				"claude-haiku": {
					Provider: "anthropic", Model: "claude-haiku-5-5",
					APIKeyEnv: "ANTHROPIC_API_KEY", MaxTokens: 250,
				},
			},
		},
		{
			name:         "cache off on an anthropic model",
			defaultModel: "claude-haiku",
			models: map[string]Model{"claude-haiku": {
				Provider: "anthropic", Model: "claude-haiku-5-5",
				APIKeyEnv: "ANTHROPIC_API_KEY", MaxTokens: 250, Cache: new(bool),
			}},
		},
		{
			name:         "cache on a local model",
			defaultModel: "qwen-local",
			models: map[string]Model{"qwen-local": {
				Provider: "openai-compatible", URL: qwen.URL, MaxTokens: 250, Cache: new(bool),
			}},
			wantErr: `model qwen-local: cache only applies to provider "anthropic"`,
		},
		{
			name:         "default model missing",
			defaultModel: "qwen-loca",
			models:       map[string]Model{"qwen-local": qwen},
			wantErr:      "is not a defined model",
		},
		{
			name:         "default model empty",
			defaultModel: "",
			models:       map[string]Model{"qwen-local": qwen},
			wantErr:      "is not a defined model",
		},
		{
			name:         "unknown provider",
			defaultModel: "qwen-local",
			models: map[string]Model{
				"qwen-local": {Provider: "openia", URL: qwen.URL, MaxTokens: 250},
			},
			wantErr: "unknown provider",
		},
		{
			name:         "openai-compatible without url",
			defaultModel: "qwen-local",
			models: map[string]Model{
				"qwen-local": {Provider: "openai-compatible", MaxTokens: 250},
			},
			wantErr: "url is required",
		},
		{
			name:         "anthropic without url is fine",
			defaultModel: "claude-haiku",
			models: map[string]Model{
				"claude-haiku": {
					Provider: "anthropic", Model: "claude-haiku-5-5",
					APIKeyEnv: "ANTHROPIC_API_KEY", MaxTokens: 250,
				},
			},
		},
		{
			name:         "max_tokens zero",
			defaultModel: "qwen-local",
			models: map[string]Model{
				"qwen-local": {Provider: qwen.Provider, URL: qwen.URL, MaxTokens: 0},
			},
			wantErr: "max_tokens must be greater than 0",
		},
		{
			name:         "thinking budget above max_tokens",
			defaultModel: "think",
			models:       thinking(300, map[string]any{"type": "enabled", "budget_tokens": 1024}),
			wantErr:      "model think: max_tokens (300) must be greater than thinking budget_tokens (1024)",
		},
		{
			name:         "thinking budget equal to max_tokens",
			defaultModel: "think",
			models:       thinking(1024, map[string]any{"type": "enabled", "budget_tokens": 1024}),
			wantErr:      "max_tokens (1024) must be greater than",
		},
		{
			name:         "thinking budget below max_tokens",
			defaultModel: "think",
			models:       thinking(1500, map[string]any{"type": "enabled", "budget_tokens": 1024}),
		},
		{
			name:         "thinking budget as a float",
			defaultModel: "think",
			models:       thinking(300, map[string]any{"type": "enabled", "budget_tokens": 1024.0}),
			wantErr:      "max_tokens (300) must be greater than",
		},
		{
			name:         "thinking disabled without a budget",
			defaultModel: "think",
			models:       thinking(300, map[string]any{"type": "disabled"}),
		},
		{
			name:         "thinking budget is a string",
			defaultModel: "think",
			models:       thinking(1500, map[string]any{"type": "enabled", "budget_tokens": "1024"}),
			wantErr:      "model think: thinking budget_tokens must be a number, got string 1024",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reg := Registry{DefaultModel: tt.defaultModel, Models: tt.models}
			err := reg.validateModels()

			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected an error containing %q, got nil", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected an error containing %q, got %q", tt.wantErr, err)
			}
		})
	}
}

func TestHandoffLinesFor(t *testing.T) {
	h := HandoffLines{HT: "ht line", FR: "fr line"}
	tests := []struct {
		lang   string
		want   string
		wantOK bool
	}{
		{"ht", "ht line", true},
		{"fr", "fr line", true},
		{"en", "", false}, // empty line
		{"es", "", false}, // unknown language
	}
	for _, tt := range tests {
		t.Run(tt.lang, func(t *testing.T) {
			got, ok := h.For(tt.lang)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("For(%q) = %q, %v, want %q, %v", tt.lang, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestModelCacheEnabled(t *testing.T) {
	on, off := true, false
	for _, tt := range []struct {
		cache *bool
		want  bool
	}{{nil, true}, {&on, true}, {&off, false}} {
		if got := (Model{Cache: tt.cache}).CacheEnabled(); got != tt.want {
			t.Errorf("CacheEnabled() with cache %v = %v, want %v", tt.cache, got, tt.want)
		}
	}
}
