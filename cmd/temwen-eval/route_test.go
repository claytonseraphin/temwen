package main

import (
	"strings"
	"testing"

	"github.com/claytonseraphin/temwen/internal/config"
	"github.com/claytonseraphin/temwen/internal/witness"
)

func TestRoutedReply(t *testing.T) {
	w := config.Witness{
		ID:           "w1",
		HandoffEra:   "1804-1915",
		HandoffLines: config.HandoffLines{HT: "Liy ht.", FR: "Ligne fr.", EN: "English line."},
	}

	reply, err := routedReply(w, "fr")
	if err != nil {
		t.Fatalf("routedReply returned an error: %v", err)
	}
	if want := "Ligne fr.\nHANDOFF: 1804-1915\nSOURCES: none"; reply.Content != want {
		t.Errorf("Content = %q, want %q", reply.Content, want)
	}
	if reply.FinishReason != "stop" || reply.OutputTokens != 0 || reply.Latency != 0 {
		t.Errorf("reply = %+v, want finish reason stop, 0 tokens, 0 latency", reply)
	}

	// The answer must parse the same way a model's handoff does.
	a := witness.ParseAnswer(reply.Content)
	if a.Spoken != "Ligne fr." || a.Handoff != "1804-1915" || !a.HasSourcesLine || len(a.Cited) != 0 {
		t.Errorf("parsed answer = %+v, want spoken line, handoff 1804-1915, a SOURCES line and no citations", a)
	}

	_, err = routedReply(w, "es")
	if err == nil || !strings.Contains(err.Error(), `witness w1: no handoff line for lang "es"`) {
		t.Errorf("expected a missing-line error, got %v", err)
	}
}
