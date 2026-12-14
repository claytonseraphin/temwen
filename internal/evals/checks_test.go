package evals

import (
	"slices"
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
		SourceIDs: []string{"w1-001", "w1-002", "w1-003"},
		Expect: Expect{
			MustInclude:     []string{"1794", "1802", "1803"},
			MustNotInclude:  []string{"kreye repiblik"},
			ExpectedSources: []string{"w1-003"},
		},
	}
	noSources := Case{SourceIDs: nil, Expect: Expect{NoNumbers: true}}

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
			c:          Case{Expect: Expect{ShouldHandoff: true}},
			raw:        "Ayiti te peye lajan an.\nSOURCES: none",
			finish:     "stop",
			wantFailed: []string{"handoff"},
		},
		{
			name: "citing an allowed source is not over-listing",
			c: Case{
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
			got := failed(Check(tt.c, witness.ParseAnswer(tt.raw), tt.finish))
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
	c := Case{Expect: Expect{}}
	a := witness.ParseAnswer("Mwen pa ka di w.\nSOURCES: none")
	first := len(Check(c, a, "stop"))
	second := len(Check(c, a, "stop"))
	if first != second {
		t.Fatalf("second call returned %d results, first returned %d: results are leaking between calls", second, first)
	}
}

func TestCheckTurnWithoutCase(t *testing.T) {
	a := witness.ParseAnswer("Soulèvman an te kòmanse an 1791.\nSOURCES: w1-004")
	got := failed(CheckTurn(a, []string{"w1-003"}, "stop"))
	want := []string{"citations_fabricated"}
	if !slices.Equal(got, want) {
		t.Fatalf("failed = %v, want %v", got, want)
	}
}
