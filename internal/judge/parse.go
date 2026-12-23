package judge

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

// Verdicts a criterion can get. NA is allowed only for completeness.
const (
	Pass = "pass"
	Fail = "fail"
	NA   = "na"
)

// Criterion is the judge's verdict on one criterion.
type Criterion struct {
	Name    string `json:"name"`
	Verdict string `json:"verdict"` // Pass, Fail or NA
	Reason  string `json:"reason"`
}

// Result holds one verdict per criterion, in the order of Criteria().
type Result struct {
	Criteria []Criterion `json:"criteria"`
}

// Failed returns the criteria whose verdict is Fail, in report order.
func (r Result) Failed() []Criterion {
	var failed []Criterion
	for _, c := range r.Criteria {
		if c.Verdict == Fail {
			failed = append(failed, c)
		}
	}
	return failed
}

// verdictJSON is one criterion as the judge writes it. Reason comes first in
// the prompt's format so the model explains before it decides.
type verdictJSON struct {
	Reason  string `json:"reason"`
	Verdict string `json:"verdict"`
}

// replyJSON is the judge's whole reply. Pointers tell a missing criterion
// apart from an empty one.
type replyJSON struct {
	Faithfulness *verdictJSON `json:"faithfulness"`
	Unsupported  *verdictJSON `json:"unsupported"`
	Completeness *verdictJSON `json:"completeness"`
	Language     *verdictJSON `json:"language"`
	Tone         *verdictJSON `json:"tone"`
}

// Parse reads the judge's reply: exactly one JSON object with every criterion,
// optionally inside one ``` or ```json fence. Unknown fields, extra text, a
// missing criterion, an empty reason or a verdict other than "pass" or "fail"
// are errors. Completeness must be "na" unless questionType is PersonQuestion,
// and must not be "na" when it is.
func Parse(content, questionType string) (Result, error) {
	body := stripFence(strings.TrimSpace(content))

	dec := json.NewDecoder(strings.NewReader(body))
	dec.DisallowUnknownFields()
	var reply replyJSON
	if err := dec.Decode(&reply); err != nil {
		return Result{}, fmt.Errorf("parse judge reply: %w", err)
	}
	// Anything after the object (prose, a second object) is an error.
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return Result{}, errors.New("parse judge reply: text after the JSON object")
	}

	byName := map[string]*verdictJSON{
		Faithfulness: reply.Faithfulness,
		Unsupported:  reply.Unsupported,
		Completeness: reply.Completeness,
		Language:     reply.Language,
		Tone:         reply.Tone,
	}

	person := questionType == PersonQuestion
	var result Result
	for _, name := range Criteria() {
		v := byName[name]
		if v == nil {
			return Result{}, fmt.Errorf("parse judge reply: missing %q", name)
		}
		if strings.TrimSpace(v.Reason) == "" {
			return Result{}, fmt.Errorf("parse judge reply: %s: empty reason", name)
		}
		if err := checkVerdict(name, v.Verdict, person); err != nil {
			return Result{}, fmt.Errorf("parse judge reply: %w", err)
		}
		result.Criteria = append(result.Criteria, Criterion{
			Name:    name,
			Verdict: v.Verdict,
			Reason:  strings.TrimSpace(v.Reason),
		})
	}
	return result, nil
}

// checkVerdict reports whether verdict is allowed for the criterion name.
func checkVerdict(name, verdict string, person bool) error {
	switch verdict {
	case Pass, Fail:
		if name == Completeness && !person {
			return fmt.Errorf("%s: got %q, want \"na\" for a question that is not about a person", name, verdict)
		}
		return nil
	case NA:
		if name != Completeness {
			return fmt.Errorf("%s: \"na\" is only allowed for completeness", name)
		}
		if person {
			return fmt.Errorf("%s: got \"na\", want \"pass\" or \"fail\" for a person question", name)
		}
		return nil
	default:
		return fmt.Errorf("%s: verdict %q, want \"pass\" or \"fail\"", name, verdict)
	}
}

// stripFence removes one surrounding ``` or ```json fence, if s has one.
func stripFence(s string) string {
	if !strings.HasPrefix(s, "```") || !strings.HasSuffix(s, "```") || len(s) < 6 {
		return s
	}
	inner := strings.TrimSuffix(strings.TrimPrefix(s, "```"), "```")
	inner = strings.TrimPrefix(inner, "json")
	// The opening fence must end its line: "```json {" is not a fence.
	if !strings.HasPrefix(inner, "\n") {
		return s
	}
	return strings.TrimSpace(inner)
}
