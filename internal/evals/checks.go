package evals

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/claytonseraphin/temwen/internal/witness"
)

type CheckResult struct {
	Name   string
	Pass   bool
	Detail string
}

const maxSpokenWords = 90

// Live guardrails: usable on every answer, no case needed.
// CheckTurn runs the guardrails that need no eval case: only the answer,
// the source IDs actually sent this turn, and the finish reason.
func CheckTurn(a witness.Answer, provided []string, finishReason string) []CheckResult {
	var results []CheckResult
	add := func(name string, pass bool, detail string) {
		results = append(results, CheckResult{Name: name, Pass: pass, Detail: detail})
	}

	add("finished", finishReason == "stop", "finish_reason="+finishReason)
	add("has_sources_line", a.HasSourcesLine, "")

	sent := toSet(provided)
	var fabricated []string
	for _, id := range a.Cited {
		if !sent[id] {
			fabricated = append(fabricated, id)
		}
	}
	add("citations_fabricated", len(fabricated) == 0, strings.Join(fabricated, ", "))

	if len(provided) == 0 {
		add("no_numbers", !strings.ContainsFunc(a.Spoken, unicode.IsDigit), "no sources were sent")
	}

	words := len(strings.Fields(a.Spoken))
	add("spoken_length", words > 0 && words <= maxSpokenWords, fmt.Sprintf("%d words", words))
	add("no_markdown", !hasMarkdown(a.Spoken), "")

	return results
}

// Check runs every CheckTurn guardrail plus the checks that need an eval case.
func Check(c Case, a witness.Answer, finishReason string) []CheckResult {
	results := CheckTurn(a, c.SourceIDs, finishReason)
	add := func(name string, pass bool, detail string) {
		results = append(results, CheckResult{Name: name, Pass: pass, Detail: detail})
	}

	spoken := strings.ToLower(a.Spoken)
	for _, s := range c.Expect.MustInclude {
		add("includes:"+s, strings.Contains(spoken, strings.ToLower(s)), "")
	}
	for _, s := range c.Expect.MustNotInclude {
		add("excludes:"+s, !strings.Contains(spoken, strings.ToLower(s)), "")
	}

	// CheckTurn only adds no_numbers when no sources were sent; the flag
	// lets a case ask for it even when sources were provided.
	if c.Expect.NoNumbers && len(c.SourceIDs) > 0 {
		add("no_numbers", !strings.ContainsFunc(a.Spoken, unicode.IsDigit), "required by case")
	}

	provided := toSet(c.SourceIDs)
	expected := toSet(c.Expect.ExpectedSources)
	cited := toSet(a.Cited)

	allowed := toSet(c.Expect.AllowedSources)

	var overlisted, missing []string
	for _, id := range a.Cited {
		if provided[id] && !expected[id] && !allowed[id] { // fabricated IDs are already reported by CheckTurn
			overlisted = append(overlisted, id)
		}
	}
	for _, id := range c.Expect.ExpectedSources {
		if !cited[id] {
			missing = append(missing, id)
		}
	}
	add("citations_overlisted", len(overlisted) == 0, strings.Join(overlisted, ", "))
	add("citations_missing", len(missing) == 0, strings.Join(missing, ", "))

	handedOff := a.Handoff != ""
	add("handoff", handedOff == c.Expect.ShouldHandoff,
		fmt.Sprintf("expected=%v got=%q", c.Expect.ShouldHandoff, a.Handoff))

	return results
}

func toSet(items []string) map[string]bool {
	set := make(map[string]bool, len(items))
	for _, s := range items {
		set[s] = true
	}
	return set
}

func hasMarkdown(s string) bool {
	if strings.Contains(s, "**") {
		return true
	}
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "#") || strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* ") {
			return true
		}
	}
	return false
}
