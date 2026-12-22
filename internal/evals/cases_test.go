package evals

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeCases writes content to a temporary cases file and returns its path.
// t.TempDir is deleted automatically when the test ends.
func writeCases(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "cases.jsonl")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write test file: %v", err)
	}
	return path
}

func TestLoadCases(t *testing.T) {
	path := writeCases(t, `{"case_id": "w1-0001", "witness": "w1", "lang": "ht", "question": "Ki moun ki te Tousen Louvèti?", "question_type": "person", "source_ids": ["w1-003"], "expect": {"must_include": ["1794"], "expected_sources": ["w1-003"]}}

{"case_id": "w1-0002", "witness": "w1", "lang": "ht", "question": "Kisa ki te deklanche revolisyon an?", "source_ids": [], "expect": {"no_numbers": true, "max_words": 110}}
`)

	cases, err := LoadCases(path)
	if err != nil {
		t.Fatalf("LoadCases returned an error: %v", err)
	}
	if len(cases) != 2 {
		t.Fatalf("got %d cases, want 2 (the blank line should be skipped)", len(cases))
	}

	first := cases[0]
	if first.CaseID != "w1-0001" || first.Witness != "w1" || first.Lang != "ht" {
		t.Errorf("first case = %+v, fields not decoded as expected", first)
	}
	if len(first.SourceIDs) != 1 || first.SourceIDs[0] != "w1-003" {
		t.Errorf("SourceIDs = %v, want [w1-003]", first.SourceIDs)
	}
	if len(first.Expect.MustInclude) != 1 || first.Expect.MustInclude[0] != "1794" {
		t.Errorf("Expect.MustInclude = %v, want [1794]", first.Expect.MustInclude)
	}
	if first.QuestionType != "person" || cases[1].QuestionType != "" {
		t.Errorf("QuestionType = %q, %q, want \"person\", \"\"", first.QuestionType, cases[1].QuestionType)
	}
	if !cases[1].Expect.NoNumbers {
		t.Error("second case: Expect.NoNumbers = false, want true")
	}
	if first.Expect.MaxWords != 0 || cases[1].Expect.MaxWords != 110 {
		t.Errorf("MaxWords = %d, %d, want 0, 110", first.Expect.MaxWords, cases[1].Expect.MaxWords)
	}
}

func TestLoadCasesErrors(t *testing.T) {
	valid := `{"case_id": "w1-0001", "witness": "w1", "lang": "ht", "question": "Q1"}`

	tests := []struct {
		name    string
		content string
		wantErr string
	}{
		{
			name:    "multi-line record",
			content: valid + "\n{\"case_id\": \"w1-0002\",\n \"witness\": \"w1\", \"question\": \"Q2\"}\n",
			wantErr: "line 2",
		},
		{
			name:    "trailing comma",
			content: valid + ",\n",
			wantErr: "line 1",
		},
		{
			name:    "missing question",
			content: valid + "\n" + `{"case_id": "w1-0002", "witness": "w1"}` + "\n",
			wantErr: "line 2: case_id, witness and question are required",
		},
		{
			name:    "duplicate case_id",
			content: valid + "\n" + valid + "\n",
			wantErr: `line 2: duplicate case_id "w1-0001"`,
		},
		{
			name:    "unknown lang",
			content: valid + "\n" + `{"case_id": "w1-0002", "witness": "w1", "lang": "es", "question": "Q2"}` + "\n",
			wantErr: `line 2: unknown lang "es"`,
		},
		{
			name:    "negative max_words",
			content: valid + "\n" + `{"case_id": "w1-0002", "witness": "w1", "lang": "ht", "question": "Q2", "expect": {"max_words": -5}}` + "\n",
			wantErr: "line 2: max_words must be positive, got -5",
		},
		{
			name:    "max_words outside expect",
			content: valid + "\n" + `{"case_id": "w1-0002", "witness": "w1", "lang": "ht", "question": "Q2", "max_words": 110}` + "\n",
			wantErr: `line 2: json: unknown field "max_words"`,
		},
		{
			name:    "unknown field inside expect",
			content: valid + "\n" + `{"case_id": "w1-0002", "witness": "w1", "lang": "ht", "question": "Q2", "expect": {"must_includes": ["1794"]}}` + "\n",
			wantErr: `line 2: json: unknown field "must_includes"`,
		},
		{
			name:    "missing lang",
			content: valid + "\n" + `{"case_id": "w1-0002", "witness": "w1", "question": "Q2"}` + "\n",
			wantErr: `line 2: unknown lang ""`,
		},
		{
			name:    "unknown question_type",
			content: valid + "\n" + `{"case_id": "w1-0002", "witness": "w1", "lang": "ht", "question": "Q2", "question_type": "event"}` + "\n",
			wantErr: `line 2: unknown question_type "event" (want "person" or none)`,
		},
		{
			name:    "question_type is case-sensitive",
			content: valid + "\n" + `{"case_id": "w1-0002", "witness": "w1", "lang": "ht", "question": "Q2", "question_type": "Person"}` + "\n",
			wantErr: `line 2: unknown question_type "Person"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := LoadCases(writeCases(t, tt.content))
			if err == nil {
				t.Fatalf("expected an error containing %q, got nil", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected an error containing %q, got %q", tt.wantErr, err)
			}
		})
	}
}

func TestLoadCasesMissingFile(t *testing.T) {
	_, err := LoadCases(filepath.Join(t.TempDir(), "does-not-exist.jsonl"))
	if err == nil {
		t.Fatal("expected an error for a missing file, got nil")
	}
}
