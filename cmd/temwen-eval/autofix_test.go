package main

import (
	"reflect"
	"testing"

	"github.com/claytonseraphin/temwen/internal/kreyolrules"
)

func TestAutofix(t *testing.T) {
	rules := []kreyolrules.Rule{{Avoid: "te abolisyon", Prefer: []string{"te aboli"}, AutoFix: true}}

	tests := []struct {
		name        string
		lang        string
		spoken      string
		want        string
		wantApplied []string
	}{
		{"Kreyòl answer is fixed", "ht", "Yo te abolisyon li.", "Yo te aboli li.", []string{"te abolisyon→te aboli"}},
		{"French answer is not", "fr", "te abolisyon", "te abolisyon", nil},
		{"English answer is not", "en", "te abolisyon", "te abolisyon", nil},
		{"lines are joined in every language", "fr", "Un.\n\nDeux.", "Un. Deux.", []string{"line breaks→paragraph"}},
		{"phrase split over two lines", "ht", "Yo te\nabolisyon li.", "Yo te aboli li.", []string{"line breaks→paragraph", "te abolisyon→te aboli"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, applied := autofix(tt.lang, tt.spoken, rules)
			if got != tt.want || !reflect.DeepEqual(applied, tt.wantApplied) {
				t.Errorf("autofix() = %q, %q; want %q, %q", got, applied, tt.want, tt.wantApplied)
			}
		})
	}
}
