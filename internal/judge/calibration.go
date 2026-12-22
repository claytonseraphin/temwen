package judge

import (
	"bufio"
	"bytes"
	"fmt"
	"maps"
	"os"
	"slices"

	"github.com/claytonseraphin/temwen/internal/jsonl"
)

// CalibrationItem is one saved answer with verdicts the owner has confirmed.
// The judge must agree with them before its verdicts are trusted.
type CalibrationItem struct {
	ID     string            `json:"id"`
	CaseID string            `json:"case_id"`
	From   string            `json:"from"`   // where the answer came from, e.g. a run file name
	Spoken string            `json:"spoken"` // the full spoken answer, copied, so it outlives the run file
	Expect map[string]string `json:"expect"` // criterion → verdict; only the criteria the owner has judged
	Note   string            `json:"note"`   // why the verdicts hold
}

// LoadCalibration reads a calibration file: one item per line, blank lines
// skipped. id, case_id, from, spoken and at least one expected verdict are
// required; expected criteria must be known, with "pass" or "fail" ("na" only
// for completeness); ids must be unique.
func LoadCalibration(path string) ([]CalibrationItem, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("read calibration: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 10*1024*1024)

	var items []CalibrationItem
	seen := map[string]bool{}
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}

		var it CalibrationItem
		if err := jsonl.Decode(line, &it); err != nil {
			return nil, fmt.Errorf("%s line %d: %w", path, lineNumber, err)
		}
		if it.ID == "" || it.CaseID == "" || it.From == "" || it.Spoken == "" {
			return nil, fmt.Errorf("%s line %d: id, case_id, from and spoken are required", path, lineNumber)
		}
		if len(it.Expect) == 0 {
			return nil, fmt.Errorf("%s line %d: expect needs at least one verdict", path, lineNumber)
		}
		if err := checkExpect(it.Expect); err != nil {
			return nil, fmt.Errorf("%s line %d: %w", path, lineNumber, err)
		}
		if seen[it.ID] {
			return nil, fmt.Errorf("%s line %d: duplicate id %q", path, lineNumber, it.ID)
		}
		seen[it.ID] = true

		items = append(items, it)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read calibration: %w", err)
	}
	return items, nil
}

// checkExpect checks each expected verdict, in name order so errors are
// stable.
func checkExpect(expect map[string]string) error {
	known := map[string]bool{}
	for _, name := range Criteria() {
		known[name] = true
	}
	for _, name := range slices.Sorted(maps.Keys(expect)) {
		if !known[name] {
			return fmt.Errorf("expect: unknown criterion %q", name)
		}
		switch v := expect[name]; v {
		case Pass, Fail:
		case NA:
			if name != Completeness {
				return fmt.Errorf("expect: %s: \"na\" is only allowed for completeness", name)
			}
		default:
			return fmt.Errorf("expect: %s: verdict %q, want \"pass\" or \"fail\"", name, v)
		}
	}
	return nil
}

// CheckQuestionType reports whether the item's completeness label fits the
// case's question type. Parse demands "na" for a question that is not about a
// person and refuses it for one that is, so a label that doesn't fit could
// never be agreed with.
func (it CalibrationItem) CheckQuestionType(questionType string) error {
	want, ok := it.Expect[Completeness]
	if !ok {
		return nil
	}
	person := questionType == PersonQuestion
	if person && want == NA {
		return fmt.Errorf("%s: expects completeness \"na\" but case %s is a person question", it.ID, it.CaseID)
	}
	if !person && want != NA {
		return fmt.Errorf("%s: expects completeness %q but case %s has no question_type \"person\"", it.ID, want, it.CaseID)
	}
	return nil
}

// Agreement compares one expected verdict with the judge's.
type Agreement struct {
	Criterion string `json:"criterion"`
	Want      string `json:"want"`
	Got       string `json:"got"`    // empty when the judge call failed
	Reason    string `json:"reason"` // the judge's reason
	Agree     bool   `json:"agree"`
}

// Compare returns one Agreement per expected verdict, in Criteria() order.
// When rec has an error, nothing agrees.
func Compare(expect map[string]string, rec Record) []Agreement {
	got := map[string]Criterion{}
	for _, c := range rec.Criteria {
		got[c.Name] = c
	}

	var out []Agreement
	for _, name := range Criteria() {
		want, ok := expect[name]
		if !ok {
			continue
		}
		a := Agreement{Criterion: name, Want: want}
		if c, ok := got[name]; ok && rec.Error == "" {
			a.Got = c.Verdict
			a.Reason = c.Reason
			a.Agree = c.Verdict == want
		}
		out = append(out, a)
	}
	return out
}
