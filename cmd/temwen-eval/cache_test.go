package main

import (
	"testing"

	"github.com/claytonseraphin/temwen/internal/config"
)

func TestCacheTally(t *testing.T) {
	var tally cacheTally
	if got, want := tally.String(), "0 writes (0 tokens), 0 reads (0 tokens)"; got != want {
		t.Errorf("empty tally = %q, want %q", got, want)
	}

	tally.add(2840, 0) // first call writes the system prompt
	for range 8 {
		tally.add(0, 2840) // every later call reads it
	}
	tally.add(0, 0) // a routed case or a model without caching
	if got, want := tally.String(), "1 write (2840 tokens), 8 reads (22720 tokens)"; got != want {
		t.Errorf("tally = %q, want %q", got, want)
	}
}

func TestCacheUsage(t *testing.T) {
	tests := []struct {
		write, read int
		want        string
	}{
		{0, 0, ""},
		{2840, 0, ", cache write 2840"},
		{0, 2840, ", cache read 2840"},
		{12, 2840, ", cache write 12, cache read 2840"},
	}
	for _, tt := range tests {
		if got := cacheUsage(tt.write, tt.read); got != tt.want {
			t.Errorf("cacheUsage(%d, %d) = %q, want %q", tt.write, tt.read, got, tt.want)
		}
	}
}

func TestCaches(t *testing.T) {
	off := false
	tests := []struct {
		name string
		m    config.Model
		want bool
	}{
		{"anthropic, default", config.Model{Provider: "anthropic"}, true},
		{"anthropic, cache off", config.Model{Provider: "anthropic", Cache: &off}, false},
		{"local model", config.Model{Provider: "openai-compatible"}, false},
	}
	for _, tt := range tests {
		if got := caches(tt.m); got != tt.want {
			t.Errorf("%s: caches() = %v, want %v", tt.name, got, tt.want)
		}
	}
}
