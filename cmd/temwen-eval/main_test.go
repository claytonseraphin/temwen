package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/claytonseraphin/temwen/internal/config"
	"github.com/claytonseraphin/temwen/internal/evals"
	"github.com/claytonseraphin/temwen/internal/sources"
)

func TestPrintPrompt(t *testing.T) {
	tests := []struct {
		name   string
		prompt string
		want   string
	}{
		{"prompt ends with a newline", "Line 1\nLine 2\n", "Line 1\nLine 2\nwitness-1@abc\n"},
		{"prompt does not end with a newline", "Line 1", "Line 1\nwitness-1@abc\n"},
		{"percent signs are printed as is", "100%d\n", "100%d\nwitness-1@abc\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out strings.Builder
			if err := printPrompt(&out, tt.prompt, "witness-1@abc"); err != nil {
				t.Fatalf("printPrompt returned an error: %v", err)
			}
			if out.String() != tt.want {
				t.Errorf("printPrompt() = %q, want %q", out.String(), tt.want)
			}
		})
	}
}

func TestSelectModel(t *testing.T) {
	reg := &config.Registry{
		DefaultModel: "a",
		Models:       map[string]config.Model{"b": {ID: "b"}, "a": {ID: "a"}},
	}

	tests := []struct {
		name    string
		id      string
		want    string
		wantErr string
	}{
		{"no flag uses the default", "", "a", ""},
		{"flag overrides the default", "b", "b", ""},
		{"unknown model", "c", "", `unknown model "c", want one of: a, b`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := selectModel(reg, tt.id)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("expected an error containing %q, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("selectModel returned an error: %v", err)
			}
			if got.ID != tt.want {
				t.Errorf("model = %q, want %q", got.ID, tt.want)
			}
		})
	}
}

func TestSelectWitness(t *testing.T) {
	reg := &config.Registry{Witnesses: map[string]config.Witness{"w2": {ID: "w2"}, "w1": {ID: "w1"}}}

	if w, err := selectWitness(reg, "w2"); err != nil || w.ID != "w2" {
		t.Errorf("selectWitness(w2) = %q, %v; want w2, nil", w.ID, err)
	}
	_, err := selectWitness(reg, "w9")
	if want := `unknown witness "w9", want one of: w1, w2`; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("expected an error containing %q, got %v", want, err)
	}
}

func TestWitnessData(t *testing.T) {
	cases, srcs, err := witnessData(config.Witness{ID: "w2", SourceShelf: "w2"})
	if err != nil {
		t.Fatalf("witnessData returned an error: %v", err)
	}
	if cases != "evals/cases-w2.jsonl" || srcs != "data/sources/sources-w2.jsonl" {
		t.Errorf("witnessData = %q, %q; want evals/cases-w2.jsonl, data/sources/sources-w2.jsonl", cases, srcs)
	}

	_, _, err = witnessData(config.Witness{ID: "w3"})
	if want := "witness w3: source_shelf is required"; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("expected an error containing %q, got %v", want, err)
	}
}

func TestCheckCaseWitness(t *testing.T) {
	cases := []evals.Case{{CaseID: "w2-0001", Witness: "w2"}, {CaseID: "w1-0003", Witness: "w1"}}
	if err := checkCaseWitness(cases[:1], "w2", "evals/cases-w2.jsonl"); err != nil {
		t.Errorf("checkCaseWitness returned an error: %v", err)
	}
	err := checkCaseWitness(cases, "w2", "evals/cases-w2.jsonl")
	if want := "evals/cases-w2.jsonl: case w1-0003 is for witness w1, not w2"; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("expected an error containing %q, got %v", want, err)
	}
}

// TestWitnessDataFilesLoad loads w1's real data files from the paths
// witnessData gives, so moving or renaming them breaks a test, not a run.
func TestWitnessDataFilesLoad(t *testing.T) {
	reg, err := config.Load("../../config/registry.yaml")
	if err != nil {
		t.Fatalf("load registry: %v", err)
	}
	w, err := selectWitness(reg, "w1")
	if err != nil {
		t.Fatal(err)
	}
	casesPath, sourcesPath, err := witnessData(w)
	if err != nil {
		t.Fatal(err)
	}
	cases, err := evals.LoadCases(filepath.Join("..", "..", casesPath))
	if err != nil {
		t.Fatalf("load cases: %v", err)
	}
	if err := checkCaseWitness(cases, "w1", casesPath); err != nil {
		t.Error(err)
	}
	if _, err := sources.LoadSources(filepath.Join("..", "..", sourcesPath)); err != nil {
		t.Errorf("load sources: %v", err)
	}
}
