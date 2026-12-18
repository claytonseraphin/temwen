package sources

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeSources(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "sources.jsonl")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write test file: %v", err)
	}
	return path
}

func TestLoadSources(t *testing.T) {
	path := writeSources(t, `{"id": "w1-001", "shelf": "w1", "title": "T1", "date": "1793-08-29", "type": "primary", "lang": "fr", "rights": ["pd-fr"], "text": "Full text."}

{"id": "w1-002", "shelf": "w1", "title": "T2", "type": "notes", "rights": ["notes"], "text": "Notes."}
`)
	got, err := LoadSources(path)
	if err != nil {
		t.Fatalf("LoadSources returned an error: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d sources, want 2 (the blank line should be skipped)", len(got))
	}
	if s := got["w1-001"]; s.Date != "1793-08-29" || s.Rights[0] != "pd-fr" || s.Text != "Full text." {
		t.Errorf("w1-001 = %+v, fields not decoded as expected", s)
	}
}

func TestLoadSourcesErrors(t *testing.T) {
	const valid = `{"id": "w1-001", "shelf": "w1", "title": "T1"}` + "\n"

	tests := []struct {
		name    string
		content string
		wantErr string
	}{
		{"unknown field", valid + `{"id": "w1-002", "shelf": "w1", "title": "T2", "right": ["pd-us"]}`, `line 2: json: unknown field "right"`},
		{"trailing comma", valid + `{"id": "w1-002", "shelf": "w1", "title": "T2"},`, "line 2: unexpected data after the JSON object"},
		{"missing title", valid + `{"id": "w1-002", "shelf": "w1"}`, "line 2: source id, shelf and title are required"},
		{"duplicate id", valid + valid, `line 2: duplicate source id "w1-001"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := LoadSources(writeSources(t, tt.content))
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected an error containing %q, got %v", tt.wantErr, err)
			}
		})
	}
}
