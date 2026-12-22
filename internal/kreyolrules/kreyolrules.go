// Package kreyolrules loads the owner's Kreyòl phrasing rules and renders them
// for witness prompts.
package kreyolrules

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/claytonseraphin/temwen/internal/jsonl"
)

// Rule kinds. A match of a spelling rule is a warning; the others fail the
// kreyol_rules check.
const (
	KindSpelling = "spelling"
	KindWord     = "word"
	KindGrammar  = "grammar" // the default
)

// Rule says what to avoid and what to write instead, best choice first. Exactly
// one of Avoid (a literal phrase) and AvoidRegex is set. Regex rules must come
// from Load, which compiles them.
type Rule struct {
	Avoid string `json:"avoid"`
	// AvoidRegex is a Go regexp, matched ignoring case. Prefer[0] may use its
	// groups: "an $1".
	AvoidRegex string   `json:"avoid_regex"`
	Prefer     []string `json:"prefer"`
	// Display is the prompt line of a regex rule, shown instead of the regex.
	Display string `json:"display"`
	Note    string `json:"note"`
	// Kind is one of the Kind constants; Load sets KindGrammar when absent.
	Kind string `json:"kind"`
	// AutoFix marks a rule safe to apply to answers automatically: avoid is
	// replaced with Prefer[0]. Absent means false.
	AutoFix bool `json:"auto_fix"`

	re *regexp.Regexp // compiled AvoidRegex; nil for a literal rule
}

// Load reads one rule per line from a JSONL file.
func Load(path string) ([]Rule, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("reading kreyol rules: %w", err)
	}
	defer file.Close()

	var rules []Rule
	seen := map[string]bool{}

	scanner := bufio.NewScanner(file)
	scanner.Buffer(
		make([]byte, 64*1024),
		10*1024*1024,
	)

	lineNumber := 0

	for scanner.Scan() {
		lineNumber++
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}

		var r Rule
		if err := jsonl.Decode(line, &r); err != nil {
			return nil, fmt.Errorf("%s line %d: %w", path, lineNumber, err)
		}

		switch r.Kind {
		case "":
			r.Kind = KindGrammar
		case KindSpelling, KindWord, KindGrammar:
		default:
			return nil, fmt.Errorf("%s line %d: unknown kind %q, want spelling, word or grammar", path, lineNumber, r.Kind)
		}

		field, value := "avoid", r.Avoid
		if r.AvoidRegex != "" {
			if r.Avoid != "" {
				return nil, fmt.Errorf("%s line %d: avoid and avoid_regex cannot both be set", path, lineNumber)
			}
			field, value = "avoid_regex", r.AvoidRegex
		}
		if strings.TrimSpace(value) == "" || len(r.Prefer) == 0 {
			return nil, fmt.Errorf("%s line %d: %s and prefer are required", path, lineNumber, field)
		}
		for _, p := range r.Prefer {
			if strings.TrimSpace(p) == "" {
				return nil, fmt.Errorf("%s line %d: prefer has an empty phrase", path, lineNumber)
			}
		}

		// Answers are matched ignoring case, so duplicate phrases are too. A
		// regex is compared as written: \b and \B differ.
		key := field + ":" + value
		if r.AvoidRegex != "" {
			if err := r.compileRegex(); err != nil {
				return nil, fmt.Errorf("%s line %d: %w", path, lineNumber, err)
			}
		} else {
			if r.Display != "" {
				return nil, fmt.Errorf("%s line %d: display is only for avoid_regex rules", path, lineNumber)
			}
			key = strings.ToLower(key)
		}
		if seen[key] {
			return nil, fmt.Errorf("%s line %d: duplicate %s: %q", path, lineNumber, field, value)
		}
		seen[key] = true

		rules = append(rules, r)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading kreyol rules: %w", err)
	}

	return rules, nil
}

// Render returns one line per rule: Write "a" (or "b"), not "c". A regex rule is
// shown as its Display text.
// Notes are for people and are not rendered.
func Render(rules []Rule) string {
	lines := make([]string, 0, len(rules))
	for _, r := range rules {
		if r.AvoidRegex != "" {
			lines = append(lines, strings.TrimSuffix(r.Display, ".")+".")
			continue
		}

		var quoted []string
		for _, p := range r.Prefer {
			quoted = append(quoted, `"`+p+`"`)
		}
		if len(quoted) == 0 {
			continue // Load never returns a rule without prefer
		}

		write := quoted[0]
		if len(quoted) > 1 {
			write += " (or " + strings.Join(quoted[1:], ", ") + ")"
		}
		lines = append(lines, fmt.Sprintf(`Write %s, not "%s".`, write, r.Avoid))
	}
	return strings.Join(lines, "\n")
}
