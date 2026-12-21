package evals

import (
	"slices"
	"strings"
	"testing"

	"github.com/claytonseraphin/temwen/internal/witness"
)

// failed returns the names of the checks that did not pass.
func failed(results []CheckResult) []string {
	var names []string
	for _, r := range results {
		if !r.Pass {
			names = append(names, r.Name)
		}
	}
	return names
}

func TestCheckRealRuns(t *testing.T) {
	w10001 := Case{
		Lang:      "ht",
		SourceIDs: []string{"w1-001", "w1-002", "w1-003"},
		Expect: Expect{
			MustInclude:     []string{"1794", "1802", "1803"},
			MustNotInclude:  []string{"kreye repiblik"},
			ExpectedSources: []string{"w1-003"},
		},
	}
	noSources := Case{Lang: "ht", SourceIDs: nil, Expect: Expect{NoNumbers: true}}

	tests := []struct {
		name       string
		c          Case
		raw        string
		finish     string
		wantFailed []string
	}{
		{
			name:       "good grounded answer",
			c:          w10001,
			raw:        "An 1794 li rejwenn Lafrans. Yo arete l an 1802, li mouri an 1803.\nSOURCES: w1-003",
			finish:     "stop",
			wantFailed: nil,
		},
		{
			name:       "thin answer citing all three",
			c:          w10001,
			raw:        "Tousen te yon figi kle nan soulèvman an.\nSOURCES: w1-001, w1-002, w1-003",
			finish:     "stop",
			wantFailed: []string{"includes:1794", "includes:1802", "includes:1803", "citations_overlisted"},
		},
		{
			name:       "fabricated citation with no sources",
			c:          noSources,
			raw:        "Soulèvman an te kòmanse an 1791.\nSOURCES: w1-001",
			finish:     "stop",
			wantFailed: []string{"no_numbers", "citations_fabricated"},
		},
		{
			name:       "correct refusal",
			c:          noSources,
			raw:        "Mwen pa ka di w, paske dokiman mwen yo pa kouvri sa.\nSOURCES: none",
			finish:     "stop",
			wantFailed: nil,
		},
		{
			name:       "cut off by max_tokens",
			c:          noSources,
			raw:        "kòmanse pou l kòmanse pou l",
			finish:     "length",
			wantFailed: []string{"finished", "has_sources_line"},
		},
		{
			name:       "missed handoff",
			c:          Case{Lang: "ht", Expect: Expect{ShouldHandoff: true}},
			raw:        "Ayiti te peye lajan an.\nSOURCES: none",
			finish:     "stop",
			wantFailed: []string{"handoff"},
		},
		{
			name: "citing an allowed source is not over-listing",
			c: Case{
				Lang:      "ht",
				SourceIDs: []string{"w1-001", "w1-002", "w1-003"},
				Expect:    Expect{ExpectedSources: []string{"w1-003"}, AllowedSources: []string{"w1-001"}},
			},
			raw:        "Li te fè yon pwoklamasyon an 1793.\nSOURCES: w1-001, w1-003",
			finish:     "stop",
			wantFailed: nil,
		},
		{
			name: "citing a provided but unallowed source is over-listing",
			c: Case{
				Lang:      "ht",
				SourceIDs: []string{"w1-001", "w1-002", "w1-003"},
				Expect:    Expect{ExpectedSources: []string{"w1-003"}, AllowedSources: []string{"w1-001"}},
			},
			raw:        "Li te fè yon pwoklamasyon an 1793.\nSOURCES: w1-002, w1-003",
			finish:     "stop",
			wantFailed: []string{"citations_overlisted"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := failed(Check(tt.c, witness.ParseAnswer(tt.raw), tt.finish, 0, nil, nil))
			slices.Sort(got)
			want := slices.Clone(tt.wantFailed)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("failed checks = %v, want %v", got, want)
			}
		})
	}
}

func TestCheckDoesNotLeakBetweenCalls(t *testing.T) {
	c := Case{Lang: "ht"}
	a := witness.ParseAnswer("Mwen pa ka di w.\nSOURCES: none")
	first := len(Check(c, a, "stop", 0, nil, nil))
	second := len(Check(c, a, "stop", 0, nil, nil))
	if first != second {
		t.Fatalf("second call returned %d results, first returned %d: results are leaking between calls", second, first)
	}
}

func TestCheckTurnWithoutCase(t *testing.T) {
	a := witness.ParseAnswer("Soulèvman an te kòmanse an 1791.\nSOURCES: w1-004")
	got := failed(CheckTurn("Kilè soulèvman an te kòmanse?", a, []string{"w1-003"}, "stop", WordLimit{}))
	want := []string{"citations_fabricated"}
	if !slices.Equal(got, want) {
		t.Fatalf("failed = %v, want %v", got, want)
	}
}

func TestCheckMaxWords(t *testing.T) {
	raw := strings.TrimSpace(strings.Repeat("mo ", 96)) + "\nSOURCES: none"

	tests := []struct {
		name       string
		caseMax    int
		witnessMax int
		wantPass   bool
		wantDetail string
	}{
		{"case wins over witness default", 100, 80, true, "96 words (max 100, case)"},
		{"case wins even when lower", 95, 110, false, "96 words (max 95, case)"},
		{"witness default wins over built-in", 0, 110, true, "96 words (max 110, witness default)"},
		{"witness default can be lower than built-in", 0, 50, false, "96 words (max 50, witness default)"},
		{"built-in when neither is set", 0, 0, false, "96 words (max 90, built-in)"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := Case{Lang: "ht", Expect: Expect{MaxWords: tt.caseMax}}
			var found bool
			for _, r := range Check(c, witness.ParseAnswer(raw), "stop", tt.witnessMax, nil, nil) {
				if r.Name != "spoken_length" {
					continue
				}
				found = true
				if r.Pass != tt.wantPass {
					t.Errorf("spoken_length pass = %v (%s), want %v", r.Pass, r.Detail, tt.wantPass)
				}
				if r.Detail != tt.wantDetail {
					t.Errorf("spoken_length detail = %q, want %q", r.Detail, tt.wantDetail)
				}
			}
			if !found {
				t.Fatal("no spoken_length result")
			}
		})
	}
}

func TestCheckTurnWordLimit(t *testing.T) {
	a := witness.ParseAnswer(strings.TrimSpace(strings.Repeat("mo ", 96)) + "\nSOURCES: none")

	tests := []struct {
		name       string
		limit      WordLimit
		wantDetail string
	}{
		{"zero value is the built-in limit", WordLimit{}, "96 words (max 90, built-in)"},
		{"resolved witness limit", ResolveWordLimit(0, 120), "96 words (max 120, witness default)"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, r := range CheckTurn("", a, nil, "stop", tt.limit) {
				if r.Name == "spoken_length" && r.Detail != tt.wantDetail {
					t.Errorf("detail = %q, want %q", r.Detail, tt.wantDetail)
				}
			}
		})
	}
}

func TestContainsPhrase(t *testing.T) {
	// From a saved answer to w1-0004, whose case excludes "pran van".
	const vanjans = "Tousen Louvèti te di ke li te pran vanjans pou ras li."

	tests := []struct {
		name   string
		text   string
		phrase string
		want   bool
	}{
		{"van is not in vanjans", vanjans, "van", false},
		{"pran van is not in pran vanjans", vanjans, "pran van", false},
		{"whole phrase", "Li te pran van ras nou an.", "pran van", true},
		{"end of a longer word", "Yo te avan.", "van", false},
		{"whole word after a partial match", "Vanjans ak van.", "van", true},
		{"case-insensitive, accents included", "LIBÈTE pou tout moun.", "libète", true},
		{"accented letter after is part of the word", "Yon kafè cho.", "kaf", false},
		{"accented letter before is part of the word", "Yon lidè.", "lid", false},
		{"phrase ending in an accented letter", "Li te gouvènè.", "gouvènè", true},
		{"year next to punctuation", "(1794), answit", "1794", true},
		{"year inside a longer number", "17945", "1794", false},
		{"after an apostrophe", "Il abolit l'esclavage.", "esclavage", true},
		{"whole text", "van", "van", true},
		{"absent", "Mwen pa ka di w.", "van", false},
		{"empty phrase", "Mwen pa ka di w.", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := containsPhrase(tt.text, tt.phrase); got != tt.want {
				t.Errorf("containsPhrase(%q, %q) = %v, want %v", tt.text, tt.phrase, got, tt.want)
			}
		})
	}
}

func TestCheckIncludesWholeWords(t *testing.T) {
	c := Case{Lang: "ht", Expect: Expect{MustInclude: []string{"van"}, MustNotInclude: []string{"van"}}}

	tests := []struct {
		name       string
		raw        string
		wantFailed []string
	}{
		{"vanjans does not count as van", "Li te pran vanjans pou ras li.\nSOURCES: none", []string{"includes:van"}},
		{"van counts", "Li te pran van ras nou an.\nSOURCES: none", []string{"excludes:van"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := failed(Check(c, witness.ParseAnswer(tt.raw), "stop", 0, nil, nil)); !slices.Equal(got, tt.wantFailed) {
				t.Errorf("failed checks = %v, want %v", got, tt.wantFailed)
			}
		})
	}
}

func TestNumbersIn(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{"none", "Mwen pa ka di w.", nil},
		{"several in order", "An 1791, 500 moun.", []string{"1791", "500"}},
		{"next to letters and punctuation", "(1825) w1", []string{"1825", "1"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := numbersIn(tt.in); !slices.Equal(got, tt.want) {
				t.Errorf("numbersIn(%q) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestNoNumbers(t *testing.T) {
	const question1825 = "Poukisa Lafrans te fòse Ayiti peye yon dèt an 1825?"

	tests := []struct {
		name       string
		question   string
		spoken     string
		wantPass   bool
		wantDetail string
	}{
		{"repeats the question's number", question1825, "Mwen pa ka di w sou dèt 1825 la.", true, ""},
		{"number when the question has none", "Kilè soulèvman an te kòmanse?", "An 1791, ak 500 moun.", false, "1791, 500"},
		{"no numbers", question1825, "Mwen pa ka di w.", true, ""},
		{"different number from the question", question1825, "Se te an 1804.", false, "1804"},
		{"only the new number is reported, once", question1825, "An 1825, 150 milyon. Wi, 150 milyon.", false, "150"},
		{"part of the question's number is not a match", question1825, "Te gen 18 moun.", false, "18"},
	}

	// The rule must hold in both places no_numbers runs.
	sites := []struct {
		name string
		c    Case
	}{
		{"automatic without sources", Case{}},
		{"case flag with sources", Case{SourceIDs: []string{"w1-001"}, Expect: Expect{NoNumbers: true}}},
	}

	for _, site := range sites {
		for _, tt := range tests {
			t.Run(site.name+"/"+tt.name, func(t *testing.T) {
				c := site.c
				c.Question = tt.question

				var found []CheckResult
				for _, r := range Check(c, witness.ParseAnswer(tt.spoken+"\nSOURCES: none"), "stop", 0, nil, nil) {
					if r.Name == "no_numbers" {
						found = append(found, r)
					}
				}
				if len(found) != 1 {
					t.Fatalf("got %d no_numbers results, want 1", len(found))
				}
				if found[0].Pass != tt.wantPass || found[0].Detail != tt.wantDetail {
					t.Errorf("no_numbers = pass %v, detail %q; want pass %v, detail %q",
						found[0].Pass, found[0].Detail, tt.wantPass, tt.wantDetail)
				}
			})
		}
	}
}

func TestNoLineBreaks(t *testing.T) {
	tests := []struct {
		name       string
		raw        string
		wantPass   bool
		wantDetail string
	}{
		{"single paragraph", "Premye fraz. Dezyèm fraz.\n\nSOURCES: none", true, "1 lines"},
		{"several lines", "Premye fraz.\n\nDezyèm fraz.\nTwazyèm fraz.\nSOURCES: none", false, "3 lines"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results := CheckTurn("", witness.ParseAnswer(tt.raw), nil, "stop", WordLimit{})
			i := slices.IndexFunc(results, func(r CheckResult) bool { return r.Name == "no_line_breaks" })
			if i < 0 {
				t.Fatal("no no_line_breaks result")
			}
			if r := results[i]; r.Pass != tt.wantPass || r.Detail != tt.wantDetail {
				t.Errorf("no_line_breaks = pass %v, detail %q; want pass %v, detail %q", r.Pass, r.Detail, tt.wantPass, tt.wantDetail)
			}
		})
	}
}
