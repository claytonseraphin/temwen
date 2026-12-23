package evals

import (
	"bufio"
	"bytes"
	"fmt"
	"os"

	"github.com/claytonseraphin/temwen/internal/jsonl"
	"github.com/claytonseraphin/temwen/internal/judge"
)

type Case struct {
	CaseID   string `json:"case_id"`
	Witness  string `json:"witness"`
	Lang     string `json:"lang"`
	Question string `json:"question"`
	// QuestionType is "person" for a question about a person, whose answer
	// the judge grades for completeness; empty for any other question.
	QuestionType     string   `json:"question_type"`
	SourceIDs        []string `json:"source_ids"`
	ReferenceAnswers []string `json:"reference_answers"`
	Expect           Expect   `json:"expect"`
}

type Expect struct {
	MustInclude     []string `json:"must_include"`
	MustNotInclude  []string `json:"must_not_include"`
	AllowedSources  []string `json:"allowed_sources"`
	NoNumbers       bool     `json:"no_numbers"`
	ExpectedSources []string `json:"expected_sources"`
	ShouldHandoff   bool     `json:"should_handoff"`
	// MaxWords overrides the default spoken_length limit for this case.
	// 0 (absent) means the default.
	MaxWords int `json:"max_words"`
}

func LoadCases(path string) ([]Case, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("reading cases: %w", err)
	}
	defer file.Close()

	var cases []Case

	scanner := bufio.NewScanner(file)
	scanner.Buffer(
		make([]byte, 64*1024), // Initial buffer: 64 KB
		10*1024*1024,          // Maximum token size: 10 MB
	)
	lineNumber := 0

	seen := map[string]bool{}
	langs := validLangs()

	for scanner.Scan() {
		lineNumber++
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}

		var c Case
		if err := jsonl.Decode(line, &c); err != nil {
			return nil, fmt.Errorf("%s line %d: %w", path, lineNumber, err)
		}

		if c.CaseID == "" || c.Witness == "" || c.Question == "" {
			return nil, fmt.Errorf("%s line %d: case_id, witness and question are required", path, lineNumber)
		}

		if !langs[c.Lang] {
			return nil, fmt.Errorf("%s line %d: unknown lang %q (want ht, fr or en)", path, lineNumber, c.Lang)
		}

		if c.QuestionType != "" && c.QuestionType != judge.PersonQuestion {
			return nil, fmt.Errorf("%s line %d: unknown question_type %q (want %q or none)", path, lineNumber, c.QuestionType, judge.PersonQuestion)
		}

		if c.Expect.MaxWords < 0 {
			return nil, fmt.Errorf("%s line %d: max_words must be positive, got %d", path, lineNumber, c.Expect.MaxWords)
		}

		if seen[c.CaseID] {
			return nil, fmt.Errorf("%s line %d: duplicate case_id %q", path, lineNumber, c.CaseID)
		}
		seen[c.CaseID] = true

		cases = append(cases, c)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading file: %w", err)
	}

	return cases, nil
}
