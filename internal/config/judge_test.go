package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeJudgeRegistry creates a registry in config/ whose top-level keys start
// with judgeKeys, with a witness prompt, a judge prompt, a glossary and Kreyòl
// rules in sibling folders, so paths only work if resolved from the registry.
func writeJudgeRegistry(t *testing.T, judgeKeys, judgePrompt string) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"config/registry.yaml": judgeKeys + `default_model: m1
glossary: ../data/glossary.jsonl
kreyol_rules: ../evals/rules.jsonl
models:
  m1: { provider: openai-compatible, url: "http://localhost:8080", max_tokens: 250 }
  big: { provider: openai-compatible, url: "http://localhost:8081", max_tokens: 4000 }
witnesses:
  w1: { prompt: ../prompts/witness-1.md }
`,
		"prompts/witness-1.md": "Witness.",
		"prompts/judge.md":     judgePrompt,
		"data/glossary.jsonl":  `{"kreyol": "Tousen Louvèti", "french": "Toussaint Louverture", "type": "person"}`,
		"evals/rules.jsonl":    `{"avoid": "Angle", "prefer": ["Anglè"]}`,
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

const judgeKeys = "judge_model: big\njudge_prompt: ../prompts/judge.md\n"

func TestLoadJudge(t *testing.T) {
	reg, err := Load(writeJudgeRegistry(t, judgeKeys, "Terms: {{glossary}}\nRules:\n{{kreyol_rules}}\nEnd."))
	if err != nil {
		t.Fatalf("Load returned an error: %v", err)
	}

	if reg.JudgeModel != "big" {
		t.Errorf("JudgeModel = %q, want %q", reg.JudgeModel, "big")
	}
	w := reg.Witnesses["w1"]
	text := w.JudgePromptText
	for _, want := range []string{"Tousen Louvèti", `Write "Anglè", not "Angle".`, "End."} {
		if !strings.Contains(text, want) {
			t.Errorf("JudgePromptText missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "{{") {
		t.Errorf("JudgePromptText still has a placeholder:\n%s", text)
	}
	if want := ComputePromptVersion("judge.md", text); w.JudgePromptVersion != want {
		t.Errorf("JudgePromptVersion = %q, want %q (hash of the rendered prompt)", w.JudgePromptVersion, want)
	}
	if !strings.HasPrefix(w.JudgePromptVersion, "judge@") {
		t.Errorf("JudgePromptVersion = %q, want it to start with judge@", w.JudgePromptVersion)
	}
}

// The judge version must change when the glossary or rules change, even if
// judge.md itself does not: the language verdict depends on them.
func TestJudgePromptVersionFollowsRenderedText(t *testing.T) {
	prompt := "Terms: {{glossary}}"
	a, err := Load(writeJudgeRegistry(t, judgeKeys, prompt))
	if err != nil {
		t.Fatal(err)
	}

	path := writeJudgeRegistry(t, judgeKeys, prompt)
	glossaryPath := filepath.Join(filepath.Dir(path), "..", "data", "glossary.jsonl")
	if err := os.WriteFile(glossaryPath, []byte(`{"kreyol": "Desalin", "french": "Dessalines", "type": "person"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	b, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}

	if a.Witnesses["w1"].JudgePromptVersion == b.Witnesses["w1"].JudgePromptVersion {
		t.Errorf("same version %q for different glossaries", a.Witnesses["w1"].JudgePromptVersion)
	}
}

func TestLoadWithoutJudge(t *testing.T) {
	reg, err := Load(writeJudgeRegistry(t, "", "unused"))
	if err != nil {
		t.Fatalf("Load returned an error: %v", err)
	}
	w := reg.Witnesses["w1"]
	if reg.JudgeModel != "" || w.JudgePromptText != "" || w.JudgePromptVersion != "" {
		t.Errorf("judge fields set without judge keys: %q %q %q",
			reg.JudgeModel, w.JudgePromptText, w.JudgePromptVersion)
	}
}

func TestLoadJudgeErrors(t *testing.T) {
	tests := []struct {
		name      string
		judgeKeys string
		prompt    string
		wantErr   string
	}{
		{"model without prompt", "judge_model: big\n", "x", "judge_model is set but judge_prompt is not"},
		{"prompt without model", "judge_prompt: ../prompts/judge.md\n", "x", "judge_prompt is set but judge_model is not"},
		{"unknown judge model", "judge_model: nope\njudge_prompt: ../prompts/judge.md\n", "x", `judge_model "nope" is not a defined model`},
		{"prompt file not found", "judge_model: big\njudge_prompt: ../prompts/missing.md\n", "x", "judge: read prompt"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Load(writeJudgeRegistry(t, tt.judgeKeys, tt.prompt))
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected an error containing %q, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestRenderPrompt(t *testing.T) {
	tests := []struct {
		name, text, glossary, rules string
		want, wantErr               string
	}{
		{name: "no placeholders", text: "plain", want: "plain"},
		{name: "both", text: "{{glossary}} / {{kreyol_rules}}", glossary: "G", rules: "R", want: "G / R"},
		{name: "repeated", text: "{{glossary}}{{glossary}}", glossary: "G", want: "GG"},
		{name: "glossary missing", text: "{{glossary}}", wantErr: "prompt uses {{glossary}} but no glossary is configured"},
		{name: "rules missing", text: "{{kreyol_rules}}", glossary: "G", wantErr: "prompt uses {{kreyol_rules}} but no kreyol rules are configured"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := renderPrompt(tt.text, tt.glossary, tt.rules)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("expected an error containing %q, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("renderPrompt() = %q, want %q", got, tt.want)
			}
		})
	}
}
