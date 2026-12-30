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

// known is the registry's witness set the tests load against.
var known = map[string]bool{"w1": true, "w2": true}

func TestLoad(t *testing.T) {
	path := writeGlossary(t, `{"kreyol": "Tousen Louvèti", "french": "Toussaint Louverture", "type": "person"}

{"kreyol": "esklavaj", "english": "slavery", "type": "term", "aliases": ["sistèm esklavaj"]}
`)
	got, err := Load(path, known)
	if err != nil {
		t.Fatalf("Load returned an error: %v", err)
	}
	if len(got) != 2 || got[0].French != "Toussaint Louverture" || got[1].Aliases[0] != "sistèm esklavaj" {
		t.Errorf("Load() = %+v, fields not decoded as expected", got)
	}
}

const (
	okapW1 = `{"kreyol": "Okap", "french": "Cap-Français", "type": "place", "witnesses": ["w1"]}`
	okapW2 = `{"kreyol": "Okap", "french": "Cap-Haïtien", "type": "place", "witnesses": ["w2"]}`
)

// The same Kreyòl form for different witnesses is not a duplicate.
func TestLoadSameFormForDifferentWitnesses(t *testing.T) {
	got, err := Load(writeGlossary(t, okapW1+"\n"+okapW2+"\n"), known)
	if err != nil {
		t.Fatalf("Load returned an error: %v", err)
	}
	if len(got) != 2 || got[0].Witnesses[0] != "w1" || got[1].Witnesses[0] != "w2" {
		t.Errorf("Load() = %+v, want both Okap entries with their witnesses", got)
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
		{"duplicate", valid + valid, `line 2: duplicate entry: "esklavaj" overlaps line 1: both are shared by every witness`},
		{"unknown witness", valid + `{"kreyol": "Okap", "type": "place", "witnesses": ["w1", "w3"]}`, `line 2: unknown witness "w3" in witnesses: it must be a witness in the registry (a planned witness such as w3 needs its registry entry first)`},
		{"empty witness id", valid + `{"kreyol": "Okap", "type": "place", "witnesses": [""]}`, `line 2: unknown witness ""`},
		{"witness listed twice", valid + `{"kreyol": "Okap", "type": "place", "witnesses": ["w1", "w1"]}`, `line 2: witness "w1" is listed twice`},
		{"two entries for w1", valid + okapW1 + "\n" + `{"kreyol": "Okap", "type": "place", "witnesses": ["w2", "w1"]}`, `line 3: duplicate entry: "Okap" overlaps line 2: both are for w1`},
		{"shared, then for w1", valid + `{"kreyol": "Okap", "type": "place"}` + "\n" + okapW1, `line 3: duplicate entry: "Okap" overlaps line 2: the earlier entry is shared by every witness`},
		{"for w1, then shared", valid + okapW1 + "\n" + `{"kreyol": "Okap", "type": "place"}`, `line 3: duplicate entry: "Okap" overlaps line 2: this entry is shared by every witness`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Load(writeGlossary(t, tt.content), known)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected an error containing %q, got %v", tt.wantErr, err)
			}
		})
	}
}
