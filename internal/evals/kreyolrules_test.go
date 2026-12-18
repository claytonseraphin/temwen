package evals

import (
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
			for _, r := range Check(Case{Lang: tt.lang}, a, "stop", tt.rules) {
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

// TestAutoFixAgreesWithCheck keeps the two matchers in step: the auto-fix must
// change a text exactly when the kreyol_rules check finds the phrase in it.
func TestAutoFixAgreesWithCheck(t *testing.T) {
	rule := kreyolrules.Rule{Avoid: "te abolisyon", Prefer: []string{"te aboli"}, AutoFix: true}
	texts := []string{
		"yo te abolisyon esklavaj",
		"Te abolisyon an",
		"TE ABOLISYON",
		"yo te abolisyone esklavaj",
		"yo te abolisyonè",
		"ête abolisyon",
		"(te abolisyon)",
		"te abolisyon1",
		"",
	}
	for _, text := range texts {
		found := containsPhrase(text, rule.Avoid)
		_, applied := kreyolrules.ApplyAutoFix(text, []kreyolrules.Rule{rule})
		if found != (len(applied) > 0) {
			t.Errorf("%q: check found=%v, auto-fix applied=%v", text, found, applied)
		}
	}
}
