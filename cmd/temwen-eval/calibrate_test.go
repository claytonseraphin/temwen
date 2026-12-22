package main

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/claytonseraphin/temwen/internal/evals"
	"github.com/claytonseraphin/temwen/internal/judge"
	"github.com/claytonseraphin/temwen/internal/llm"
	"github.com/claytonseraphin/temwen/internal/sources"
)

// scriptedModel returns its replies in order, one per call; a reply of "ERR"
// is returned as a call error.
type scriptedModel struct {
	replies []string
	calls   int
}

func (m *scriptedModel) Chat(_ context.Context, _ []llm.Message) (llm.Reply, error) {
	r := m.replies[m.calls]
	m.calls++
	if r == "ERR" {
		return llm.Reply{}, errors.New("status 529: overloaded")
	}
	return llm.Reply{Content: r, FinishReason: "stop"}, nil
}

// judgeReply builds a judge reply from five verdicts in Criteria() order.
func judgeReply(t *testing.T, verdicts ...string) string {
	t.Helper()
	obj := map[string]map[string]string{}
	for i, name := range judge.Criteria() {
		obj[name] = map[string]string{"reason": name + " reason", "verdict": verdicts[i]}
	}
	data, err := json.Marshal(obj)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestCalibrationInputs(t *testing.T) {
	cases := []evals.Case{
		{CaseID: "w1-0001", Witness: "w1", Lang: "ht", Question: "Ki moun ki te Tousen?", QuestionType: judge.PersonQuestion, SourceIDs: []string{"w1-001"}},
		{CaseID: "w1-0005", Witness: "w1", Lang: "ht", Question: "Konstitisyon 1801?", SourceIDs: []string{"w1-002"}},
		{CaseID: "w2-0001", Witness: "w2", Lang: "ht", Question: "1825?"},
		{CaseID: "w1-0099", Witness: "w1", Lang: "ht", Question: "?", SourceIDs: []string{"w1-404"}},
	}
	srcs := map[string]sources.Source{"w1-001": {ID: "w1-001"}, "w1-002": {ID: "w1-002"}}
	item := func(caseID string, expect map[string]string) judge.CalibrationItem {
		return judge.CalibrationItem{ID: "cal-x", CaseID: caseID, From: "r", Spoken: "spoken " + caseID, Expect: expect}
	}

	inputs, err := calibrationInputs([]judge.CalibrationItem{
		item("w1-0005", map[string]string{"faithfulness": "fail"}),
		item("w1-0001", map[string]string{"completeness": "pass"}),
	}, cases, srcs, "w1")
	if err != nil {
		t.Fatalf("calibrationInputs returned an error: %v", err)
	}
	if len(inputs) != 2 || inputs[0].Answer != "spoken w1-0005" || inputs[1].QuestionType != "person" || inputs[1].Sources[0].ID != "w1-001" {
		t.Errorf("inputs = %+v, not built from the items and their cases", inputs)
	}

	tests := []struct {
		name    string
		item    judge.CalibrationItem
		wantErr string
	}{
		{"unknown case", item("w1-0404", map[string]string{"tone": "pass"}), `cal-x: unknown case "w1-0404"`},
		{"other witness", item("w2-0001", map[string]string{"tone": "pass"}), "cal-x: case w2-0001 is for witness w2; only w1's sources are loaded"},
		{"completeness label on a non-person case", item("w1-0005", map[string]string{"completeness": "pass"}), `has no question_type "person"`},
		{"unknown source", item("w1-0099", map[string]string{"tone": "pass"}), `cal-x: case w1-0099: unknown source "w1-404"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := calibrationInputs([]judge.CalibrationItem{tt.item}, cases, srcs, "w1")
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected an error containing %q, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestRunCalibration(t *testing.T) {
	items := []judge.CalibrationItem{
		{ID: "cal-001", CaseID: "w1-0005", From: "gemma-run1.jsonl", Spoken: "Tout moun fèt esklav.", Expect: map[string]string{"faithfulness": "fail"}},
		{ID: "cal-002", CaseID: "w1-0005", From: "fixed", Spoken: "Tout moun fèt lib.", Expect: map[string]string{"faithfulness": "pass", "tone": "pass"}},
	}
	inputs := []judge.Input{{Lang: "ht", Answer: items[0].Spoken}, {Lang: "ht", Answer: items[1].Spoken}}

	// Two calls per item. cal-001 agrees both times. cal-002: the first call
	// disagrees on tone, the second fails.
	model := &scriptedModel{replies: []string{
		judgeReply(t, "fail", "pass", "na", "pass", "pass"),
		judgeReply(t, "fail", "fail", "na", "pass", "pass"),
		judgeReply(t, "pass", "pass", "na", "pass", "fail"),
		"ERR",
	}}
	j := &judge.Judge{Client: model, ModelID: "fake", Prompt: "P", PromptVersion: "judge@abc"}

	var saved []calibrationRecord
	save := func(r calibrationRecord) error { saved = append(saved, r); return nil }
	var out strings.Builder

	tally, err := runCalibration(context.Background(), &out, j, items, inputs, 2, save)
	if err != nil {
		t.Fatalf("runCalibration returned an error: %v", err)
	}

	if model.calls != 4 || len(saved) != 4 {
		t.Fatalf("calls = %d, saved = %d, want 4 and 4", model.calls, len(saved))
	}
	if saved[1].ID != "cal-001" || saved[1].Run != 2 || saved[3].Judge.Error == "" {
		t.Errorf("saved records out of order or missing the error: %+v", saved)
	}

	report := out.String()
	for _, want := range []string{
		"cal-001  w1-0005  run 1/2  (from gemma-run1.jsonl)\n  ✓ faithfulness  fail\n  · not scored: unsupported pass, completeness na, language pass, tone pass\n",
		"cal-002  w1-0005  run 1/2  (from fixed)\n  ✓ faithfulness  pass\n  x tone  want pass, got fail — tone reason\n",
		"cal-002  w1-0005  run 2/2  (from fixed)\n  ERROR — judge call: status 529: overloaded\n",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("report missing:\n%s\nin:\n%s", want, report)
		}
	}

	var summary strings.Builder
	if err := tally.write(&summary); err != nil {
		t.Fatal(err)
	}
	wantSummary := "agreement by criterion:\n" +
		"faithfulness  3/4\n" +
		"tone          0/2\n" +
		"agreement by item (calls where every label agreed):\n" +
		"cal-001  2/2\n" +
		"cal-002  0/2\n" +
		"overall: 3/6 labeled verdicts agreed (50.0%)\n" +
		"judge errors: 1\n"
	if summary.String() != wantSummary {
		t.Errorf("summary =\n%s\nwant\n%s", summary.String(), wantSummary)
	}
	if tally.allAgreed() {
		t.Error("allAgreed() = true, want false")
	}
}

func TestCalibrationAllAgreed(t *testing.T) {
	tally := newCalibrationTally()
	rec := judge.Record{Result: judge.Result{Criteria: []judge.Criterion{{Name: judge.Faithfulness, Verdict: judge.Fail, Reason: "r"}}}}
	expect := map[string]string{judge.Faithfulness: judge.Fail}
	tally.add("cal-001", rec, judge.Compare(expect, rec))
	tally.add("cal-001", rec, judge.Compare(expect, rec))
	if !tally.allAgreed() {
		t.Error("allAgreed() = false, want true")
	}

	var out strings.Builder
	if err := tally.write(&out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "judge errors") {
		t.Errorf("no errors, but the summary has an errors line:\n%s", out.String())
	}

	// A failed call agrees with nothing, even an item with no labels left.
	tally.add("cal-001", judge.Record{Error: "timeout"}, judge.Compare(expect, judge.Record{Error: "timeout"}))
	if tally.allAgreed() {
		t.Error("allAgreed() = true after a judge error, want false")
	}
}
