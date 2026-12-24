package main

import (
	"strings"
	"testing"

	"github.com/claytonseraphin/temwen/internal/evals"
	"github.com/claytonseraphin/temwen/internal/sources"
)

func TestUserMessage(t *testing.T) {
	srcs := map[string]sources.Source{
		"s-1": {ID: "s-1", Title: "First", Date: "1801", Type: "primary", Text: "Text one."},
		"s-2": {ID: "s-2", Title: "Second", Date: "1802", Type: "notes", Text: "Text two."},
		"s-3": {ID: "s-3", Title: "Third", Date: "1853", Type: "notes", Perspective: "elite view", Text: "Text three."},
	}

	tests := []struct {
		name string
		c    evals.Case
		want string
	}{
		{
			name: "no sources",
			c:    evals.Case{Lang: "ht", Question: "Kisa?"},
			want: "LANGUAGE: ht\nSOURCES: (none provided)\n\nQUESTION: Kisa?",
		},
		{
			name: "sources in case order",
			c:    evals.Case{Lang: "fr", Question: "Qui ?", SourceIDs: []string{"s-2", "s-1"}},
			want: "LANGUAGE: fr\nSOURCES:\n" +
				"<source id=\"s-2\" title=\"Second\" date=\"1802\" type=\"notes\">\nText two.\n</source>\n\n" +
				"<source id=\"s-1\" title=\"First\" date=\"1801\" type=\"primary\">\nText one.\n</source>\n\n" +
				"\nQUESTION: Qui ?",
		},
		{
			name: "source with a perspective",
			c:    evals.Case{Lang: "en", Question: "Who?", SourceIDs: []string{"s-3"}},
			want: "LANGUAGE: en\nSOURCES:\n" +
				"<source id=\"s-3\" title=\"Third\" date=\"1853\" type=\"notes\" perspective=\"elite view\">\nText three.\n</source>\n\n" +
				"\nQUESTION: Who?",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := userMessage(tt.c, srcs)
			if err != nil {
				t.Fatalf("userMessage returned an error: %v", err)
			}
			if got != tt.want {
				t.Errorf("userMessage() =\n%s\nwant\n%s", got, tt.want)
			}
		})
	}
}

func TestUserMessageUnknownSource(t *testing.T) {
	c := evals.Case{CaseID: "w1-0001", Lang: "ht", Question: "Kisa?", SourceIDs: []string{"s-9"}}
	_, err := userMessage(c, nil)
	if err == nil {
		t.Fatal("expected an error for an unknown source, got nil")
	}
	if !strings.Contains(err.Error(), `unknown source "s-9"`) {
		t.Errorf("expected an unknown source error, got %q", err)
	}
}
