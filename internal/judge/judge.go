// Package judge asks a second model to grade a witness answer against the
// sources it was given, on what substring checks can't see: meaning, unsupported
// claims, completeness, language and tone. Its verdicts are advisory.
package judge

import (
	"fmt"
	"strings"

	"github.com/claytonseraphin/temwen/internal/llm"
	"github.com/claytonseraphin/temwen/internal/sources"
)

// PersonQuestion is the only question type for now: a question about a person,
// whose answer must cover the timeline in the sources.
const PersonQuestion = "person"

// Criterion names, in the order the judge reports them.
const (
	Faithfulness = "faithfulness"
	Unsupported  = "unsupported"
	Completeness = "completeness"
	Language     = "language"
	Tone         = "tone"
)

// Criteria returns the criterion names in report order. It returns a new slice
// each time, so callers can't change the order for others.
func Criteria() []string {
	return []string{Faithfulness, Unsupported, Completeness, Language, Tone}
}

// Input is everything the judge sees for one answer.
type Input struct {
	Lang             string           // "ht", "fr" or "en"
	Question         string           // the case's question
	QuestionType     string           // "" (not a person question) or PersonQuestion
	Sources          []sources.Source // the sources the witness was given, in order
	ReferenceAnswers []string         // owner-written ideal answers; may be empty
	Answer           string           // the spoken answer, raw (before auto-fix)
}

// BuildMessages returns the judge's messages: the rendered judge prompt as the
// system message, then the user message for in.
func BuildMessages(systemPrompt string, in Input) []llm.Message {
	return []llm.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: UserMessage(in)},
	}
}

// UserMessage renders in as the judge's user message. Sources use the same
// <source> blocks as the witness message, so the judge reads exactly what the
// witness read. The answer is wrapped in a tag so the judge treats it as text
// to grade, not as instructions.
func UserMessage(in Input) string {
	var b strings.Builder

	fmt.Fprintf(&b, "LANGUAGE: %s\n", in.Lang)
	if in.QuestionType == PersonQuestion {
		b.WriteString("QUESTION TYPE: person\n")
	} else {
		b.WriteString("QUESTION TYPE: other (completeness must be \"na\")\n")
	}
	fmt.Fprintf(&b, "QUESTION: %s\n\n", in.Question)

	if len(in.Sources) == 0 {
		b.WriteString("SOURCES: (none provided)\n\n")
	} else {
		b.WriteString("SOURCES:\n")
		for _, s := range in.Sources {
			fmt.Fprintf(&b, "<source id=%q title=%q date=%q type=%q>\n%s\n</source>\n\n",
				s.ID, s.Title, s.Date, s.Type, s.Text)
		}
	}

	if len(in.ReferenceAnswers) == 0 {
		b.WriteString("REFERENCE ANSWERS: (none)\n\n")
	} else {
		b.WriteString("REFERENCE ANSWERS (acceptable answers, not sources of facts):\n")
		for i, r := range in.ReferenceAnswers {
			fmt.Fprintf(&b, "<reference n=\"%d\">\n%s\n</reference>\n\n", i+1, r)
		}
	}

	fmt.Fprintf(&b, "ANSWER TO JUDGE:\n<answer>\n%s\n</answer>", in.Answer)
	return b.String()
}
