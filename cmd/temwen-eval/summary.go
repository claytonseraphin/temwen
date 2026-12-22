package main

import (
	"cmp"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/claytonseraphin/temwen/internal/evals"
	"github.com/claytonseraphin/temwen/internal/judge"
)

// errorCheck is the failure name recorded when the model call itself failed.
const errorCheck = "error"

// caseTally counts one case's results across runs.
type caseTally struct {
	runs   int
	passes int
	fails  map[string]int // failed check name → number of runs it failed in
	warns  map[string]int // warning → number of runs it appeared in

	// The judge's results, apart from the checks: they never decide a pass.
	judged     int            // runs the judge graded (or tried to)
	judgeClean int            // judged runs with no failed criterion and no error
	judgeFails map[string]int // failed criterion, or "error" → number of runs
}

// summary collects per-case results over several runs. The zero value is ready
// to use.
type summary struct {
	order []string // case IDs in the order first seen
	cases map[string]*caseTally
}

// add records one run of one case. An empty failed list is a pass, whatever the
// warnings.
func (s *summary) add(caseID string, failed, warnings []string) {
	t := s.tally(caseID)
	t.runs++
	for _, w := range warnings {
		t.warns[w]++
	}
	if len(failed) == 0 {
		t.passes++
		return
	}
	for _, name := range failed {
		t.fails[name]++
	}
}

// addJudge records the judge's grading of one run of one case. Call it only
// for judged runs; add must be called for the same run too.
func (s *summary) addJudge(caseID string, rec judge.Record) {
	t := s.tally(caseID)
	t.judged++
	if rec.Error != "" {
		t.judgeFails[errorCheck]++
		return
	}
	failed := rec.Failed()
	if len(failed) == 0 {
		t.judgeClean++
		return
	}
	for _, c := range failed {
		t.judgeFails[c.Name]++
	}
}

// tally returns the tally of caseID, creating it the first time.
func (s *summary) tally(caseID string) *caseTally {
	if s.cases == nil {
		s.cases = map[string]*caseTally{}
	}
	t, ok := s.cases[caseID]
	if !ok {
		t = &caseTally{fails: map[string]int{}, warns: map[string]int{}, judgeFails: map[string]int{}}
		s.cases[caseID] = t
		s.order = append(s.order, caseID)
	}
	return t
}

// anyFailed reports whether any case failed or errored in any run. The judge's
// results don't count: they are advisory.
func (s *summary) anyFailed() bool {
	for _, t := range s.cases {
		if t.passes < t.runs {
			return true
		}
	}
	return false
}

// write prints one line per case, then the overall pass rate:
//
//	w1-0001  2/5  (fails: includes:1794 x3, kreyol_rules x1)
//	w1-0004  5/5  (warnings: spelling: Bréda x2)
//	overall: 7/10 case runs passed (70.0%)
//	warnings: 2
//
//	judge (advisory):
//	w1-0001  2/2 clean
//	w1-0004  0/2 clean  (faithfulness x2, error x1)
//	judge: 2/4 judged case runs clean (50.0%)
//
// Fails and warnings are listed most frequent first, then by name. The
// warnings line is left out when there are none, and the judge section when no
// run was judged; cases never judged (routed) are left out of it.
func (s *summary) write(out io.Writer) error {
	width := 0
	for _, id := range s.order {
		width = max(width, len(id))
	}

	var b strings.Builder
	total, passed, warnings := 0, 0, 0
	for _, id := range s.order {
		t := s.cases[id]
		total += t.runs
		passed += t.passes

		fmt.Fprintf(&b, "%-*s  %d/%d", width, id, t.passes, t.runs)
		if len(t.fails) > 0 {
			fmt.Fprintf(&b, "  (fails: %s)", countList(t.fails))
		}
		if len(t.warns) > 0 {
			fmt.Fprintf(&b, "  (warnings: %s)", countList(t.warns))
		}
		for _, n := range t.warns {
			warnings += n
		}
		b.WriteString("\n")
	}

	rate := 0.0
	if total > 0 {
		rate = 100 * float64(passed) / float64(total)
	}
	fmt.Fprintf(&b, "overall: %d/%d case runs passed (%.1f%%)\n", passed, total, rate)
	if warnings > 0 {
		fmt.Fprintf(&b, "warnings: %d\n", warnings)
	}
	s.writeJudge(&b, width)

	if _, err := io.WriteString(out, b.String()); err != nil {
		return fmt.Errorf("print summary: %w", err)
	}
	return nil
}

// writeJudge adds the judge section to b, if any run was judged.
func (s *summary) writeJudge(b *strings.Builder, width int) {
	judged, clean := 0, 0
	for _, t := range s.cases {
		judged += t.judged
		clean += t.judgeClean
	}
	if judged == 0 {
		return
	}

	b.WriteString("judge (advisory):\n")
	for _, id := range s.order {
		t := s.cases[id]
		if t.judged == 0 {
			continue
		}
		fmt.Fprintf(b, "%-*s  %d/%d clean", width, id, t.judgeClean, t.judged)
		if len(t.judgeFails) > 0 {
			fmt.Fprintf(b, "  (%s)", countList(t.judgeFails))
		}
		b.WriteString("\n")
	}
	fmt.Fprintf(b, "judge: %d/%d judged case runs clean (%.1f%%)\n", clean, judged, 100*float64(clean)/float64(judged))
}

// countList formats counts as "a x3, b x1", most frequent first, then by name.
func countList(counts map[string]int) string {
	names := slices.SortedFunc(maps.Keys(counts), func(a, b string) int {
		return cmp.Or(cmp.Compare(counts[b], counts[a]), cmp.Compare(a, b))
	})
	parts := make([]string, len(names))
	for i, n := range names {
		parts[i] = fmt.Sprintf("%s x%d", n, counts[n])
	}
	return strings.Join(parts, ", ")
}

// checkWarnings returns the warnings of every check, passed or failed.
func checkWarnings(results []evals.CheckResult) []string {
	var warnings []string
	for _, r := range results {
		warnings = append(warnings, r.Warnings...)
	}
	return warnings
}

// problemLines formats what a case's report shows under its answer: one "x"
// line per failed check, then one "!" line per warning.
func problemLines(results []evals.CheckResult) string {
	var b strings.Builder
	for _, r := range results {
		if !r.Pass {
			fmt.Fprintf(&b, "  x %s  %s\n", r.Name, r.Detail)
		}
	}
	for _, w := range checkWarnings(results) {
		fmt.Fprintf(&b, "  ! %s\n", w)
	}
	return b.String()
}

// failedChecks returns the names of the checks that did not pass.
func failedChecks(results []evals.CheckResult) []string {
	var names []string
	for _, r := range results {
		if !r.Pass {
			names = append(names, r.Name)
		}
	}
	return names
}

// runFileName names the run file of run number run out of total. A single run
// keeps the plain name; repeated runs share the batch start time and get a
// "-runNofM" suffix, so files never collide even when runs finish within a
// second.
func runFileName(start time.Time, promptVersion, model string, run, total int) string {
	name := evals.RunFileName(start, promptVersion, model)
	if total == 1 {
		return name
	}
	return fmt.Sprintf("%s-run%dof%d.jsonl", strings.TrimSuffix(name, ".jsonl"), run, total)
}
