package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/claytonseraphin/temwen/internal/config"
	"github.com/claytonseraphin/temwen/internal/evals"
	"github.com/claytonseraphin/temwen/internal/judge"
	"github.com/claytonseraphin/temwen/internal/llm"
	"github.com/claytonseraphin/temwen/internal/sources"
)

// calibrationRecord is one line of a calibration run file: one judge call on
// one calibration item.
type calibrationRecord struct {
	ID         string            `json:"id"`
	CaseID     string            `json:"case_id"`
	Witness    string            `json:"witness"`
	Run        int               `json:"run"` // 1 to -judge-repeat
	Expect     map[string]string `json:"expect"`
	Agreements []judge.Agreement `json:"agreements"`
	Judge      judge.Record      `json:"judge"`
}

// calibrationData is what calibration loads for one witness: its cases and
// its sources.
type calibrationData struct {
	cases   []evals.Case
	sources map[string]sources.Source
}

// calibrationInputs checks every item against its case and builds what the
// judge sees for it, from the cases and sources of the item's witness. It runs
// before any judge call, so a bad item costs nothing.
func calibrationInputs(items []judge.CalibrationItem, data map[string]calibrationData) ([]judge.Input, error) {
	byWitness := map[string]map[string]evals.Case{}
	for id, d := range data {
		byID := map[string]evals.Case{}
		for _, c := range d.cases {
			byID[c.CaseID] = c
		}
		byWitness[id] = byID
	}

	inputs := make([]judge.Input, 0, len(items))
	for _, it := range items {
		d, ok := data[it.Witness]
		if !ok {
			return nil, fmt.Errorf("%s: no cases or sources loaded for witness %s", it.ID, it.Witness)
		}
		c, ok := byWitness[it.Witness][it.CaseID]
		if !ok {
			return nil, fmt.Errorf("%s: unknown case %q for witness %s", it.ID, it.CaseID, it.Witness)
		}
		if c.Witness != it.Witness {
			return nil, fmt.Errorf("%s: case %s is for witness %s, but the item is for %s", it.ID, c.CaseID, c.Witness, it.Witness)
		}
		if err := it.CheckQuestionType(c.QuestionType); err != nil {
			return nil, err
		}
		in, err := judgeInput(c, d.sources, it.Spoken)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", it.ID, err)
		}
		inputs = append(inputs, in)
	}
	return inputs, nil
}

// itemWitnesses returns the witness IDs of items, each once, in the order
// first seen.
func itemWitnesses(items []judge.CalibrationItem) []string {
	var ids []string
	seen := map[string]bool{}
	for _, it := range items {
		if !seen[it.Witness] {
			seen[it.Witness] = true
			ids = append(ids, it.Witness)
		}
	}
	return ids
}

// calibrationJudges returns one judge per witness ID, all on client, each with
// the judge prompt rendered for its witness. Items of the same witness share
// it, so it is rendered (and cached by the model) once per witness.
func calibrationJudges(client llm.ChatModel, modelID string, reg *config.Registry, witnessIDs []string) (map[string]*judge.Judge, error) {
	judges := map[string]*judge.Judge{}
	for _, id := range witnessIDs {
		w, err := selectWitness(reg, id)
		if err != nil {
			return nil, err
		}
		judges[id] = judgeFor(client, modelID, w)
	}
	return judges, nil
}

// runCalibration grades each item repeat times with the judge of its witness,
// prints each result to out and passes each record to save. inputs[i] is the
// judge input of items[i].
func runCalibration(ctx context.Context, out io.Writer, judges map[string]*judge.Judge, items []judge.CalibrationItem, inputs []judge.Input, repeat int, save func(calibrationRecord) error) (*calibrationTally, error) {
	tally := newCalibrationTally()
	for i, it := range items {
		j, ok := judges[it.Witness]
		if !ok {
			return nil, fmt.Errorf("%s: no judge for witness %s", it.ID, it.Witness)
		}
		for run := 1; run <= repeat; run++ {
			rec := j.Grade(ctx, inputs[i])
			agreements := judge.Compare(it.Expect, rec)
			tally.add(it.ID, it.Witness, rec, agreements)

			if err := save(calibrationRecord{ID: it.ID, CaseID: it.CaseID, Witness: it.Witness, Run: run, Expect: it.Expect, Agreements: agreements, Judge: rec}); err != nil {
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
//	cal-001  w1-0005  w1  run 1/3  (from 20261222T023402Z-…-run1of3.jsonl)
//	  ✓ faithfulness  fail
//	  x tone  want fail, got pass — plain storyteller voice
//	  · not scored: unsupported pass, completeness na, language pass
//
// A judge error replaces the verdict lines with one ERROR line.
func calibrationLines(it judge.CalibrationItem, run, total int, rec judge.Record, agreements []judge.Agreement) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s  %s  %s  run %d/%d  (from %s)\n", it.ID, it.CaseID, it.Witness, run, total, it.From)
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

// calibrationTally counts agreement per item, per criterion and per witness.
type calibrationTally struct {
	order      []string       // item IDs in the order first seen
	itemRuns   map[string]int // item → judge calls
	itemAgreed map[string]int // item → calls where every label agreed
	critTotal  map[string]int // criterion → labeled verdicts
	critAgreed map[string]int // criterion → labeled verdicts the judge agreed with
	witOrder   []string       // witness IDs in the order first seen
	witTotal   map[string]int // witness → labeled verdicts
	witAgreed  map[string]int // witness → labeled verdicts the judge agreed with
	witRuns    map[string]int // witness → judge calls
	witAllOK   map[string]int // witness → calls where every label agreed
	errors     int            // judge calls that failed
}

func newCalibrationTally() *calibrationTally {
	return &calibrationTally{
		itemRuns:   map[string]int{},
		itemAgreed: map[string]int{},
		critTotal:  map[string]int{},
		critAgreed: map[string]int{},
		witTotal:   map[string]int{},
		witAgreed:  map[string]int{},
		witRuns:    map[string]int{},
		witAllOK:   map[string]int{},
	}
}

// add records one judge call on item id of witness w. A failed call agrees
// with nothing.
func (t *calibrationTally) add(id, w string, rec judge.Record, agreements []judge.Agreement) {
	if _, ok := t.itemRuns[id]; !ok {
		t.order = append(t.order, id)
	}
	if _, ok := t.witRuns[w]; !ok {
		t.witOrder = append(t.witOrder, w)
	}
	t.itemRuns[id]++
	t.witRuns[w]++
	if rec.Error != "" {
		t.errors++
	}

	all := rec.Error == ""
	for _, a := range agreements {
		t.critTotal[a.Criterion]++
		t.witTotal[w]++
		if a.Agree {
			t.critAgreed[a.Criterion]++
			t.witAgreed[w]++
		} else {
			all = false
		}
	}
	if all {
		t.itemAgreed[id]++
		t.witAllOK[w]++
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

// write prints agreement per criterion, then per item, then per witness,
// then overall:
//
//	agreement by criterion:
//	faithfulness  5/6
//	agreement by item (calls where every label agreed):
//	cal-001  3/3
//	agreement by witness:
//	w1  5/6 labeled verdicts, 2/3 calls where every label agreed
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

	b.WriteString("agreement by witness:\n")
	width = 0
	for _, w := range t.witOrder {
		width = max(width, len(w))
	}
	for _, w := range t.witOrder {
		fmt.Fprintf(&b, "%-*s  %d/%d labeled verdicts, %d/%d calls where every label agreed\n",
			width, w, t.witAgreed[w], t.witTotal[w], t.witAllOK[w], t.witRuns[w])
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
// times with the judge prompt rendered for the item's witness, saves each call
// to a calibration file in evals/runs and prints the agreement. Each item's
// case and sources come from its witness's files (witnessData). With only set
// to a witness ID, only that witness's items run. It makes no witness calls.
// It reports whether the judge agreed with every label in every call.
func calibrate(ctx context.Context, reg *config.Registry, only string, repeat int) (bool, error) {
	client, modelID, err := newJudgeClient(reg)
	if err != nil {
		return false, err
	}
	if only != "" {
		if _, err := selectWitness(reg, only); err != nil {
			return false, err
		}
	}
	known := map[string]bool{}
	for id := range reg.Witnesses {
		known[id] = true
	}
	all, err := judge.LoadCalibration(calibrationPath, known)
	if err != nil {
		return false, err
	}
	if only != "" {
		all = slices.DeleteFunc(all, func(it judge.CalibrationItem) bool { return it.Witness != only })
		if len(all) == 0 {
			return false, fmt.Errorf("%s: no items for witness %s", calibrationPath, only)
		}
	}
	// Only items the owner has approved are scored; drafts are listed.
	items, drafts := judge.Approved(all)
	if len(items) == 0 {
		return false, fmt.Errorf("%s: no approved items (%d drafts); set \"status\": \"approved\" on the items whose verdicts you have confirmed", calibrationPath, len(drafts))
	}

	witnessIDs := itemWitnesses(items)
	judges, err := calibrationJudges(client, modelID, reg, witnessIDs)
	if err != nil {
		return false, err
	}
	data := map[string]calibrationData{}
	for _, id := range witnessIDs {
		casesPath, sourcesPath, err := witnessData(reg.Witnesses[id])
		if err != nil {
			return false, err
		}
		cases, err := evals.LoadCases(casesPath)
		if err != nil {
			return false, fmt.Errorf("load eval cases of witness %s: %w", id, err)
		}
		srcs, err := sources.LoadSources(sourcesPath)
		if err != nil {
			return false, fmt.Errorf("load sources of witness %s: %w", id, err)
		}
		data[id] = calibrationData{cases: cases, sources: srcs}
	}
	// Every item is checked before the first paid call.
	inputs, err := calibrationInputs(items, data)
	if err != nil {
		return false, err
	}

	// One witness: the file is named after its judge prompt version. Several:
	// after the judge prompt file; each record keeps its own version.
	version := judges[witnessIDs[0]].PromptVersion
	if len(witnessIDs) > 1 {
		version = strings.TrimSuffix(filepath.Base(reg.JudgePrompt), filepath.Ext(reg.JudgePrompt))
	}
	var prompts []string
	for _, id := range witnessIDs {
		prompts = append(prompts, id+" "+judges[id].PromptVersion)
	}

	name := strings.TrimSuffix(evals.RunFileName(time.Now(), version, modelID), ".jsonl") + "-calibration.jsonl"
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

	fmt.Printf("judge:      %s\nprompts:    %s\nitems:      %d approved from %s, %d call(s) each\n",
		modelID, strings.Join(prompts, ", "), len(items), calibrationPath, repeat)
	if len(drafts) > 0 {
		fmt.Printf("drafts:     %s (not scored)\n", strings.Join(drafts, ", "))
	}
	fmt.Printf("writing to: %s\n\n", file.Name())

	tally, err := runCalibration(ctx, os.Stdout, judges, items, inputs, repeat, save)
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
