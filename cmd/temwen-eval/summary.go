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
)

// errorCheck is the failure name recorded when the model call itself failed.
const errorCheck = "error"

// caseTally counts one case's results across runs.
type caseTally struct {
	runs   int
	passes int
	fails  map[string]int // failed check name → number of runs it failed in
}

// summary collects per-case results over several runs. The zero value is ready
// to use.
type summary struct {
	order []string // case IDs in the order first seen
	cases map[string]*caseTally
}

// add records one run of one case. An empty failed list is a pass.
func (s *summary) add(caseID string, failed []string) {
	if s.cases == nil {
		s.cases = map[string]*caseTally{}
	}
	t, ok := s.cases[caseID]
	if !ok {
		t = &caseTally{fails: map[string]int{}}
		s.cases[caseID] = t
		s.order = append(s.order, caseID)
	}
	t.runs++
	if len(failed) == 0 {
		t.passes++
		return
	}
	for _, name := range failed {
		t.fails[name]++
	}
}

// anyFailed reports whether any case failed or errored in any run.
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
//	overall: 7/10 case runs passed (70.0%)
//
// Fails are listed most frequent first, then by name.
func (s *summary) write(out io.Writer) error {
	width := 0
	for _, id := range s.order {
		width = max(width, len(id))
	}

	var b strings.Builder
	total, passed := 0, 0
	for _, id := range s.order {
		t := s.cases[id]
		total += t.runs
		passed += t.passes

		fmt.Fprintf(&b, "%-*s  %d/%d", width, id, t.passes, t.runs)
		if len(t.fails) > 0 {
			names := slices.SortedFunc(maps.Keys(t.fails), func(a, c string) int {
				return cmp.Or(cmp.Compare(t.fails[c], t.fails[a]), cmp.Compare(a, c))
			})
			parts := make([]string, len(names))
			for i, n := range names {
				parts[i] = fmt.Sprintf("%s x%d", n, t.fails[n])
			}
			fmt.Fprintf(&b, "  (fails: %s)", strings.Join(parts, ", "))
		}
		b.WriteString("\n")
	}

	rate := 0.0
	if total > 0 {
		rate = 100 * float64(passed) / float64(total)
	}
	fmt.Fprintf(&b, "overall: %d/%d case runs passed (%.1f%%)\n", passed, total, rate)

	if _, err := io.WriteString(out, b.String()); err != nil {
		return fmt.Errorf("print summary: %w", err)
	}
	return nil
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
