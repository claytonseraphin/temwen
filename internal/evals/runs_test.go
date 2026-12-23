package evals

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/claytonseraphin/temwen/internal/judge"
)

func TestRunFileName(t *testing.T) {
	// 20:04 in UTC-5 is 01:04 the next day in UTC.
	start := time.Date(2026, 12, 13, 20, 4, 5, 0, time.FixedZone("EST", -5*60*60))

	tests := []struct {
		name    string
		version string
		model   string
		want    string
	}{
		{"version is used as is", "witness-1@0123456789ab", "claude-haiku", "20261214T010405Z-witness-1@0123456789ab-claude-haiku.jsonl"},
		{"slash in model ID", "v1", "org/model", "20261214T010405Z-v1-org_model.jsonl"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := RunFileName(start, tt.version, tt.model); got != tt.want {
				t.Errorf("RunFileName() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRunLogWrite(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "evals", "runs") // does not exist yet
	runLog, err := CreateRunLog(dir, "run.jsonl")
	if err != nil {
		t.Fatalf("CreateRunLog returned an error: %v", err)
	}

	answered := RunRecord{
		CaseID:         "w1-0001",
		Model:          "claude-haiku",
		PromptVersion:  "witness-1@0123456789ab",
		GitCommit:      "0424681",
		GitDirty:       true,
		RawAnswer:      "Premye liy <1794>.\nSOURCES: w1-003\nHANDOFF: w2",
		Cited:          []string{"w1-003"},
		SpokenRaw:      "Yo te abolisyon li.",
		SpokenFixed:    "Yo te aboli li.",
		AutofixApplied: []string{"te abolisyon→te aboli"},
		Handoff:        "w2",
		Checks: []CheckResult{
			{Name: "finished", Pass: true, Detail: "finish_reason=stop"},
			{Name: "no_numbers", Pass: false, Detail: "1794"},
		},
		InputTokens:  900,
		OutputTokens: 40,
		LatencyMS:    1250,
		Routed:       true,
	}
	errored := RunRecord{CaseID: "w1-0002", Model: "claude-haiku", PromptVersion: "witness-1@0123456789ab", GitCommit: "0424681", Error: "timeout"}

	for _, r := range []RunRecord{answered, errored} {
		if err := runLog.Write(r); err != nil {
			t.Fatalf("Write returned an error: %v", err)
		}
	}

	// Read before Close: records must already be on disk if a run is stopped.
	data, err := os.ReadFile(runLog.Path())
	if err != nil {
		t.Fatal(err)
	}
	if err := runLog.Close(); err != nil {
		t.Fatalf("Close returned an error: %v", err)
	}

	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d lines, want 2:\n%s", len(lines), data)
	}

	var got RunRecord
	if err := json.Unmarshal([]byte(lines[0]), &got); err != nil {
		t.Fatalf("line 1 is not valid JSON: %v", err)
	}
	if !reflect.DeepEqual(got, answered) {
		t.Errorf("record = %+v, want %+v", got, answered)
	}
	if !strings.Contains(lines[0], `"routed":true`) {
		t.Errorf("line 1 should contain \"routed\":true, got: %s", lines[0])
	}
	if !strings.Contains(lines[0], `{"name":"no_numbers","pass":false,"detail":"1794"}`) {
		t.Errorf("checks are not stored with lowercase keys: %s", lines[0])
	}

	for _, want := range []string{`"git_commit":"0424681"`, `"git_dirty":false`, `"cited":[]`, `"checks":[]`, `"error":"timeout"`, `"routed":false`, `"autofix_applied":[]`} {
		if !strings.Contains(lines[1], want) {
			t.Errorf("line 2 should contain %s, got: %s", want, lines[1])
		}
	}
}

func TestCreateRunLogDoesNotOverwrite(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "run.jsonl"), []byte("earlier run\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := CreateRunLog(dir, "run.jsonl")
	if err == nil {
		t.Fatal("expected an error for an existing run file, got nil")
	}
	if !strings.Contains(err.Error(), "create run file") {
		t.Errorf("expected a create run file error, got %q", err)
	}
}

func TestRunLogWriteJudge(t *testing.T) {
	runLog, err := CreateRunLog(t.TempDir(), "run.jsonl")
	if err != nil {
		t.Fatal(err)
	}

	judged := RunRecord{CaseID: "w1-0001", Judge: &judge.Record{
		Model:         "claude-opus-judge",
		PromptVersion: "judge@0123456789ab",
		Result: judge.Result{Criteria: []judge.Criterion{
			{Name: judge.Faithfulness, Verdict: judge.Fail, Reason: `"fèt esklav" reverses w1-002`},
		}},
		Raw:          "{...}",
		InputTokens:  3000,
		OutputTokens: 400,
		LatencyMS:    9000,
	}}
	judgeFailed := RunRecord{CaseID: "w1-0002", Judge: &judge.Record{Model: "claude-opus-judge", Error: "parse judge reply: missing \"tone\""}}
	notJudged := RunRecord{CaseID: "w1-0003"}

	for _, r := range []RunRecord{judged, judgeFailed, notJudged} {
		if err := runLog.Write(r); err != nil {
			t.Fatalf("Write returned an error: %v", err)
		}
	}
	if err := runLog.Close(); err != nil {
		t.Fatal(err)
	}
	if judgeFailed.Judge.Criteria != nil {
		t.Error("Write changed the caller's judge record")
	}

	data, err := os.ReadFile(runLog.Path())
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("got %d lines, want 3:\n%s", len(lines), data)
	}

	var got RunRecord
	if err := json.Unmarshal([]byte(lines[0]), &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Judge, judged.Judge) {
		t.Errorf("judge = %+v, want %+v", got.Judge, judged.Judge)
	}
	if !strings.Contains(lines[1], `"criteria":[]`) {
		t.Errorf("a failed judge call should write \"criteria\":[], got: %s", lines[1])
	}
	// Records of runs without -judge have no judge key, like older run files.
	if strings.Contains(lines[2], `"judge"`) {
		t.Errorf("unjudged record should have no judge key, got: %s", lines[2])
	}
}
