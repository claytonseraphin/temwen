package kreyolrules

import (
	"reflect"
	"testing"
)

func TestApplyAutoFix(t *testing.T) {
	rules := []Rule{
		{Avoid: "te abolisyon", Prefer: []string{"te aboli"}, AutoFix: true},
		{Avoid: "gouvènen", Prefer: []string{"gouvène"}, AutoFix: false},
		{Avoid: "angle", Prefer: []string{"Anglè"}, AutoFix: true},
	}

	tests := []struct {
		name        string
		text        string
		want        string
		wantApplied []string
	}{
		{"inside the text", "Lè sa a, yo te abolisyon esklavaj.", "Lè sa a, yo te aboli esklavaj.", []string{"te abolisyon→te aboli"}},
		{"capital at sentence start", "Te abolisyon an te enpòtan.", "Te aboli an te enpòtan.", []string{"te abolisyon→te aboli"}},
		{"all caps", "YO TE ABOLISYON LI.", "YO TE ABOLI LI.", []string{"te abolisyon→te aboli"}},
		{"mixed case is replaced as written", "yo te ABOLISYON li", "yo te aboli li", []string{"te abolisyon→te aboli"}},
		{"no partial-word match", "Yo te abolisyone esklavaj.", "Yo te abolisyone esklavaj.", nil},
		{"accented letter ends no word", "Yo te abolisyonè.", "Yo te abolisyonè.", nil},
		{"non-auto_fix rule untouched", "Li te gouvènen tout zile a.", "Li te gouvènen tout zile a.", nil},
		{"every match, one applied entry", "Yo te abolisyon li, epi yo te abolisyon l ankò.", "Yo te aboli li, epi yo te aboli l ankò.", []string{"te abolisyon→te aboli"}},
		{"prefer keeps its own capital", "kont angle yo", "kont Anglè yo", []string{"angle→Anglè"}},
		{"several rules, in rule order", "Angle yo te abolisyon li.", "Anglè yo te aboli li.", []string{"te abolisyon→te aboli", "angle→Anglè"}},
		{"next to punctuation", "(te abolisyon)", "(te aboli)", []string{"te abolisyon→te aboli"}},
		{"empty text", "", "", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, applied := ApplyAutoFix(tt.text, rules)
			if got != tt.want {
				t.Errorf("fixed = %q, want %q", got, tt.want)
			}
			if !reflect.DeepEqual(applied, tt.wantApplied) {
				t.Errorf("applied = %q, want %q", applied, tt.wantApplied)
			}
		})
	}
}

func TestApplyAutoFixReplacementContainsPhrase(t *testing.T) {
	// The replacement contains the phrase: it must be replaced once, not loop.
	rules := []Rule{{Avoid: "yo", Prefer: []string{"yo menm yo"}, AutoFix: true}}
	got, _ := ApplyAutoFix("yo vini", rules)
	if want := "yo menm yo vini"; got != want {
		t.Errorf("fixed = %q, want %q", got, want)
	}
}
