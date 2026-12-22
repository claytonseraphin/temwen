package kreyolrules

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func writeRules(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "rules.jsonl")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write test file: %v", err)
	}
	return path
}

func TestLoad(t *testing.T) {
	path := writeRules(t, `{"avoid": "nòt esklav", "prefer": ["fèt esklav"], "note": "garbled"}

{"avoid": "gouvènen", "prefer": ["gouvène", "gouvènè"], "auto_fix": true, "kind": "spelling"}
`)
	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned an error: %v", err)
	}
	want := []Rule{
		{Avoid: "nòt esklav", Prefer: []string{"fèt esklav"}, Note: "garbled", Kind: KindGrammar},
		{Avoid: "gouvènen", Prefer: []string{"gouvène", "gouvènè"}, AutoFix: true, Kind: KindSpelling},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Load() = %+v, want %+v", got, want)
	}
}

func TestLoadErrors(t *testing.T) {
	const valid = `{"avoid": "Angle", "prefer": ["Anglè"]}` + "\n"

	tests := []struct {
		name    string
		content string
		wantErr string
	}{
		{"invalid JSON", valid + `{"avoid": "a",`, "line 2"},
		{"prefer is a string", valid + `{"avoid": "a", "prefer": "b"}`, "line 2: json: cannot unmarshal string"},
		{"unknown field", valid + `{"avoid": "a", "prefer": ["b"], "notes": "c"}`, `line 2: json: unknown field "notes"`},
		{"missing avoid", valid + `{"prefer": ["b"]}`, "line 2: avoid and prefer are required"},
		{"missing prefer", valid + `{"avoid": "a"}`, "line 2: avoid and prefer are required"},
		{"unknown kind", valid + `{"avoid": "a", "prefer": ["b"], "kind": "typo"}`, `line 2: unknown kind "typo"`},
		{"empty prefer list", valid + `{"avoid": "a", "prefer": []}`, "line 2: avoid and prefer are required"},
		{"empty phrase in prefer", valid + `{"avoid": "a", "prefer": ["b", " "]}`, "line 2: prefer has an empty phrase"},
		{"duplicate, counting the blank line", valid + "\n" + valid, `line 3: duplicate avoid: "Angle"`},
		{"duplicate in another case", valid + `{"avoid": "angle", "prefer": ["Anglè"]}`, `line 2: duplicate avoid: "angle"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Load(writeRules(t, tt.content))
			if err == nil {
				t.Fatalf("expected an error containing %q, got nil", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected an error containing %q, got %q", tt.wantErr, err)
			}
		})
	}
}

func TestLoadMissingFile(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "does-not-exist.jsonl"))
	if err == nil {
		t.Fatal("expected an error for a missing file, got nil")
	}
	if !strings.Contains(err.Error(), "reading kreyol rules") {
		t.Errorf("expected a reading kreyol rules error, got %q", err)
	}
}

func TestRender(t *testing.T) {
	tests := []struct {
		name  string
		rules []Rule
		want  string
	}{
		{"no rules", nil, ""},
		{"one choice", []Rule{{Avoid: "Angle", Prefer: []string{"Anglè"}}}, `Write "Anglè", not "Angle".`},
		{"two choices", []Rule{{Avoid: "gouvènen", Prefer: []string{"gouvène", "gouvènè"}}}, `Write "gouvène" (or "gouvènè"), not "gouvènen".`},
		{"three choices", []Rule{{Avoid: "x", Prefer: []string{"a", "b", "c"}}}, `Write "a" (or "b", "c"), not "x".`},
		{
			"one line per rule, notes left out",
			[]Rule{
				{Avoid: "Angle", Prefer: []string{"Anglè"}, Note: "Spelling."},
				{Avoid: "nòt esklav", Prefer: []string{"fèt esklav"}},
			},
			"Write \"Anglè\", not \"Angle\".\nWrite \"fèt esklav\", not \"nòt esklav\".",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Render(tt.rules); got != tt.want {
				t.Errorf("Render() = %q\nwant         %q", got, tt.want)
			}
		})
	}
}
