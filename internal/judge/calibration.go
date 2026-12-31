package judge

import (
	"bufio"
	"bytes"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/claytonseraphin/temwen/internal/jsonl"
)

// Calibration item statuses. Only approved items are scored.
const (
	StatusDraft    = "draft"    // proposed; the owner has not confirmed the verdicts yet
	StatusApproved = "approved" // the owner has confirmed every verdict
)

// CalibrationItem is one saved answer with verdicts for the judge to agree
// with. Once the owner has approved them, the judge must agree before its
// verdicts are trusted.
type CalibrationItem struct {
	ID      string            `json:"id"`
	Status  string            `json:"status"` // StatusDraft or StatusApproved
	CaseID  string            `json:"case_id"`
	Witness string            `json:"witness"` // registry witness ID: picks the judge prompt, cases and sources
	From    string            `json:"from"`    // where the answer came from, e.g. a run file name
	Spoken  string            `json:"spoken"`  // the full spoken answer, copied, so it outlives the run file
	Expect  map[string]string `json:"expect"`  // criterion → verdict; only the criteria the owner has judged
	Note    string            `json:"note"`    // why the verdicts hold
}

// LoadCalibration reads a calibration file: one item per line, blank lines
// skipped. id, case_id, witness, from, spoken and at least one expected
// verdict are required, and status must be "draft" or "approved". witness
// must be in witnesses, the registry's witness IDs. Expected criteria must be
// known, with "pass" or "fail" ("na" only for completeness); ids must be
// unique.
func LoadCalibration(path string, witnesses map[string]bool) ([]CalibrationItem, error) {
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
		if it.Witness == "" {
			return nil, fmt.Errorf("%s line %d: %s: witness is required", path, lineNumber, it.ID)
		}
		if !witnesses[it.Witness] {
			known := strings.Join(slices.Sorted(maps.Keys(witnesses)), ", ")
			return nil, fmt.Errorf("%s line %d: %s: unknown witness %q, want one of: %s", path, lineNumber, it.ID, it.Witness, known)
		}
		if it.Status != StatusDraft && it.Status != StatusApproved {
			return nil, fmt.Errorf("%s line %d: status %q, want %q or %q", path, lineNumber, it.Status, StatusDraft, StatusApproved)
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

// Approved returns the approved items and the IDs of the drafts, both in file
// order.
func Approved(items []CalibrationItem) (approved []CalibrationItem, drafts []string) {
	for _, it := range items {
		if it.Status == StatusApproved {
			approved = append(approved, it)
		} else {
			drafts = append(drafts, it.ID)
		}
	}
	return approved, drafts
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
