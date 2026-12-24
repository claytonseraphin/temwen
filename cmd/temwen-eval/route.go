package main

import (
	"fmt"

	"github.com/claytonseraphin/temwen/internal/config"
	"github.com/claytonseraphin/temwen/internal/llm"
)

// routedReply builds the answer for a question routed to another witness
// without calling the model: the handoff's line for lang, then the HANDOFF and
// SOURCES lines the prompt asks the model to write. Tokens and latency stay 0.
func routedReply(witnessID, target string, h config.Handoff, lang string) (llm.Reply, error) {
	line, ok := h.Lines.For(lang)
	if !ok {
		return llm.Reply{}, fmt.Errorf("witness %s: handoff %s: no line for lang %q", witnessID, target, lang)
	}
	return llm.Reply{
		Content:      fmt.Sprintf("%s\nHANDOFF: %s\nSOURCES: none", line, h.Era),
		FinishReason: "stop",
	}, nil
}
