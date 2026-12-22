package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/claytonseraphin/temwen/internal/evals"
	"github.com/claytonseraphin/temwen/internal/judge"
)

func TestSummary(t *testing.T) {
	type run struct {
		caseID   string
		failed   []string
		warnings []string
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
			runs: []run{{"w1-0001", nil, nil}, {"w1-0001", nil, nil}},
			want: "w1-0001  2/2\n" +
				"overall: 2/2 case runs passed (100.0%)\n",
			wantFails: false,
		},
		{
			name: "fails sorted by count, then name; cases in first-seen order",
			runs: []run{
				{"w1-0002", nil, nil},
				{"w1-0001", []string{"kreyol_rules", "includes:1794"}, nil},
				{"w1-0001", []string{"includes:1794"}, nil},
				{"w1-0001", []string{"includes:1794"}, nil},
				{"w1-0001", nil, nil},
				{"w1-0001", nil, nil},
				{"w1-0002", []string{"spoken_length", "error"}, nil},
			},
			want: "w1-0002  1/2  (fails: error x1, spoken_length x1)\n" +
				"w1-0001  2/5  (fails: includes:1794 x3, kreyol_rules x1)\n" +
				"overall: 3/7 case runs passed (42.9%)\n",
			wantFails: true,
		},
		{
			name: "warnings are counted apart and do not fail",
			runs: []run{
				{"w1-0001", nil, []string{"spelling: Bréda", "spelling: franse"}},
				{"w1-0001", nil, []string{"spelling: franse"}},
			},
			want: "w1-0001  2/2  (warnings: spelling: franse x2, spelling: Bréda x1)\n" +
				"overall: 2/2 case runs passed (100.0%)\n" +
				"warnings: 3\n",
			wantFails: false,
		},
		{
			name: "fails and warnings together",
			runs: []run{{"w1-0001", []string{"kreyol_rules"}, []string{"spelling: Bréda"}}},
			want: "w1-0001  0/1  (fails: kreyol_rules x1)  (warnings: spelling: Bréda x1)\n" +
				"overall: 0/1 case runs passed (0.0%)\n" +
				"warnings: 1\n",
			wantFails: true,
		},
		{
			name: "case IDs of different lengths are aligned",
			runs: []run{{"w1-1", nil, nil}, {"w1-0001", []string{"error"}, nil}},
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
				s.add(r.caseID, r.failed, r.warnings)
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

func TestProblemLines(t *testing.T) {
	const warning = "spelling: Bréda"
	tests := []struct {
		name         string
		result       evals.CheckResult
		want         string
		wantFailed   int
		wantWarnings int
	}{
		{"pass", evals.CheckResult{Name: "kreyol_rules", Pass: true}, "", 0, 0},
		{"warning only", evals.CheckResult{Name: "kreyol_rules", Pass: true, Warnings: []string{warning}}, "  ! spelling: Bréda\n", 0, 1},
		{"failure and warning", evals.CheckResult{Name: "kreyol_rules", Detail: "ensijan", Warnings: []string{warning}}, "  x kreyol_rules  ensijan\n  ! spelling: Bréda\n", 1, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results := []evals.CheckResult{tt.result}
			if got := problemLines(results); got != tt.want {
				t.Errorf("problemLines() = %q, want %q", got, tt.want)
			}
			if f, w := len(failedChecks(results)), len(checkWarnings(results)); f != tt.wantFailed || w != tt.wantWarnings {
				t.Errorf("got %d failed, %d warnings; want %d, %d", f, w, tt.wantFailed, tt.wantWarnings)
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

func TestSummaryJudge(t *testing.T) {
	verdicts := func(failed ...string) judge.Record {
		var r judge.Record
		for _, name := range judge.Criteria() {
			v := judge.Pass
			if slices.Contains(failed, name) {
				v = judge.Fail
			}
			r.Criteria = append(r.Criteria, judge.Criterion{Name: name, Verdict: v, Reason: "r"})
		}
		return r
	}

	var s summary
	// w1-0001: judged twice, clean both times; its checks fail once.
	s.add("w1-0001", nil, nil)
	s.addJudge("w1-0001", verdicts())
	s.add("w1-0001", []string{"kreyol_rules"}, nil)
	s.addJudge("w1-0001", verdicts())
	// w1-0007: routed, so never judged; it must not appear in the judge section.
	s.add("w1-0007", nil, nil)
	// w1-0005: two failed criteria, then a judge error, then a fail again.
	s.add("w1-0005", nil, nil)
	s.addJudge("w1-0005", verdicts(judge.Faithfulness, judge.Tone))
	s.add("w1-0005", nil, nil)
	s.addJudge("w1-0005", judge.Record{Error: "parse judge reply: missing \"tone\""})
	s.add("w1-0005", nil, nil)
	s.addJudge("w1-0005", verdicts(judge.Faithfulness))

	want := "w1-0001  1/2  (fails: kreyol_rules x1)\n" +
		"w1-0007  1/1\n" +
		"w1-0005  3/3\n" +
		"overall: 5/6 case runs passed (83.3%)\n" +
		"judge (advisory):\n" +
		"w1-0001  2/2 clean\n" +
		"w1-0005  0/3 clean  (faithfulness x2, error x1, tone x1)\n" +
		"judge: 2/5 judged case runs clean (40.0%)\n"

	var out strings.Builder
	if err := s.write(&out); err != nil {
		t.Fatalf("write returned an error: %v", err)
	}
	if out.String() != want {
		t.Errorf("summary =\n%s\nwant\n%s", out.String(), want)
	}

	// The judge never changes the exit status: only w1-0001's check fails.
	var judgeOnly summary
	judgeOnly.add("w1-0005", nil, nil)
	judgeOnly.addJudge("w1-0005", verdicts(judge.Faithfulness))
	if judgeOnly.anyFailed() {
		t.Error("anyFailed() = true for a judge failure alone, want false")
	}
}
