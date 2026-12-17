package main

import (
	"fmt"
	"strings"

	"github.com/claytonseraphin/temwen/internal/evals"
	"github.com/claytonseraphin/temwen/internal/sources"
)

// userMessage builds the user turn for a case: the answer language, the sources
// and the question.
func userMessage(c evals.Case, srcs map[string]sources.Source) (string, error) {
	var b strings.Builder

	fmt.Fprintf(&b, "LANGUAGE: %s\n", c.Lang)
	if len(c.SourceIDs) == 0 {
		b.WriteString("SOURCES: (none provided)\n")
	} else {
		b.WriteString("SOURCES:\n")
		for _, sourceId := range c.SourceIDs {
			fmt.Printf("provided: %s  %s\n", sourceId, srcs[sourceId].Title)
			s, ok := srcs[sourceId]
			if !ok {
				return "", fmt.Errorf("case %s: unknown source %q", c.CaseID, sourceId)
			}
			fmt.Fprintf(&b, "<source id=%q title=%q date=%q type=%q>\n%s\n</source>\n\n",
				s.ID, s.Title, s.Date, s.Type, s.Text)
		}
	}

	b.WriteString("\nQUESTION: ")
	b.WriteString(c.Question)
	return b.String(), nil
}
