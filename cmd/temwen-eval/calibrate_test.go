package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/claytonseraphin/temwen/internal/config"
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
	data := map[string]calibrationData{
		"w1": {
			cases: []evals.Case{
				{CaseID: "w1-0001", Witness: "w1", Lang: "ht", Question: "Ki moun ki te Tousen?", QuestionType: judge.PersonQuestion, SourceIDs: []string{"w1-001"}},
				{CaseID: "w1-0005", Witness: "w1", Lang: "ht", Question: "Konstitisyon 1801?", SourceIDs: []string{"w1-002"}},
				{CaseID: "w1-0007", Witness: "w2", Lang: "ht", Question: "mislabeled"},
				{CaseID: "w1-0099", Witness: "w1", Lang: "ht", Question: "?", SourceIDs: []string{"w1-404"}},
			},
			sources: map[string]sources.Source{"w1-001": {ID: "w1-001"}, "w1-002": {ID: "w1-002"}},
		},
		"w2": {
			cases:   []evals.Case{{CaseID: "w2-0003", Witness: "w2", Lang: "ht", Question: "Kòd Riral?", SourceIDs: []string{"w2-003"}}},
			sources: map[string]sources.Source{"w2-003": {ID: "w2-003"}},
		},
	}
	item := func(witness, caseID string, expect map[string]string) judge.CalibrationItem {
		return judge.CalibrationItem{ID: "cal-x", CaseID: caseID, Witness: witness, From: "r", Spoken: "spoken " + caseID, Expect: expect}
	}

	inputs, err := calibrationInputs([]judge.CalibrationItem{
		item("w1", "w1-0005", map[string]string{"faithfulness": "fail"}),
		item("w1", "w1-0001", map[string]string{"completeness": "pass"}),
		item("w2", "w2-0003", map[string]string{"unsupported": "fail"}),
	}, data)
	if err != nil {
		t.Fatalf("calibrationInputs returned an error: %v", err)
	}
	if len(inputs) != 3 || inputs[0].Answer != "spoken w1-0005" || inputs[1].QuestionType != "person" || inputs[1].Sources[0].ID != "w1-001" {
		t.Errorf("inputs = %+v, not built from the items and their cases", inputs)
	}
	if inputs[2].Sources[0].ID != "w2-003" {
		t.Errorf("w2 item got sources %+v, want w2's w2-003", inputs[2].Sources)
	}

	tests := []struct {
		name    string
		item    judge.CalibrationItem
		wantErr string
	}{
		{"unknown case", item("w1", "w1-0404", map[string]string{"tone": "pass"}), `cal-x: unknown case "w1-0404" for witness w1`},
		{"case of another witness", item("w1", "w2-0003", map[string]string{"tone": "pass"}), `cal-x: unknown case "w2-0003" for witness w1`},
		{"mislabeled case", item("w1", "w1-0007", map[string]string{"tone": "pass"}), "cal-x: case w1-0007 is for witness w2, but the item is for w1"},
		{"witness with no data", item("w3", "w3-0001", map[string]string{"tone": "pass"}), "cal-x: no cases or sources loaded for witness w3"},
		{"completeness label on a non-person case", item("w1", "w1-0005", map[string]string{"completeness": "pass"}), `has no question_type "person"`},
		{"unknown source", item("w1", "w1-0099", map[string]string{"tone": "pass"}), `cal-x: case w1-0099: unknown source "w1-404"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := calibrationInputs([]judge.CalibrationItem{tt.item}, data)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected an error containing %q, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestRunCalibration(t *testing.T) {
	items := []judge.CalibrationItem{
		{ID: "cal-001", CaseID: "w1-0005", Witness: "w1", From: "gemma-run1.jsonl", Spoken: "Tout moun fèt esklav.", Expect: map[string]string{"faithfulness": "fail"}},
		{ID: "cal-002", CaseID: "w2-0005", Witness: "w2", From: "fixed", Spoken: "Tout moun fèt lib.", Expect: map[string]string{"faithfulness": "pass", "tone": "pass"}},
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
	judges := map[string]*judge.Judge{
		"w1": {Client: model, ModelID: "fake", Prompt: "P1", PromptVersion: "judge@abc"},
		"w2": {Client: model, ModelID: "fake", Prompt: "P2", PromptVersion: "judge@def"},
	}

	var saved []calibrationRecord
	save := func(r calibrationRecord) error { saved = append(saved, r); return nil }
	var out strings.Builder

	tally, err := runCalibration(context.Background(), &out, judges, items, inputs, 2, save)
	if err != nil {
		t.Fatalf("runCalibration returned an error: %v", err)
	}

	if model.calls != 4 || len(saved) != 4 {
		t.Fatalf("calls = %d, saved = %d, want 4 and 4", model.calls, len(saved))
	}
	if saved[1].ID != "cal-001" || saved[1].Run != 2 || saved[3].Judge.Error == "" || saved[2].Witness != "w2" || saved[2].Judge.PromptVersion != "judge@def" {
		t.Errorf("saved records out of order or missing the error: %+v", saved)
	}

	report := out.String()
	for _, want := range []string{
		"cal-001  w1-0005  w1  run 1/2  (from gemma-run1.jsonl)\n  ✓ faithfulness  fail\n  · not scored: unsupported pass, completeness na, language pass, tone pass\n",
		"cal-002  w2-0005  w2  run 1/2  (from fixed)\n  ✓ faithfulness  pass\n  x tone  want pass, got fail — tone reason\n",
		"cal-002  w2-0005  w2  run 2/2  (from fixed)\n  ERROR — judge call: status 529: overloaded\n",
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
		"agreement by witness:\n" +
		"w1  2/2 labeled verdicts, 2/2 calls where every label agreed\n" +
		"w2  1/4 labeled verdicts, 0/2 calls where every label agreed\n" +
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
	tally.add("cal-001", "w1", rec, judge.Compare(expect, rec))
	tally.add("cal-001", "w1", rec, judge.Compare(expect, rec))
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
	tally.add("cal-001", "w1", judge.Record{Error: "timeout"}, judge.Compare(expect, judge.Record{Error: "timeout"}))
	if tally.allAgreed() {
		t.Error("allAgreed() = true after a judge error, want false")
	}
}

// recordingModel remembers the system prompt of each call and replies with
// reply.
type recordingModel struct {
	reply   string
	systems []string
}

func (m *recordingModel) Chat(_ context.Context, messages []llm.Message) (llm.Reply, error) {
	m.systems = append(m.systems, messages[0].Content)
	return llm.Reply{Content: m.reply, FinishReason: "stop"}, nil
}

// Each item is graded with the judge prompt of its own witness: a w2 item
// never sees a glossary entry tied to w1 only.
func TestCalibrationJudgesPerWitness(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"config/registry.yaml": `default_model: m1
glossary: ../data/glossary.jsonl
judge_model: m1
judge_prompt: ../prompts/judge.md
models:
  m1: { provider: openai-compatible, url: "http://localhost:8080", max_tokens: 250 }
witnesses:
  w1: { prompt: ../prompts/witness.md }
  w2: { prompt: ../prompts/witness.md }
`,
		"prompts/witness.md": "Witness.",
		"prompts/judge.md":   "Terms: {{glossary}}",
		"data/glossary.jsonl": `{"kreyol": "esklavaj", "french": "esclavage", "type": "term"}
{"kreyol": "Okap", "french": "Cap-Français", "type": "place", "witnesses": ["w1"]}
{"kreyol": "Okap", "french": "Cap-Haïtien", "type": "place", "witnesses": ["w2"]}
`,
	}
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	reg, err := config.Load(filepath.Join(dir, "config", "registry.yaml"))
	if err != nil {
		t.Fatal(err)
	}

	model := &recordingModel{reply: judgeReply(t, "pass", "pass", "na", "pass", "pass")}
	judges, err := calibrationJudges(model, "m1", reg, []string{"w1", "w2"})
	if err != nil {
		t.Fatalf("calibrationJudges returned an error: %v", err)
	}
	items := []judge.CalibrationItem{
		{ID: "cal-001", CaseID: "w1-0001", Witness: "w1", Expect: map[string]string{"tone": "pass"}},
		{ID: "cal-002", CaseID: "w2-0001", Witness: "w2", Expect: map[string]string{"tone": "pass"}},
		{ID: "cal-003", CaseID: "w2-0002", Witness: "w2", Expect: map[string]string{"tone": "pass"}},
	}
	inputs := make([]judge.Input, len(items))
	save := func(calibrationRecord) error { return nil }
	if _, err := runCalibration(context.Background(), io.Discard, judges, items, inputs, 1, save); err != nil {
		t.Fatalf("runCalibration returned an error: %v", err)
	}

	if len(model.systems) != 3 {
		t.Fatalf("got %d judge calls, want 3", len(model.systems))
	}
	w1, w2 := model.systems[0], model.systems[1]
	if !strings.Contains(w1, "Cap-Français") || strings.Contains(w1, "Cap-Haïtien") {
		t.Errorf("w1 item's judge prompt = %q, want w1's Okap (Cap-Français) only", w1)
	}
	if !strings.Contains(w2, "Cap-Haïtien") || strings.Contains(w2, "Cap-Français") || !strings.Contains(w2, "esclavage") {
		t.Errorf("w2 item's judge prompt = %q, want the shared entry and w2's Okap (Cap-Haïtien), not w1's", w2)
	}
	if model.systems[2] != w2 {
		t.Errorf("two w2 items got different judge prompts:\n%q\n%q", w2, model.systems[2])
	}

	if _, err := calibrationJudges(model, "m1", reg, []string{"w3"}); err == nil || !strings.Contains(err.Error(), `unknown witness "w3"`) {
		t.Errorf("expected an unknown witness error, got %v", err)
	}
}
