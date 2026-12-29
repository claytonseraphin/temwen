package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeGlossaryRegistry creates a registry with witnesses w1 and w2, whose
// prompts and the judge prompt print only the glossary, and the given glossary.
func writeGlossaryRegistry(t *testing.T, glossaryContent string) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"config/registry.yaml": `default_model: m1
glossary: ../data/glossary.jsonl
judge_model: m1
judge_prompt: ../prompts/judge.md
models:
  m1: { provider: openai-compatible, url: "http://localhost:8080", max_tokens: 250 }
witnesses:
  w1: { prompt: ../prompts/witness-1.md }
  w2: { prompt: ../prompts/witness-2.md }
`,
		"prompts/witness-1.md": "{{glossary}}",
		"prompts/witness-2.md": "{{glossary}}",
		"prompts/judge.md":     "{{glossary}}",
		"data/glossary.jsonl":  glossaryContent,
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
	return filepath.Join(dir, "config", "registry.yaml")
}

const (
	sharedEntry = `{"kreyol": "esklavaj", "french": "esclavage", "type": "term"}`
	okapW1      = `{"kreyol": "Okap", "french": "Cap-Français", "type": "place", "witnesses": ["w1"]}`
	okapW2      = `{"kreyol": "Okap", "french": "Cap-Haïtien", "type": "place", "witnesses": ["w2"]}`
)

// Each witness, and the judge grading it, sees the shared entries and its own.
func TestLoadGlossaryPerWitness(t *testing.T) {
	tests := []struct {
		name     string
		glossary string
		want     map[string]string // witness → rendered glossary
	}{
		{
			name:     "shared entry: every witness",
			glossary: sharedEntry,
			want:     map[string]string{"w1": "esklavaj (esclavage)", "w2": "esklavaj (esclavage)"},
		},
		{
			name:     "entry for w1: w1 only",
			glossary: sharedEntry + "\n" + okapW1,
			want:     map[string]string{"w1": "esklavaj (esclavage), Okap (Cap-Français)", "w2": "esklavaj (esclavage)"},
		},
		{
			name:     "Okap for w1 and for w2: each sees its own",
			glossary: okapW1 + "\n" + sharedEntry + "\n" + okapW2,
			want:     map[string]string{"w1": "Okap (Cap-Français), esklavaj (esclavage)", "w2": "esklavaj (esclavage), Okap (Cap-Haïtien)"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reg, err := Load(writeGlossaryRegistry(t, tt.glossary))
			if err != nil {
				t.Fatalf("Load returned an error: %v", err)
			}
			for id, want := range tt.want {
				w := reg.Witnesses[id]
				if w.PromptText != want {
					t.Errorf("%s PromptText = %q, want %q", id, w.PromptText, want)
				}
				if w.JudgePromptText != want {
					t.Errorf("%s JudgePromptText = %q, want %q", id, w.JudgePromptText, want)
				}
				if wantVersion := ComputePromptVersion("judge.md", want); w.JudgePromptVersion != wantVersion {
					t.Errorf("%s JudgePromptVersion = %q, want %q", id, w.JudgePromptVersion, wantVersion)
				}
			}
		})
	}
}

// An entry for w2 only changes w2's versions, the witness's and the judge's.
func TestGlossaryEntryChangesOnlyItsWitnessVersion(t *testing.T) {
	before, err := Load(writeGlossaryRegistry(t, sharedEntry))
	if err != nil {
		t.Fatal(err)
	}
	after, err := Load(writeGlossaryRegistry(t, sharedEntry+"\n"+okapW2))
	if err != nil {
		t.Fatal(err)
	}

	b1, a1 := before.Witnesses["w1"], after.Witnesses["w1"]
	if b1.PromptVersion != a1.PromptVersion || b1.JudgePromptVersion != a1.JudgePromptVersion {
		t.Errorf("w1 versions changed: %s → %s, %s → %s", b1.PromptVersion, a1.PromptVersion, b1.JudgePromptVersion, a1.JudgePromptVersion)
	}
	b2, a2 := before.Witnesses["w2"], after.Witnesses["w2"]
	if b2.PromptVersion == a2.PromptVersion || b2.JudgePromptVersion == a2.JudgePromptVersion {
		t.Errorf("w2 versions did not change: %s, %s", a2.PromptVersion, a2.JudgePromptVersion)
	}
}

func TestLoadGlossaryWitnessErrors(t *testing.T) {
	tests := []struct {
		name     string
		glossary string
		wantErr  string
	}{
		{"planned witness not in the registry", sharedEntry + "\n" + `{"kreyol": "Okap", "type": "place", "witnesses": ["w3"]}`, `line 2: unknown witness "w3" in witnesses`},
		{"two shared Okap entries", `{"kreyol": "Okap", "type": "place"}` + "\n" + `{"kreyol": "Okap", "type": "place"}`, `line 2: duplicate entry: "Okap"`},
		{"two Okap entries for w1", okapW1 + "\n" + okapW1, `line 2: duplicate entry: "Okap" overlaps line 1: both are for w1`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Load(writeGlossaryRegistry(t, tt.glossary))
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected an error containing %q, got %v", tt.wantErr, err)
			}
		})
	}
}
