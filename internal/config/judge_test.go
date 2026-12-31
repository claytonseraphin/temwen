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
		name, text, glossary, rules, handoffs string
		want, wantErr                         string
	}{
		{name: "no placeholders", text: "plain", want: "plain"},
		{name: "both", text: "{{glossary}} / {{kreyol_rules}}", glossary: "G", rules: "R", want: "G / R"},
		{name: "repeated", text: "{{glossary}}{{glossary}}", glossary: "G", want: "GG"},
		{name: "glossary missing", text: "{{glossary}}", wantErr: "prompt uses {{glossary}} but no glossary is configured"},
		{name: "rules missing", text: "{{kreyol_rules}}", glossary: "G", wantErr: "prompt uses {{kreyol_rules}} but no kreyol rules are configured"},
		{name: "handoff lines", text: "H: {{handoff_lines}}", handoffs: "- x", want: "H: - x"},
		{name: "handoff lines missing", text: "{{handoff_lines}}", wantErr: "prompt uses {{handoff_lines}} but the witness has no handoff"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := renderPrompt(tt.text, tt.glossary, tt.rules, tt.handoffs)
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

// writeHandoffRegistry creates a registry with w1 (later: w2) and w2 (earlier:
// w1, later: w3, not registered yet), whose judge prompt is judgePrompt.
func writeHandoffRegistry(t *testing.T, judgePrompt string) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"config/registry.yaml": `default_model: m1
judge_model: m1
judge_prompt: ../prompts/judge.md
models:
  m1: { provider: openai-compatible, url: "http://localhost:8080", max_tokens: 250 }
witnesses:
  w1:
    era: { start: null, end: "1804-01-01" }
    prompt: ../prompts/witness.md
    handoff:
      w2:
        direction: later
        era: "1804-1915"
        lines: { ht: "W1 later ht.", fr: "W1 later fr.", en: "W1 later en." }
  w2:
    era: { start: "1804-01-01", end: "1915-07-28" }
    prompt: ../prompts/witness.md
    handoff:
      w1:
        direction: earlier
        era: "to-1804"
        lines: { ht: "W2 earlier ht.", fr: "W2 earlier fr.", en: "W2 earlier en." }
      w3:
        direction: later
        era: "1915-1986"
        lines: { ht: "W2 later ht.", fr: "W2 later fr.", en: "W2 later en." }
  w9:
    prompt: ../prompts/witness.md
`,
		"prompts/witness.md": "Witness.",
		"prompts/judge.md":   judgePrompt,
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

func TestRenderHandoffLines(t *testing.T) {
	w := Witness{Handoff: map[string]Handoff{
		"w3": {Direction: Later, Era: "1915-1986", Lines: HandoffLines{HT: "Later ht.", FR: "Later fr.", EN: "Later en."}},
		"w1": {Direction: Earlier, Era: "to-1804", Lines: HandoffLines{HT: "Anvan endepandans lan.", FR: "Avant l'indépendance.", EN: "Before independence."}},
	}}
	want := `- Earlier era (to-1804), handing off to w1:
  - ht: "Anvan endepandans lan."
  - fr: "Avant l'indépendance."
  - en: "Before independence."
- Later era (1915-1986), handing off to w3:
  - ht: "Later ht."
  - fr: "Later fr."
  - en: "Later en."`
	if got := RenderHandoffLines(w); got != want {
		t.Errorf("RenderHandoffLines() =\n%s\nwant\n%s", got, want)
	}
	if got := RenderHandoffLines(Witness{}); got != "" {
		t.Errorf("RenderHandoffLines() with no handoff = %q, want empty", got)
	}
}

// Each witness's judge sees that witness's handoff lines: w2's shows both its
// earlier and its later line, in every language, and none of w1's.
func TestLoadJudgeHandoffLines(t *testing.T) {
	path := writeHandoffRegistry(t, "Handoffs:\n{{handoff_lines}}\nEnd.")
	// w9 has no handoff, so a judge prompt using the placeholder fails for it.
	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "judge for witness w9: prompt uses {{handoff_lines}} but the witness has no handoff") {
		t.Fatalf("expected a w9 handoff error, got %v", err)
	}

	// Without w9, the registry loads.
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	trimmed := strings.Replace(string(data), "  w9:\n    prompt: ../prompts/witness.md\n", "", 1)
	if err := os.WriteFile(path, []byte(trimmed), 0o644); err != nil {
		t.Fatal(err)
	}
	reg, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned an error: %v", err)
	}

	w2 := reg.Witnesses["w2"].JudgePromptText
	for _, want := range []string{
		"- Earlier era (to-1804), handing off to w1:",
		`"W2 earlier ht."`, `"W2 earlier fr."`, `"W2 earlier en."`,
		"- Later era (1915-1986), handing off to w3:",
		`"W2 later ht."`, `"W2 later fr."`, `"W2 later en."`,
		"End.",
	} {
		if !strings.Contains(w2, want) {
			t.Errorf("w2's judge prompt missing %q:\n%s", want, w2)
		}
	}
	if strings.Contains(w2, "W1 later") {
		t.Errorf("w2's judge prompt has w1's handoff line:\n%s", w2)
	}
	w1 := reg.Witnesses["w1"].JudgePromptText
	if !strings.Contains(w1, `"W1 later en."`) || strings.Contains(w1, "W2 ") {
		t.Errorf("w1's judge prompt should have only w1's lines:\n%s", w1)
	}
	if reg.Witnesses["w1"].JudgePromptVersion == reg.Witnesses["w2"].JudgePromptVersion {
		t.Error("w1 and w2 have the same judge version despite different handoff lines")
	}
}
