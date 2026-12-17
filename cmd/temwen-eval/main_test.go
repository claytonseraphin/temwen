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
