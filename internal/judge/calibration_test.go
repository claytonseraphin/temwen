package judge

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func writeCalibration(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "judge-calibration.jsonl")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// knownWitnesses stands in for the registry's witness IDs.
var knownWitnesses = map[string]bool{"w1": true, "w2": true}

const validItem = `{"id": "cal-001", "status": "approved", "case_id": "w1-0005", "witness": "w1", "from": "run.jsonl", "spoken": "Tout moun fèt esklav.", "expect": {"faithfulness": "fail"}, "note": "born free, not born enslaved"}`

func TestLoadCalibration(t *testing.T) {
	path := writeCalibration(t, validItem+"\n\n"+
		`{"id": "cal-002", "status": "draft", "case_id": "w1-0001", "witness": "w1", "from": "run2.jsonl", "spoken": "A.", "expect": {"faithfulness": "pass", "completeness": "pass"}}`+"\n")

	items, err := LoadCalibration(path, knownWitnesses)
	if err != nil {
		t.Fatalf("LoadCalibration returned an error: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("got %d items, want 2 (the blank line should be skipped)", len(items))
	}
	want := CalibrationItem{
		ID: "cal-001", Status: StatusApproved, CaseID: "w1-0005", Witness: "w1", From: "run.jsonl", Spoken: "Tout moun fèt esklav.",
		Expect: map[string]string{"faithfulness": "fail"}, Note: "born free, not born enslaved",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Errorf("item = %+v, want %+v", items[0], want)
	}
	if items[1].Note != "" || len(items[1].Expect) != 2 {
		t.Errorf("second item = %+v, note is optional and expect has 2 verdicts", items[1])
	}
}

func TestLoadCalibrationErrors(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr string
	}{
		{"missing spoken", `{"id": "cal-001", "status": "approved", "case_id": "w1-0005", "witness": "w1", "from": "r", "expect": {"tone": "pass"}}`, "line 1: id, case_id, from and spoken are required"},
		{"missing from", `{"id": "cal-001", "status": "approved", "case_id": "w1-0005", "witness": "w1", "spoken": "A.", "expect": {"tone": "pass"}}`, "line 1: id, case_id, from and spoken are required"},
		{"no expected verdict", `{"id": "cal-001", "status": "approved", "case_id": "w1-0005", "witness": "w1", "from": "r", "spoken": "A.", "expect": {}}`, "line 1: expect needs at least one verdict"},
		{"unknown criterion", `{"id": "cal-001", "status": "approved", "case_id": "w1-0005", "witness": "w1", "from": "r", "spoken": "A.", "expect": {"accuracy": "pass"}}`, `line 1: expect: unknown criterion "accuracy"`},
		{"bad verdict", `{"id": "cal-001", "status": "approved", "case_id": "w1-0005", "witness": "w1", "from": "r", "spoken": "A.", "expect": {"tone": "FAIL"}}`, `line 1: expect: tone: verdict "FAIL"`},
		{"na outside completeness", `{"id": "cal-001", "status": "approved", "case_id": "w1-0005", "witness": "w1", "from": "r", "spoken": "A.", "expect": {"tone": "na"}}`, `expect: tone: "na" is only allowed for completeness`},
		{"unknown field", `{"id": "cal-001", "status": "approved", "case_id": "w1-0005", "witness": "w1", "from": "r", "spoken": "A.", "expect": {"tone": "pass"}, "verdict": "pass"}`, `line 1: json: unknown field "verdict"`},
		{"missing status", `{"id": "cal-001", "case_id": "w1-0005", "witness": "w1", "from": "r", "spoken": "A.", "expect": {"tone": "pass"}}`, `line 1: status "", want "draft" or "approved"`},
		{"unknown status", `{"id": "cal-001", "status": "ok", "case_id": "w1-0005", "witness": "w1", "from": "r", "spoken": "A.", "expect": {"tone": "pass"}}`, `line 1: status "ok", want "draft" or "approved"`},
		{"missing witness", `{"id": "cal-007", "status": "approved", "case_id": "w1-0005", "from": "r", "spoken": "A.", "expect": {"tone": "pass"}}`, "line 1: cal-007: witness is required"},
		{"unknown witness", `{"id": "cal-007", "status": "approved", "case_id": "w3-0001", "witness": "w3", "from": "r", "spoken": "A.", "expect": {"tone": "pass"}}`, `line 1: cal-007: unknown witness "w3", want one of: w1, w2`},
		{"duplicate id", validItem + "\n" + validItem, `line 2: duplicate id "cal-001"`},
		{"invalid JSON", "{", "line 1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := LoadCalibration(writeCalibration(t, tt.content), knownWitnesses)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected an error containing %q, got %v", tt.wantErr, err)
			}
		})
	}

	if _, err := LoadCalibration(filepath.Join(t.TempDir(), "missing.jsonl"), knownWitnesses); err == nil || !strings.Contains(err.Error(), "read calibration") {
		t.Errorf("missing file: error = %v", err)
	}
}

func TestCheckQuestionType(t *testing.T) {
	tests := []struct {
		name         string
		expect       map[string]string
		questionType string
		wantErr      string
	}{
		{"no completeness label", map[string]string{"faithfulness": "fail"}, "", ""},
		{"graded on a person question", map[string]string{"completeness": "pass"}, PersonQuestion, ""},
		{"na on another question", map[string]string{"completeness": "na"}, "", ""},
		{"graded on another question", map[string]string{"completeness": "fail"}, "", `cal-x: expects completeness "fail" but case w1-0005 has no question_type "person"`},
		{"na on a person question", map[string]string{"completeness": "na"}, PersonQuestion, `cal-x: expects completeness "na" but case w1-0005 is a person question`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			it := CalibrationItem{ID: "cal-x", CaseID: "w1-0005", Expect: tt.expect}
			err := it.CheckQuestionType(tt.questionType)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected an error containing %q, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestCompare(t *testing.T) {
	rec := Record{Result: Result{Criteria: []Criterion{
		{Name: Faithfulness, Verdict: Fail, Reason: "reverses w1-002"},
		{Name: Unsupported, Verdict: Pass, Reason: "nothing added"},
		{Name: Completeness, Verdict: NA, Reason: "not a person question"},
		{Name: Language, Verdict: Pass, Reason: "natural"},
		{Name: Tone, Verdict: Pass, Reason: "plain"},
	}}}
	// Map order is random; Compare must still follow Criteria() order.
	expect := map[string]string{Tone: Fail, Faithfulness: Fail}

	want := []Agreement{
		{Criterion: Faithfulness, Want: Fail, Got: Fail, Reason: "reverses w1-002", Agree: true},
		{Criterion: Tone, Want: Fail, Got: Pass, Reason: "plain", Agree: false},
	}
	if got := Compare(expect, rec); !reflect.DeepEqual(got, want) {
		t.Errorf("Compare() = %+v, want %+v", got, want)
	}

	errored := Record{Error: "judge call: timeout"}
	for _, a := range Compare(expect, errored) {
		if a.Agree || a.Got != "" {
			t.Errorf("judge error: %+v, want no verdict and no agreement", a)
		}
	}
}

func TestApproved(t *testing.T) {
	items := []CalibrationItem{
		{ID: "cal-001", Status: StatusDraft},
		{ID: "cal-002", Status: StatusApproved},
		{ID: "cal-003", Status: StatusDraft},
		{ID: "cal-004", Status: StatusApproved},
	}
	approved, drafts := Approved(items)
	var ids []string
	for _, it := range approved {
		ids = append(ids, it.ID)
	}
	if want := []string{"cal-002", "cal-004"}; !reflect.DeepEqual(ids, want) {
		t.Errorf("approved = %v, want %v", ids, want)
	}
	if want := []string{"cal-001", "cal-003"}; !reflect.DeepEqual(drafts, want) {
		t.Errorf("drafts = %v, want %v", drafts, want)
	}
}
