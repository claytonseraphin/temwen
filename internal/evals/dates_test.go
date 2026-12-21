package evals

import (
	"slices"
	"testing"

	"github.com/claytonseraphin/temwen/internal/sources"
	"github.com/claytonseraphin/temwen/internal/witness"
)

func TestDatesSupported(t *testing.T) {
	srcs := map[string]sources.Source{
		"w1-001": {ID: "w1-001", Date: "1793-08-29", Text: "Frères et amis, je suis Toussaint Louverture."},
		"w1-002": {ID: "w1-002", Date: "1801-07-08", Text: "Il ne peut exister d'esclaves sur ce territoire."},
		"w1-003": {ID: "w1-003", Text: "1802: Toussaint arrested in June, deported to France. April 1803: died in prison. Dessalines proclaimed it on 1 January 1804."},
		"year":   {ID: "year", Date: "1801", Text: "He may march out with me."},
		"noyear": {ID: "noyear", Text: "Arrested in June."},
		"decade": {ID: "decade", Text: "1770s : freed in June."},
	}
	notes := []string{"w1-003"}
	both := []string{"w1-002", "w1-003"}

	tests := []struct {
		name       string
		lang       string
		sourceIDs  []string
		spoken     string
		wantRun    bool
		wantDetail string // empty means the check passes
	}{
		{"wrong month", "ht", notes, "Yo te arete l an jiyè 1802.", true, "jiyè 1802"},
		{"right month in Kreyòl", "ht", notes, "Yo te arete l an jen 1802.", true, ""},
		{"avril", "ht", notes, "Li te mouri an avril 1803.", true, ""},
		{"right month in French", "fr", notes, "Il fut arrêté en juin 1802.", true, ""},
		{"wrong month in English", "en", notes, "He was arrested in July 1802.", true, "july 1802"},
		{"misspelled July", "ht", notes, "Yo te arete l an jwiyè 1802.", true, "jwiyè 1802"},
		{"jwen is June", "ht", both, "Yo te arete l an jwen 1802.", true, ""},
		{"misspelled June", "ht", both, "Nan mwa jwiyen 1802, yo te arete l.", true, ""},
		{"case-insensitive, listed once, in order", "ht", notes, "OKTÒB 1802, jiyè 1802, oktòb 1802.", true, "oktòb 1802, jiyè 1802"},
		{"month from a source's date", "ht", []string{"w1-001"}, "Li te ekri l an out 1793.", true, ""},
		{"right month, wrong year", "ht", both, "Yo te arete l an jiyè 1802.", true, "jiyè 1802 (sources: July 1801)"},
		{"pair from the entry's year", "ht", both, "Yo te arete l an jen 1802.", true, ""},
		{"entry's year ends at the next entry", "ht", notes, "Se te an jen 1803.", true, "jen 1803 (sources: June 1802)"},
		{"adjacent year", "ht", both, "Li te mouri an avril 1803.", true, ""},
		{"adjacent year wins over the entry's", "ht", notes, "Se te 1 janvye 1803.", true, "janvye 1803 (sources: January 1804)"},
		{"pair from a source's date", "fr", both, "La Constitution de juillet 1801.", true, ""},
		{"month alone needs no year", "ht", both, "Yo te arete l nan mwa jiyè.", true, ""},
		{"month alone, not in the sources", "ht", both, "Yo te arete l nan mwa oktòb.", true, "oktòb"},
		{"year on the next line is still a pair", "ht", both, "Se te an jiyè\n1802.", true, "jiyè 1802 (sources: July 1801)"},
		{"source month without a year", "ht", []string{"noyear"}, "Se te an jen 1802.", true, "jen 1802 (sources: June)"},
		{"inside the source's decade", "ht", []string{"decade"}, "Se te an jen 1775.", true, ""},
		{"outside the source's decade", "ht", []string{"decade"}, "Se te an jen 1785.", true, "jen 1785 (sources: June 1770s)"},
		{"year-only date and common words support no month", "ht", []string{"year"}, "Se te an me 1801.", true, "me 1801"},
		{"no month", "ht", notes, "Li te mouri an 1803.", true, ""},
		{"skipped without sources", "ht", nil, "Se te an jiyè 1802.", false, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := Case{Lang: tt.lang, SourceIDs: tt.sourceIDs}
			var found []CheckResult
			for _, r := range Check(c, witness.ParseAnswer(tt.spoken+"\nSOURCES: none"), "stop", 0, nil, srcs) {
				if r.Name == "dates_supported" {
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
				t.Fatalf("got %d dates_supported results, want 1", len(found))
			}
			if found[0].Pass != (tt.wantDetail == "") || found[0].Detail != tt.wantDetail {
				t.Errorf("dates_supported = pass %v, detail %q; want detail %q", found[0].Pass, found[0].Detail, tt.wantDetail)
			}
		})
	}
}

func TestMonthsIn(t *testing.T) {
	tests := []struct {
		name string
		text string
		want []int
	}{
		{"me before a year", "an me 1803", []int{5}},
		{"me after mwa", "nan mwa me a", []int{5}},
		{"me alone", "tell me about 1803", nil},
		{"jwen needs no year", "yo te arete l nan jwen", []int{6}},
		{"jwenn is the verb, not June", "li te jwenn libète", nil},
		{"mas before a year", "an mas 1802", []int{3}},
		{"mas alone", "yon mas moun", nil},
		{"year after punctuation does not count", "yon mas. 1802", nil},
		{"longer number is not a year", "mas 18020", nil},
		{"English common words", "He may march out of town.", nil},
		{"English months before a year", "March 1802, May 1803", []int{3, 5}},
		{"part of a longer word", "jenjanm, jenè", nil},
		{"accents", "AOÛT, février, Jiyè", []int{8, 2, 7}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []int
			for _, m := range monthsIn(tt.text) {
				got = append(got, m.number)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("monthsIn(%q) = %v, want %v", tt.text, got, tt.want)
			}
		})
	}
}
