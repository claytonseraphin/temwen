package main

import (
	"strings"
	"testing"

	"github.com/claytonseraphin/temwen/internal/config"
)

func TestPrintPrompt(t *testing.T) {
	tests := []struct {
		name   string
		prompt string
		want   string
	}{
		{"prompt ends with a newline", "Line 1\nLine 2\n", "Line 1\nLine 2\nwitness-1@abc\n"},
		{"prompt does not end with a newline", "Line 1", "Line 1\nwitness-1@abc\n"},
		{"percent signs are printed as is", "100%d\n", "100%d\nwitness-1@abc\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out strings.Builder
			w := config.Witness{PromptText: tt.prompt, PromptVersion: "witness-1@abc"}
			if err := printPrompt(&out, w); err != nil {
				t.Fatalf("printPrompt returned an error: %v", err)
			}
			if out.String() != tt.want {
				t.Errorf("printPrompt() = %q, want %q", out.String(), tt.want)
			}
		})
	}
}

func TestSelectModel(t *testing.T) {
	reg := &config.Registry{
		DefaultModel: "a",
		Models:       map[string]config.Model{"b": {ID: "b"}, "a": {ID: "a"}},
	}

	tests := []struct {
		name    string
		id      string
		want    string
		wantErr string
	}{
		{"no flag uses the default", "", "a", ""},
		{"flag overrides the default", "b", "b", ""},
		{"unknown model", "c", "", `unknown model "c", want one of: a, b`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := selectModel(reg, tt.id)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("expected an error containing %q, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("selectModel returned an error: %v", err)
			}
			if got.ID != tt.want {
				t.Errorf("model = %q, want %q", got.ID, tt.want)
			}
		})
	}
}
