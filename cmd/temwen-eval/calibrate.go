package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/claytonseraphin/temwen/internal/config"
	"github.com/claytonseraphin/temwen/internal/evals"
	"github.com/claytonseraphin/temwen/internal/judge"
	"github.com/claytonseraphin/temwen/internal/sources"
)

// calibrationRecord is one line of a calibration run file: one judge call on
// one calibration item.
type calibrationRecord struct {
	ID         string            `json:"id"`
	CaseID     string            `json:"case_id"`
	Run        int               `json:"run"` // 1 to -judge-repeat
	Expect     map[string]string `json:"expect"`
	Agreements []judge.Agreement `json:"agreements"`
	Judge      judge.Record      `json:"judge"`
}

// calibrationInputs checks every item against its case and builds what the
// judge sees for it. It runs before any judge call, so a bad item costs
// nothing. Items must belong to witnessID, the witness whose sources are
// loaded.
func calibrationInputs(items []judge.CalibrationItem, cases []evals.Case, srcs map[string]sources.Source, witnessID string) ([]judge.Input, error) {
	byID := map[string]evals.Case{}
	for _, c := range cases {
		byID[c.CaseID] = c
	}

	inputs := make([]judge.Input, 0, len(items))
	for _, it := range items {
		c, ok := byID[it.CaseID]
		if !ok {
			return nil, fmt.Errorf("%s: unknown case %q", it.ID, it.CaseID)
		}
		if c.Witness != witnessID {
			return nil, fmt.Errorf("%s: case %s is for witness %s; only %s's sources are loaded", it.ID, c.CaseID, c.Witness, witnessID)
		}
		if err := it.CheckQuestionType(c.QuestionType); err != nil {
			return nil, err
		}
		in, err := judgeInput(c, srcs, it.Spoken)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", it.ID, err)
		}
		inputs = append(inputs, in)
	}
	return inputs, nil
}

// runCalibration grades each item repeat times, prints each result to out and
// passes each record to save. inputs[i] is the judge input of items[i].
func runCalibration(ctx context.Context, out io.Writer, j *judge.Judge, items []judge.CalibrationItem, inputs []judge.Input, repeat int, save func(calibrationRecord) error) (*calibrationTally, error) {
	tally := newCalibrationTally()
	for i, it := range items {
		for run := 1; run <= repeat; run++ {
			rec := j.Grade(ctx, inputs[i])
			agreements := judge.Compare(it.Expect, rec)
			tally.add(it.ID, rec, agreements)

			if err := save(calibrationRecord{ID: it.ID, CaseID: it.CaseID, Run: run, Expect: it.Expect, Agreements: agreements, Judge: rec}); err != nil {
				return nil, fmt.Errorf("save calibration: %w", err)
			}
			if _, err := io.WriteString(out, calibrationLines(it, run, repeat, rec, agreements)); err != nil {
				return nil, fmt.Errorf("print calibration: %w", err)
			}
		}
	}
	return tally, nil
}

// calibrationLines formats one judge call on one item:
//
//	cal-001  w1-0005  run 1/3  (from 20261222T023402Z-…-run1of3.jsonl)
//	  ✓ faithfulness  fail
//	  x tone  want fail, got pass — plain storyteller voice
//	  · not scored: unsupported pass, completeness na, language pass
//
// A judge error replaces the verdict lines with one ERROR line.
func calibrationLines(it judge.CalibrationItem, run, total int, rec judge.Record, agreements []judge.Agreement) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s  %s  run %d/%d  (from %s)\n", it.ID, it.CaseID, run, total, it.From)
	if rec.Error != "" {
		fmt.Fprintf(&b, "  ERROR — %s\n\n", rec.Error)
		return b.String()
	}

	for _, a := range agreements {
		if a.Agree {
			fmt.Fprintf(&b, "  ✓ %s  %s\n", a.Criterion, a.Got)
		} else {
			fmt.Fprintf(&b, "  x %s  want %s, got %s — %s\n", a.Criterion, a.Want, a.Got, a.Reason)
		}
	}

	var rest []string
	for _, c := range rec.Criteria {
		if _, scored := it.Expect[c.Name]; !scored {
			rest = append(rest, c.Name+" "+c.Verdict)
		}
	}
	if len(rest) > 0 {
		fmt.Fprintf(&b, "  · not scored: %s\n", strings.Join(rest, ", "))
	}
	b.WriteString("\n")
	return b.String()
}

// calibrationTally counts agreement per item and per criterion.
type calibrationTally struct {
	order      []string       // item IDs in the order first seen
	itemRuns   map[string]int // item → judge calls
	itemAgreed map[string]int // item → calls where every label agreed
	critTotal  map[string]int // criterion → labeled verdicts
	critAgreed map[string]int // criterion → labeled verdicts the judge agreed with
	errors     int            // judge calls that failed
}

func newCalibrationTally() *calibrationTally {
	return &calibrationTally{
		itemRuns:   map[string]int{},
		itemAgreed: map[string]int{},
		critTotal:  map[string]int{},
		critAgreed: map[string]int{},
	}
}

// add records one judge call on item id. A failed call agrees with nothing.
func (t *calibrationTally) add(id string, rec judge.Record, agreements []judge.Agreement) {
	if _, ok := t.itemRuns[id]; !ok {
		t.order = append(t.order, id)
	}
	t.itemRuns[id]++
	if rec.Error != "" {
		t.errors++
	}

	all := rec.Error == ""
	for _, a := range agreements {
		t.critTotal[a.Criterion]++
		if a.Agree {
			t.critAgreed[a.Criterion]++
		} else {
			all = false
		}
	}
	if all {
		t.itemAgreed[id]++
	}
}

// allAgreed reports whether every call worked and agreed on every label: the
// bar before the judge's verdicts are trusted.
func (t *calibrationTally) allAgreed() bool {
	for _, id := range t.order {
		if t.itemAgreed[id] < t.itemRuns[id] {
			return false
		}
	}
	return true
}

// write prints agreement per criterion, then per item, then overall:
//
//	agreement by criterion:
//	faithfulness  5/6
//	agreement by item (calls where every label agreed):
//	cal-001  3/3
//	overall: 5/6 labeled verdicts agreed (83.3%)
//	judge errors: 1
//
// The last line is left out when no call failed.
func (t *calibrationTally) write(out io.Writer) error {
	var b strings.Builder

	b.WriteString("agreement by criterion:\n")
	total, agreed := 0, 0
	width := 0
	for _, name := range judge.Criteria() {
		if t.critTotal[name] > 0 {
			width = max(width, len(name))
		}
	}
	for _, name := range judge.Criteria() {
		if t.critTotal[name] == 0 {
			continue
		}
		total += t.critTotal[name]
		agreed += t.critAgreed[name]
		fmt.Fprintf(&b, "%-*s  %d/%d\n", width, name, t.critAgreed[name], t.critTotal[name])
	}

	b.WriteString("agreement by item (calls where every label agreed):\n")
	width = 0
	for _, id := range t.order {
		width = max(width, len(id))
	}
	for _, id := range t.order {
		fmt.Fprintf(&b, "%-*s  %d/%d\n", width, id, t.itemAgreed[id], t.itemRuns[id])
	}

	rate := 0.0
	if total > 0 {
		rate = 100 * float64(agreed) / float64(total)
	}
	fmt.Fprintf(&b, "overall: %d/%d labeled verdicts agreed (%.1f%%)\n", agreed, total, rate)
	if t.errors > 0 {
		fmt.Fprintf(&b, "judge errors: %d\n", t.errors)
	}

	if _, err := io.WriteString(out, b.String()); err != nil {
		return fmt.Errorf("print calibration summary: %w", err)
	}
	return nil
}

// calibrationPath is the owner's calibration file.
const calibrationPath = "evals/judge-calibration.jsonl"

// calibrate runs -calibrate-judge: it grades every calibration item repeat
// times with the judge, saves each call to a calibration file in evals/runs
// and prints the agreement. Calibration cases are looked up in casesPath, and
// their sources in sourcesPath: the selected witness's files. It makes no
// witness calls. It reports whether the judge agreed with every label in
// every call.
func calibrate(ctx context.Context, reg *config.Registry, w config.Witness, casesPath, sourcesPath string, repeat int) (bool, error) {
	j, err := newJudge(reg, w)
	if err != nil {
		return false, err
	}
	all, err := judge.LoadCalibration(calibrationPath)
	if err != nil {
		return false, err
	}
	// Only items the owner has approved are scored; drafts are listed.
	items, drafts := judge.Approved(all)
	if len(items) == 0 {
		return false, fmt.Errorf("%s: no approved items (%d drafts); set \"status\": \"approved\" on the items whose verdicts you have confirmed", calibrationPath, len(drafts))
	}
	cases, err := evals.LoadCases(casesPath)
	if err != nil {
		return false, fmt.Errorf("load eval cases: %w", err)
	}
	srcs, err := sources.LoadSources(sourcesPath)
	if err != nil {
		return false, fmt.Errorf("load witness sources: %w", err)
	}
	// Every item is checked before the first paid call.
	inputs, err := calibrationInputs(items, cases, srcs, w.ID)
	if err != nil {
		return false, err
	}

	name := strings.TrimSuffix(evals.RunFileName(time.Now(), j.PromptVersion, j.ModelID), ".jsonl") + "-calibration.jsonl"
	file, err := createRunFile("evals/runs", name)
	if err != nil {
		return false, err
	}
	defer file.Close()
	enc := json.NewEncoder(file)
	enc.SetEscapeHTML(false)
	save := func(r calibrationRecord) error {
		if r.Agreements == nil {
			r.Agreements = []judge.Agreement{}
		}
		if r.Judge.Criteria == nil {
			r.Judge.Criteria = []judge.Criterion{}
		}
		return enc.Encode(r)
	}

	fmt.Printf("judge:      %s (%s)\nitems:      %d approved from %s, %d call(s) each\n",
		j.ModelID, j.PromptVersion, len(items), calibrationPath, repeat)
	if len(drafts) > 0 {
		fmt.Printf("drafts:     %s (not scored)\n", strings.Join(drafts, ", "))
	}
	fmt.Printf("writing to: %s\n\n", file.Name())

	tally, err := runCalibration(ctx, os.Stdout, j, items, inputs, repeat, save)
	if err != nil {
		return false, err
	}
	if err := file.Close(); err != nil {
		return false, fmt.Errorf("save calibration: %w", err)
	}
	if err := tally.write(os.Stdout); err != nil {
		return false, err
	}
	return tally.allAgreed(), nil
}

// createRunFile creates dir if needed and a new file name in it. An existing
// file is an error: a run never overwrites another.
func createRunFile(dir, name string) (*os.File, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create runs folder: %w", err)
	}
	file, err := os.OpenFile(filepath.Join(dir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return nil, fmt.Errorf("create run file: %w", err)
	}
	return file, nil
}
