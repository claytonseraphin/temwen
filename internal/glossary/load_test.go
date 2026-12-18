package glossary

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeGlossary(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "glossary.jsonl")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write test file: %v", err)
	}
	return path
}

func TestLoad(t *testing.T) {
	path := writeGlossary(t, `{"kreyol": "Tousen Louvèti", "french": "Toussaint Louverture", "type": "person"}

{"kreyol": "esklavaj", "english": "slavery", "type": "term", "aliases": ["sistèm esklavaj"]}
`)
	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned an error: %v", err)
	}
	if len(got) != 2 || got[0].French != "Toussaint Louverture" || got[1].Aliases[0] != "sistèm esklavaj" {
		t.Errorf("Load() = %+v, fields not decoded as expected", got)
	}
}

func TestLoadErrors(t *testing.T) {
	const valid = `{"kreyol": "esklavaj", "type": "term"}` + "\n"

	tests := []struct {
		name    string
		content string
		wantErr string
	}{
		{"unknown field", valid + `{"kreyol": "Okap", "type": "place", "alias": ["Le Cap"]}`, `line 2: json: unknown field "alias"`},
		{"trailing comma", valid + `{"kreyol": "Okap", "type": "place"},`, "line 2: unexpected data after the JSON object"},
		{"missing kreyol", valid + `{"type": "term"}`, "line 2: kreyol is required"},
		{"unknown type", valid + `{"kreyol": "Okap", "type": "city"}`, `line 2: unknown type "city"`},
		{"duplicate", valid + valid, `line 2: duplicate entry: "esklavaj"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Load(writeGlossary(t, tt.content))
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected an error containing %q, got %v", tt.wantErr, err)
			}
		})
	}
}
