package main

import (
	"fmt"

	"github.com/claytonseraphin/temwen/internal/config"
	"github.com/claytonseraphin/temwen/internal/llm"
)

// routedReply builds the answer for a question routed to the next witness
// without calling the model: the witness's handoff line for lang, then the
// HANDOFF and SOURCES lines the prompt asks the model to write. Tokens and
// latency stay 0.
func routedReply(w config.Witness, lang string) (llm.Reply, error) {
	line, ok := w.HandoffLines.For(lang)
	if !ok {
		return llm.Reply{}, fmt.Errorf("witness %s: no handoff line for lang %q", w.ID, lang)
	}
	return llm.Reply{
		Content:      fmt.Sprintf("%s\nHANDOFF: %s\nSOURCES: none", line, w.HandoffEra),
		FinishReason: "stop",
	}, nil
}
