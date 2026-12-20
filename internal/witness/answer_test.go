package witness

import (
	"slices"
	"testing"
)

func TestParseAnswer(t *testing.T) {
	tests := []struct {
		name       string
		raw        string
		wantSpoken string
		wantCited  []string
		wantHand   string
		wantLine   bool // HasSourcesLine
	}{
		{
			name:       "grounded answer with one citation",
			raw:        "Tousen Louvèti te yon ansyen esklav ki te vin lib nan ane 1770 yo.\nSOURCES: w1-003",
			wantSpoken: "Tousen Louvèti te yon ansyen esklav ki te vin lib nan ane 1770 yo.",
			wantCited:  []string{"w1-003"},
			wantLine:   true,
		},
		{
			name:       "several citations with blank line before",
			raw:        "Li te mouri an 1803.\n\nSOURCES: w1-001, w1-002, w1-003",
			wantSpoken: "Li te mouri an 1803.",
			wantCited:  []string{"w1-001", "w1-002", "w1-003"},
			wantLine:   true,
		},
		{
			name:       "no sources",
			raw:        "Mwen pa ka di w, paske dokiman mwen yo pa kouvri sa.\nSOURCES: none",
			wantSpoken: "Mwen pa ka di w, paske dokiman mwen yo pa kouvri sa.",
			wantCited:  nil,
			wantLine:   true,
		},
		{
			name:       "lowercase prefix and None",
			raw:        "Mwen pa ka di w.\nSources: None",
			wantSpoken: "Mwen pa ka di w.",
			wantCited:  nil,
			wantLine:   true,
		},
		{
			name:       "handoff",
			raw:        "Pou sa ki te pase apre endepandans, pwochen temwen an ap di w.\nHANDOFF: 1804-1915\nSOURCES: none",
			wantSpoken: "Pou sa ki te pase apre endepandans, pwochen temwen an ap di w.",
			wantHand:   "1804-1915",
			wantLine:   true,
		},
		{
			name:       "bare HANDOFF without colon is spoken text, not a handoff",
			raw:        "Mwen pa ka di w.\nHANDOFF\nSOURCES: none",
			wantSpoken: "Mwen pa ka di w.\nHANDOFF",
			wantHand:   "",
			wantLine:   true,
		},
		{
			name:       "missing SOURCES line",
			raw:        "Tousen te yon gwo lidè.",
			wantSpoken: "Tousen te yon gwo lidè.",
			wantCited:  nil,
			wantLine:   false,
		},
		{
			name:       "windows line endings and extra spaces",
			raw:        "Li te gouvènè.\r\nSOURCES:  w1-003 ,w1-002 \r\n",
			wantSpoken: "Li te gouvènè.",
			wantCited:  []string{"w1-003", "w1-002"},
			wantLine:   true,
		},
		{
			name:       "trailing comma",
			raw:        "Li te gouvènè.\nSOURCES: w1-003,",
			wantSpoken: "Li te gouvènè.",
			wantCited:  []string{"w1-003"},
			wantLine:   true,
		},
		{
			name:       "multi-line spoken text keeps its line breaks",
			raw:        "Premye fraz.\nDezyèm fraz.\nSOURCES: w1-003",
			wantSpoken: "Premye fraz.\nDezyèm fraz.",
			wantCited:  []string{"w1-003"},
			wantLine:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := ParseAnswer(tt.raw)

			if a.Spoken != tt.wantSpoken {
				t.Errorf("Spoken = %q, want %q", a.Spoken, tt.wantSpoken)
			}
			if !slices.Equal(a.Cited, tt.wantCited) {
				t.Errorf("Cited = %q, want %q", a.Cited, tt.wantCited)
			}
			if a.Handoff != tt.wantHand {
				t.Errorf("Handoff = %q, want %q", a.Handoff, tt.wantHand)
			}
			if a.HasSourcesLine != tt.wantLine {
				t.Errorf("HasSourcesLine = %v, want %v", a.HasSourcesLine, tt.wantLine)
			}
		})
	}
}

func TestJoinLines(t *testing.T) {
	tests := []struct {
		name      string
		spoken    string
		want      string
		wantLines int
	}{
		{"single paragraph is untouched", "Premye fraz.  Dezyèm fraz.", "Premye fraz.  Dezyèm fraz.", 1},
		{"two lines", "Premye fraz.\nDezyèm fraz.", "Premye fraz. Dezyèm fraz.", 2},
		{"lines are trimmed, blank lines dropped", "Premye fraz. \n\n  Dezyèm fraz.", "Premye fraz. Dezyèm fraz.", 2},
		{"empty", "", "", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, lines := JoinLines(tt.spoken)
			if got != tt.want || lines != tt.wantLines {
				t.Errorf("JoinLines() = %q, %d; want %q, %d", got, lines, tt.want, tt.wantLines)
			}
		})
	}
}
