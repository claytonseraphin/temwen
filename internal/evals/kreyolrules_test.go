package evals

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/claytonseraphin/temwen/internal/kreyolrules"
	"github.com/claytonseraphin/temwen/internal/witness"
)

func TestCheckKreyolRules(t *testing.T) {
	rules := []kreyolrules.Rule{
		{Avoid: "gouvènen", Prefer: []string{"gouvène"}},
		{Avoid: "te abolisyon", Prefer: []string{"te aboli"}},
		{Avoid: "Angle", Prefer: []string{"Anglè"}},
	}

	tests := []struct {
		name       string
		lang       string
		rules      []kreyolrules.Rule
		spoken     string
		wantRun    bool
		wantPass   bool
		wantDetail string
	}{
		{"clean answer", "ht", rules, "Li te gouvène tout Ispanyola.", true, true, ""},
		{"one phrase", "ht", rules, "Li te gouvènen tout Ispanyola.", true, false, "gouvènen"},
		{"several phrases, in rule order", "ht", rules, "Li te abolisyon esklavaj e li te gouvènen.", true, false, "gouvènen, te abolisyon"},
		{"case-insensitive", "ht", rules, "GOUVÈNEN", true, false, "gouvènen"},
		{"split over two lines", "ht", rules, "Yo te\nabolisyon esklavaj.", true, false, "te abolisyon"},
		{"part of a longer word", "ht", rules, "Yo te abolisyone esklavaj.", true, true, ""},
		{"accented spelling is a different word", "ht", rules, "Li te goumen kont Anglè yo.", true, true, ""},
		{"not run for French", "fr", rules, "Un angle.", false, false, ""},
		{"not run for English", "en", rules, "An angle.", false, false, ""},
		{"not run without rules", "ht", nil, "Li te gouvènen.", false, false, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var found []CheckResult
			a := witness.ParseAnswer(tt.spoken + "\nSOURCES: none")
			for _, r := range Check(Case{Lang: tt.lang}, a, "stop", 0, tt.rules, nil) {
				if r.Name == "kreyol_rules" {
					found = append(found, r)
				}
			}
			if !tt.wantRun {
				if len(found) != 0 {
					t.Fatalf("check should not run, got %+v", found)
				}
				return
			}
			if len(found) != 1 {
				t.Fatalf("got %d kreyol_rules results, want 1", len(found))
			}
			if found[0].Pass != tt.wantPass || found[0].Detail != tt.wantDetail {
				t.Errorf("kreyol_rules = pass %v, detail %q; want pass %v, detail %q",
					found[0].Pass, found[0].Detail, tt.wantPass, tt.wantDetail)
			}
		})
	}
}

func TestCheckKreyolRulesKinds(t *testing.T) {
	rules := []kreyolrules.Rule{
		{Avoid: "Bréda", Prefer: []string{"Breda"}, Kind: kreyolrules.KindSpelling},
		{Avoid: "ensijan", Prefer: []string{"rebèl"}, Kind: kreyolrules.KindWord},
		{Avoid: "li te arete", Prefer: []string{"yo te arete l"}, Kind: kreyolrules.KindGrammar},
	}

	tests := []struct {
		name         string
		spoken       string
		wantPass     bool
		wantDetail   string
		wantWarnings []string
	}{
		{"clean", "Plantasyon Breda a.", true, "", nil},
		{"spelling only warns", "Plantasyon bréda a.", true, "", []string{"spelling: Bréda"}},
		{"word fails", "Yon lidè ensijan.", false, "ensijan", nil},
		{"grammar fails", "Li te arete an 1802.", false, "li te arete", nil},
		{"both are reported", "Ensijan Bréda yo.", false, "ensijan", []string{"spelling: Bréda"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results := Check(Case{Lang: "ht"}, witness.Answer{Spoken: tt.spoken}, "stop", 0, rules, nil)
			i := slices.IndexFunc(results, func(r CheckResult) bool { return r.Name == "kreyol_rules" })
			if i < 0 {
				t.Fatal("no kreyol_rules result")
			}
			r := results[i]
			if r.Pass != tt.wantPass || r.Detail != tt.wantDetail || !slices.Equal(r.Warnings, tt.wantWarnings) {
				t.Errorf("kreyol_rules = %+v; want pass %v, detail %q, warnings %q", r, tt.wantPass, tt.wantDetail, tt.wantWarnings)
			}
		})
	}
}

// TestAutoFixAgreesWithCheck keeps the two matchers in step: the auto-fix must
// change a text exactly when the kreyol_rules check flags it.
func TestAutoFixAgreesWithCheck(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rules.jsonl")
	content := `{"avoid": "te abolisyon", "prefer": ["te aboli"], "auto_fix": true}
{"avoid": "Bréda", "prefer": ["Breda"], "auto_fix": true, "kind": "spelling"}
{"avoid_regex": "\\bnan (1[0-9]{3})\\b", "prefer": ["an $1"], "display": "d", "auto_fix": true}`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	rules, err := kreyolrules.Load(path)
	if err != nil {
		t.Fatal(err)
	}

	texts := []string{
		"yo te abolisyon esklavaj",
		"Te abolisyon an",
		"TE ABOLISYON",
		"yo te abolisyone esklavaj",
		"yo te abolisyonè",
		"ête abolisyon",
		"(te abolisyon)",
		"te abolisyon1",
		"plantasyon Bréda a",
		"plantasyon Brédas",
		"li te gouvène nan 1801",
		"Nan 1794, li rejwenn yo",
		"Nan ane 1770 yo",
		"ènan 1801",
		"nan 1801è",
		"nan 18012",
		"",
	}
	for _, rule := range rules {
		one := []kreyolrules.Rule{rule}
		for _, text := range texts {
			flagged := false // failed or warned
			for _, r := range Check(Case{Lang: "ht"}, witness.Answer{Spoken: text}, "stop", 0, one, nil) {
				if r.Name == "kreyol_rules" {
					flagged = !r.Pass || len(r.Warnings) > 0
				}
			}
			_, applied := kreyolrules.ApplyAutoFix(text, one)
			if flagged != (len(applied) > 0) {
				t.Errorf("%q: check flagged=%v, auto-fix applied=%v", text, flagged, applied)
			}
		}
	}
}
