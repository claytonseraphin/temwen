package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeRegistry creates a registry in config/ with its prompt and rules in
// sibling folders, so paths only work if resolved from the registry file.
func writeRegistry(t *testing.T, rulesKey, prompt, rules string) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"config/registry.yaml": rulesKey + `default_model: m1
models:
  m1: { provider: openai-compatible, url: "http://localhost:8080", max_tokens: 250 }
witnesses:
  w1: { prompt: ../prompts/witness-1.md }
`,
		"prompts/witness-1.md": prompt,
		"evals/rules.jsonl":    rules,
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
	rulesKey  = "kreyol_rules: ../evals/rules.jsonl\n"
	angleRule = `{"avoid": "Angle", "prefer": ["Anglè"]}`
)

func TestLoadKreyolRules(t *testing.T) {
	reg, err := Load(writeRegistry(t, rulesKey, "Rules:\n{{kreyol_rules}}\nEnd.", angleRule))
	if err != nil {
		t.Fatalf("Load returned an error: %v", err)
	}

	w := reg.Witnesses["w1"]
	want := "Rules:\nWrite \"Anglè\", not \"Angle\".\nEnd."
	if w.PromptText != want {
		t.Errorf("PromptText = %q, want %q", w.PromptText, want)
	}
	if wantVersion := ComputePromptVersion("witness-1.md", want); w.PromptVersion != wantVersion {
		t.Errorf("PromptVersion = %q, want %q (hash of the rendered prompt)", w.PromptVersion, wantVersion)
	}
	if len(reg.Rules) != 1 || reg.Rules[0].Avoid != "Angle" {
		t.Errorf("Rules = %+v, want the one loaded rule", reg.Rules)
	}
}

func TestLoadKreyolRulesWithoutPlaceholder(t *testing.T) {
	reg, err := Load(writeRegistry(t, rulesKey, "No rules here.", angleRule))
	if err != nil {
		t.Fatalf("Load returned an error: %v", err)
	}
	if got := reg.Witnesses["w1"].PromptText; got != "No rules here." {
		t.Errorf("PromptText = %q, should be unchanged", got)
	}
	if len(reg.Rules) != 1 {
		t.Errorf("got %d rules, want 1: the check needs them even if the prompt does not", len(reg.Rules))
	}
}

func TestLoadKreyolRulesErrors(t *testing.T) {
	tests := []struct {
		name     string
		rulesKey string
		rules    string
		wantErr  string
	}{
		{"placeholder but no rules file set", "", angleRule, "witness w1: prompt uses {{kreyol_rules}} but no kreyol rules are configured"},
		{"invalid rules file", rulesKey, `{"avoid": "Angle"}`, "line 1: avoid and prefer are required"},
		{"rules file not found", "kreyol_rules: ../evals/missing.jsonl\n", angleRule, "load kreyol rules"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Load(writeRegistry(t, tt.rulesKey, "{{kreyol_rules}}", tt.rules))
			if err == nil {
				t.Fatalf("expected an error containing %q, got nil", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected an error containing %q, got %q", tt.wantErr, err)
			}
		})
	}
}
