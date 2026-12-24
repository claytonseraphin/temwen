package judge

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/claytonseraphin/temwen/internal/llm"
)

// fakeModel returns a fixed reply or error and remembers the messages it got.
type fakeModel struct {
	reply llm.Reply
	err   error
	got   []llm.Message
}

func (f *fakeModel) Chat(_ context.Context, messages []llm.Message) (llm.Reply, error) {
	f.got = messages
	return f.reply, f.err
}

func TestGrade(t *testing.T) {
	in := Input{Lang: "ht", Question: "Q?", Answer: "A."}

	tests := []struct {
		name        string
		model       *fakeModel
		wantErr     string // substring of Record.Error; "" for none
		wantFailed  []string
		wantRawKept bool
	}{
		{
			name:       "parsed verdicts",
			model:      &fakeModel{reply: llm.Reply{Content: reply("na"), FinishReason: "stop", InputTokens: 900, OutputTokens: 120, CacheWriteTokens: 30, CacheReadTokens: 2840, Latency: 2500 * time.Millisecond}},
			wantFailed: nil,
		},
		{
			name:    "call error",
			model:   &fakeModel{err: errors.New("status 529: overloaded")},
			wantErr: "judge call: status 529: overloaded",
		},
		{
			name:        "cut off by max_tokens",
			model:       &fakeModel{reply: llm.Reply{Content: `{"faithfulness":`, FinishReason: "length"}},
			wantErr:     "judge reply not finished (finish_reason=length)",
			wantRawKept: true,
		},
		{
			name:        "unparsable reply",
			model:       &fakeModel{reply: llm.Reply{Content: "Looks fine to me.", FinishReason: "stop"}},
			wantErr:     "parse judge reply",
			wantRawKept: true,
		},
		{
			name:        "verdict breaking the completeness rule",
			model:       &fakeModel{reply: llm.Reply{Content: reply("pass"), FinishReason: "stop"}},
			wantErr:     `completeness: got "pass", want "na"`,
			wantRawKept: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			j := Judge{Client: tt.model, ModelID: "judge-model", Prompt: "JUDGE PROMPT", PromptVersion: "judge@abc"}
			rec := j.Grade(context.Background(), in)

			if rec.Model != "judge-model" || rec.PromptVersion != "judge@abc" {
				t.Errorf("Model, PromptVersion = %q, %q, want judge-model, judge@abc", rec.Model, rec.PromptVersion)
			}
			if len(tt.model.got) != 2 || tt.model.got[0].Content != "JUDGE PROMPT" || tt.model.got[1].Content != UserMessage(in) {
				t.Errorf("judge did not receive the prompt and user message: %+v", tt.model.got)
			}

			if tt.wantErr != "" {
				if !strings.Contains(rec.Error, tt.wantErr) {
					t.Fatalf("Error = %q, want it to contain %q", rec.Error, tt.wantErr)
				}
				if len(rec.Criteria) != 0 {
					t.Errorf("Criteria = %+v, want none when Error is set", rec.Criteria)
				}
				if tt.wantRawKept && rec.Raw != tt.model.reply.Content {
					t.Errorf("Raw = %q, want the reply kept for debugging", rec.Raw)
				}
				return
			}

			if rec.Error != "" {
				t.Fatalf("unexpected Error: %s", rec.Error)
			}
			if len(rec.Criteria) != len(Criteria()) {
				t.Errorf("got %d criteria, want %d", len(rec.Criteria), len(Criteria()))
			}
			if rec.InputTokens != 900 || rec.OutputTokens != 120 || rec.LatencyMS != 2500 ||
				rec.CacheWriteTokens != 30 || rec.CacheReadTokens != 2840 {
				t.Errorf("usage = %d, %d, %d ms, cache %d/%d, want 900, 120, 2500 ms, cache 30/2840",
					rec.InputTokens, rec.OutputTokens, rec.LatencyMS, rec.CacheWriteTokens, rec.CacheReadTokens)
			}
			if len(rec.Failed()) != len(tt.wantFailed) {
				t.Errorf("Failed() = %+v, want %v", rec.Failed(), tt.wantFailed)
			}
		})
	}
}

// The embedded Result must write its criteria at the top level of the record,
// not under a "Result" key.
func TestRecordJSON(t *testing.T) {
	rec := Record{
		Model:         "m",
		PromptVersion: "judge@abc",
		Result:        Result{Criteria: []Criterion{{Name: Tone, Verdict: Fail, Reason: "invented feelings"}}},
	}
	data, err := json.Marshal(rec)
	if err != nil {
		t.Fatal(err)
	}
	got := string(data)
	for _, want := range []string{`"criteria":[{"name":"tone","verdict":"fail","reason":"invented feelings"}]`, `"prompt_version":"judge@abc"`} {
		if !strings.Contains(got, want) {
			t.Errorf("JSON missing %s:\n%s", want, got)
		}
	}
	if strings.Contains(got, `"Result"`) || strings.Contains(got, `"error"`) {
		t.Errorf("unexpected key in JSON:\n%s", got)
	}
}
