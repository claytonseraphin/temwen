package evals

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/claytonseraphin/temwen/internal/kreyolrules"
	"github.com/claytonseraphin/temwen/internal/sources"
	"github.com/claytonseraphin/temwen/internal/witness"
)

type CheckResult struct {
	Name   string `json:"name"`
	Pass   bool   `json:"pass"`
	Detail string `json:"detail"`
	// Warnings are problems worth reporting that do not fail the check.
	Warnings []string `json:"warnings,omitempty"`
}

const maxSpokenWords = 90

// Where a spoken_length limit came from, shown in the check's detail.
const (
	limitFromCase    = "case"
	limitFromWitness = "witness default"
	limitFromBuiltIn = "built-in"
)

// WordLimit is the spoken_length limit and where it came from. The zero
// value means the built-in limit, maxSpokenWords.
type WordLimit struct {
	Max  int
	From string
}

// ResolveWordLimit picks the spoken_length limit: the case's max_words if
// set, else the witness's default_max_words if set, else the built-in limit.
// 0 means "not set" for both.
func ResolveWordLimit(caseMax, witnessMax int) WordLimit {
	switch {
	case caseMax > 0:
		return WordLimit{Max: caseMax, From: limitFromCase}
	case witnessMax > 0:
		return WordLimit{Max: witnessMax, From: limitFromWitness}
	default:
		return WordLimit{Max: maxSpokenWords, From: limitFromBuiltIn}
	}
}

var digitRun = regexp.MustCompile(`\d+`)

// Live guardrails: usable on every answer, no case needed.
// CheckTurn runs the guardrails that need no eval case: only the question,
// the answer, the source IDs actually sent this turn, and the finish reason.
// limit is the spoken_length limit; its zero value means the built-in one.
func CheckTurn(question string, a witness.Answer, provided []string, finishReason string, limit WordLimit) []CheckResult {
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
		extra := numbersNotIn(a.Spoken, question)
		add("no_numbers", len(extra) == 0, strings.Join(extra, ", "))
	}

	if limit.Max <= 0 {
		limit = ResolveWordLimit(0, 0)
	}
	words := len(strings.Fields(a.Spoken))
	add("spoken_length", words > 0 && words <= limit.Max, fmt.Sprintf("%d words (max %d, %s)", words, limit.Max, limit.From))
	add("no_markdown", !hasMarkdown(a.Spoken), "")

	_, lines := witness.JoinLines(a.Spoken)
	add("no_line_breaks", !strings.Contains(a.Spoken, "\n"), fmt.Sprintf("%d lines", lines))

	return results
}

// Check runs every CheckTurn guardrail plus the checks that need an eval case.
// The Kreyòl rules apply only to cases in Kreyòl; spelling rules only warn. srcs holds the loaded sources
// by ID; only the ones the case provides are read. witnessMaxWords is the
// witness's default_max_words (0 if not set); the case's max_words wins over it.
func Check(c Case, a witness.Answer, finishReason string, witnessMaxWords int, rules []kreyolrules.Rule, srcs map[string]sources.Source) []CheckResult {
	limit := ResolveWordLimit(c.Expect.MaxWords, witnessMaxWords)
	results := CheckTurn(c.Question, a, c.SourceIDs, finishReason, limit)
	add := func(name string, pass bool, detail string) {
		results = append(results, CheckResult{Name: name, Pass: pass, Detail: detail})
	}

	pass, detail := checkLanguage(c.Lang, a.Spoken)
	add("language", pass, detail)

	if c.Lang == "ht" && len(rules) > 0 {
		// Lines are joined first, as the auto-fix does, so a phrase split over
		// two lines is flagged whenever it is fixed.
		spoken, _ := witness.JoinLines(a.Spoken)
		var found, warnings []string
		for _, r := range rules {
			matches := r.FindRegex(spoken)
			if containsPhrase(spoken, r.Avoid) {
				matches = append(matches, r.Avoid)
			}
			if r.Kind != kreyolrules.KindSpelling {
				found = append(found, matches...)
				continue
			}
			for _, m := range matches {
				warnings = append(warnings, r.Kind+": "+m)
			}
		}
		results = append(results, CheckResult{
			Name:     "kreyol_rules",
			Pass:     len(found) == 0,
			Detail:   strings.Join(found, ", "),
			Warnings: warnings,
		})
	}

	for _, s := range c.Expect.MustInclude {
		add("includes:"+s, containsPhrase(a.Spoken, s), "")
	}
	for _, s := range c.Expect.MustNotInclude {
		add("excludes:"+s, !containsPhrase(a.Spoken, s), "")
	}

	// CheckTurn only adds no_numbers when no sources were sent; the flag
	// lets a case ask for it even when sources were provided.
	if c.Expect.NoNumbers && len(c.SourceIDs) > 0 {
		extra := numbersNotIn(a.Spoken, c.Question)
		add("no_numbers", len(extra) == 0, strings.Join(extra, ", "))
	}

	// Refusals have no sources, so there is nothing to compare with.
	if len(c.SourceIDs) > 0 {
		sent := make([]sources.Source, 0, len(c.SourceIDs))
		for _, id := range c.SourceIDs {
			sent = append(sent, srcs[id])
		}
		unsupported := unsupportedDates(a.Spoken, sent)
		add("dates_supported", len(unsupported) == 0, strings.Join(unsupported, ", "))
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

// containsPhrase reports whether phrase appears in text as whole words,
// ignoring case: "van" is in "pran van ras", not in "vanjans". Regexp's \b is
// not used because it only knows ASCII letters and would end a word before "è".
func containsPhrase(text, phrase string) bool {
	text, phrase = strings.ToLower(text), strings.ToLower(phrase)
	if phrase == "" {
		return false
	}

	for start := 0; ; {
		i := strings.Index(text[start:], phrase)
		if i < 0 {
			return false
		}
		i += start

		before, _ := utf8.DecodeLastRuneInString(text[:i])
		after, _ := utf8.DecodeRuneInString(text[i+len(phrase):])
		if !isWordRune(before) && !isWordRune(after) {
			return true
		}

		// Part of a longer word: keep looking from the next character.
		_, size := utf8.DecodeRuneInString(text[i:])
		start = i + size
	}
}

// isWordRune reports whether r can be part of a word or number. At the start or
// end of a text, decoding gives utf8.RuneError, which is not a word rune.
func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r)
}

// numbersIn returns every run of digits in s, in order: "1791", "500".
func numbersIn(s string) []string {
	return digitRun.FindAllString(s, -1)
}

// numbersNotIn returns the numbers in answer that do not appear in question,
// each listed once. Repeating a number from the question is not a new fact.
func numbersNotIn(answer, question string) []string {
	seen := toSet(numbersIn(question))
	var extra []string
	for _, n := range numbersIn(answer) {
		if !seen[n] {
			seen[n] = true
			extra = append(extra, n)
		}
	}
	return extra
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
