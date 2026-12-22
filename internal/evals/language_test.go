package evals

import (
	"testing"

	"github.com/claytonseraphin/temwen/internal/witness"
)

func TestCheckLanguage(t *testing.T) {
	// The Kreyòl and French answers come from saved claude-haiku runs. No
	// English answer has been saved yet, so that one was written for this test.
	const (
		kreyol  = "Mwen pa ka di w, paske dokiman mwen yo pa kouvri sa.\nSOURCES: none"
		french  = "Toussaint Louverture, né Toussaint Bréda, était un homme né esclave sur la plantation Bréda, sur le Plateau du Nord. Il fut affranchi dans les années 1770, puis devint un chef de l'insurrection de 1791.\nSOURCES: w1-001, w1-003"
		english = "Toussaint Louverture was born a slave on the Breda plantation. He joined the French Republic in 1794, and he died in prison in April 1803.\nSOURCES: w1-003"
		// Saved answer to the French case w1-0008: French name, Kreyòl answer.
		kreyolForFrench = "Toussaint Louverture, ki te fèt esklav sou plantasyon Bréda, te vin lib nan ane 1770 yo. Apre soulèvman 1791 la, li te vin yon gwo chèf nan fòs ensije yo.\nSOURCES: w1-003"
	)

	tests := []struct {
		name       string
		lang       string
		raw        string
		wantPass   bool
		wantDetail string
	}{
		{"Kreyòl", "ht", kreyol, true, "expected=ht ht=6 fr=0 en=0"},
		{"French", "fr", french, true, "expected=fr ht=0 fr=5 en=0"},
		{"English", "en", english, true, "expected=en ht=0 fr=0 en=9"},
		{"Kreyòl answer to a French case", "fr", kreyolForFrench, false, "expected=fr ht=9 fr=1 en=0"},
		{"French answer to a Kreyòl case", "ht", french, false, "expected=ht ht=0 fr=5 en=0"},
		{"tie", "en", "Li pale ak les des.", true, "expected=en ht=2 fr=2 en=0 (tie)"},
		{"no marker words is a tie", "en", "Toussaint Louverture died at Fort de Joux.", true, "expected=en ht=0 fr=0 en=0 (tie)"},
		{"four words is too short", "fr", "Mwen pa konnen sa.", true, "expected=fr ht=3 fr=0 en=0 (too short to judge)"},
		{"five words is judged", "fr", "Mwen pa konnen sa non.", false, "expected=fr ht=3 fr=0 en=0"},
		{"uppercase", "ht", "LI TE PALE AK YO.", true, "expected=ht ht=4 fr=0 en=0"},
		{"english refusal sentence is detected as english", "fr", "I can't tell you, because my records don't cover that.", false, "expected=fr ht=0 fr=0 en=4"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var found []CheckResult
			for _, r := range Check(Case{Lang: tt.lang}, witness.ParseAnswer(tt.raw), "stop", 0, nil, nil) {
				if r.Name == "language" {
					found = append(found, r)
				}
			}
			if len(found) != 1 {
				t.Fatalf("got %d language results, want 1", len(found))
			}
			if found[0].Pass != tt.wantPass || found[0].Detail != tt.wantDetail {
				t.Errorf("language = pass %v, detail %q; want pass %v, detail %q",
					found[0].Pass, found[0].Detail, tt.wantPass, tt.wantDetail)
			}
		})
	}
}
