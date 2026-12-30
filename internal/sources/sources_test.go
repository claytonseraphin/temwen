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

func TestLoadSourcesPerspectiveAndLiterature(t *testing.T) {
	path := writeSources(t, `{"id": "w2-002", "shelf": "w2", "title": "Ardouin", "type": "notes", "perspective": "elite and mulâtre perspective (Ardouin)", "text": "Notes."}
{"id": "w2-005", "shelf": "w2", "title": "Pitite-Caille", "type": "literature", "perspective": "satirical novel (Lhérisson)", "text": "Passage."}
{"id": "w2-001", "shelf": "w2", "title": "Acte", "type": "primary", "text": "Texte."}
`)
	got, err := LoadSources(path)
	if err != nil {
		t.Fatalf("LoadSources returned an error: %v", err)
	}

	tests := []struct {
		id              string
		wantType        string
		wantPerspective string
	}{
		{"w2-002", "notes", "elite and mulâtre perspective (Ardouin)"},
		{"w2-005", "literature", "satirical novel (Lhérisson)"},
		{"w2-001", "primary", ""},
	}
	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			s, ok := got[tt.id]
			if !ok {
				t.Fatalf("source %s not loaded", tt.id)
			}
			if s.Type != tt.wantType || s.Perspective != tt.wantPerspective {
				t.Errorf("type=%q perspective=%q, want type=%q perspective=%q",
					s.Type, s.Perspective, tt.wantType, tt.wantPerspective)
			}
		})
	}
}

func TestBlock(t *testing.T) {
	tests := []struct {
		name string
		s    Source
		want string
	}{
		{
			"no perspective",
			Source{ID: "w1-001", Title: "Camp Turel", Date: "1793-08-29", Type: "primary", Text: "Full text."},
			"<source id=\"w1-001\" title=\"Camp Turel\" date=\"1793-08-29\" type=\"primary\">\nFull text.\n</source>",
		},
		{
			"with perspective",
			Source{ID: "w2-002", Title: "Ardouin", Date: "1853", Type: "notes", Perspective: "elite and mulâtre perspective (Ardouin)", Text: "Notes."},
			"<source id=\"w2-002\" title=\"Ardouin\" date=\"1853\" type=\"notes\" perspective=\"elite and mulâtre perspective (Ardouin)\">\nNotes.\n</source>",
		},
		{
			"literature",
			Source{ID: "w2-005", Title: "Pitite-Caille", Date: "1905", Type: "literature", Perspective: "satirical novel (Lhérisson)", Text: "Passage."},
			"<source id=\"w2-005\" title=\"Pitite-Caille\" date=\"1905\" type=\"literature\" perspective=\"satirical novel (Lhérisson)\">\nPassage.\n</source>",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Block(tt.s); got != tt.want {
				t.Errorf("Block() =\n%s\nwant\n%s", got, tt.want)
			}
		})
	}
}
