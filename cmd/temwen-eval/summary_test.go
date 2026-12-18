package main

import (
	"strings"
	"testing"
	"time"

	"github.com/claytonseraphin/temwen/internal/evals"
)

func TestSummary(t *testing.T) {
	type run struct {
		caseID string
		failed []string
	}

	tests := []struct {
		name      string
		runs      []run
		want      string
		wantFails bool
	}{
		{
			name:      "no runs",
			runs:      nil,
			want:      "overall: 0/0 case runs passed (0.0%)\n",
			wantFails: false,
		},
		{
			name: "all pass",
			runs: []run{{"w1-0001", nil}, {"w1-0001", nil}},
			want: "w1-0001  2/2\n" +
				"overall: 2/2 case runs passed (100.0%)\n",
			wantFails: false,
		},
		{
			name: "fails sorted by count, then name; cases in first-seen order",
			runs: []run{
				{"w1-0002", nil},
				{"w1-0001", []string{"kreyol_rules", "includes:1794"}},
				{"w1-0001", []string{"includes:1794"}},
				{"w1-0001", []string{"includes:1794"}},
				{"w1-0001", nil},
				{"w1-0001", nil},
				{"w1-0002", []string{"spoken_length", "error"}},
			},
			want: "w1-0002  1/2  (fails: error x1, spoken_length x1)\n" +
				"w1-0001  2/5  (fails: includes:1794 x3, kreyol_rules x1)\n" +
				"overall: 3/7 case runs passed (42.9%)\n",
			wantFails: true,
		},
		{
			name: "case IDs of different lengths are aligned",
			runs: []run{{"w1-1", nil}, {"w1-0001", []string{"error"}}},
			want: "w1-1     1/1\n" +
				"w1-0001  0/1  (fails: error x1)\n" +
				"overall: 1/2 case runs passed (50.0%)\n",
			wantFails: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var s summary
			for _, r := range tt.runs {
				s.add(r.caseID, r.failed)
			}
			var out strings.Builder
			if err := s.write(&out); err != nil {
				t.Fatalf("write returned an error: %v", err)
			}
			if out.String() != tt.want {
				t.Errorf("summary =\n%s\nwant\n%s", out.String(), tt.want)
			}
			if got := s.anyFailed(); got != tt.wantFails {
				t.Errorf("anyFailed() = %v, want %v", got, tt.wantFails)
			}
		})
	}
}

func TestFailedChecks(t *testing.T) {
	results := []evals.CheckResult{
		{Name: "finished", Pass: true},
		{Name: "includes:1794", Pass: false},
		{Name: "no_markdown", Pass: true},
		{Name: "kreyol_rules", Pass: false},
	}
	got := failedChecks(results)
	if strings.Join(got, ",") != "includes:1794,kreyol_rules" {
		t.Errorf("failedChecks() = %v, want [includes:1794 kreyol_rules]", got)
	}
	if got := failedChecks(results[:1]); got != nil {
		t.Errorf("failedChecks(all pass) = %v, want nil", got)
	}
}

func TestRunFileName(t *testing.T) {
	start := time.Date(2026, 12, 18, 9, 30, 5, 0, time.UTC)
	tests := []struct {
		name       string
		run, total int
		want       string
	}{
		{"single run keeps the plain name", 1, 1, "20261218T093005Z-witness-1@abc-claude-haiku.jsonl"},
		{"repeated runs get a suffix", 2, 5, "20261218T093005Z-witness-1@abc-claude-haiku-run2of5.jsonl"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := runFileName(start, "witness-1@abc", "claude-haiku", tt.run, tt.total); got != tt.want {
				t.Errorf("runFileName() = %q, want %q", got, tt.want)
			}
		})
	}
}
