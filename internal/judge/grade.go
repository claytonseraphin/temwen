package judge

import (
	"context"
	"fmt"

	"github.com/claytonseraphin/temwen/internal/llm"
)

// Judge is a configured judge: the model client, its registry ID, and the
// rendered judge prompt with its version.
type Judge struct {
	Client        llm.ChatModel
	ModelID       string // registry ID, e.g. "claude-opus-judge"
	Prompt        string // rendered judge prompt (system message)
	PromptVersion string // e.g. "judge@3f9a0c1d2b4e"
}

// Record is what one judge call produced, as saved in a run file. Criteria are
// empty when Error is set. The embedded Result gives Record its criteria and
// Failed method.
type Record struct {
	Model         string `json:"model"`
	PromptVersion string `json:"prompt_version"`
	Result
	Raw          string `json:"raw"`             // the judge's reply as received, to debug parse errors
	Error        string `json:"error,omitempty"` // set when the call failed or the reply was unusable
	InputTokens  int    `json:"input_tokens"`    // with caching: the uncached part of the prompt only
	OutputTokens int    `json:"output_tokens"`
	// Prompt tokens written to and read from the prompt cache.
	CacheWriteTokens int   `json:"cache_write_tokens"`
	CacheReadTokens  int   `json:"cache_read_tokens"`
	LatencyMS        int64 `json:"latency_ms"`
}

// Grade asks the judge to grade in. It never returns an error: a failed call,
// a cut-off reply or a reply Parse rejects is recorded in Record.Error, so one
// bad judge reply never stops a run.
func (j Judge) Grade(ctx context.Context, in Input) Record {
	rec := Record{Model: j.ModelID, PromptVersion: j.PromptVersion}

	reply, err := j.Client.Chat(ctx, BuildMessages(j.Prompt, in))
	if err != nil {
		rec.Error = fmt.Sprintf("judge call: %v", err)
		return rec
	}
	rec.Raw = reply.Content
	rec.InputTokens = reply.InputTokens
	rec.OutputTokens = reply.OutputTokens
	rec.CacheWriteTokens = reply.CacheWriteTokens
	rec.CacheReadTokens = reply.CacheReadTokens
	rec.LatencyMS = reply.Latency.Milliseconds()

	if reply.FinishReason != "stop" {
		rec.Error = fmt.Sprintf("judge reply not finished (finish_reason=%s)", reply.FinishReason)
		return rec
	}

	result, err := Parse(reply.Content, in.QuestionType)
	if err != nil {
		rec.Error = err.Error()
		return rec
	}
	rec.Result = result
	return rec
}
