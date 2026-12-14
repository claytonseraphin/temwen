package witness

import (
	"strings"
)

type Answer struct {
	Spoken         string
	Cited          []string
	Handoff        string
	HasSourcesLine bool
}

func ParseAnswer(raw string) Answer {
	var a Answer
	var spoken []string

	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)

		switch {
		case hasPrefixFold(line, "SOURCES:"):
			a.HasSourcesLine = true
			value := strings.TrimSpace(line[len("SOURCES:"):])
			if strings.EqualFold(value, "none") {
				continue
			}
			for _, id := range strings.Split(value, ",") {
				id = strings.TrimSpace(id)
				if id != "" {
					a.Cited = append(a.Cited, id)
				}
			}

		case hasPrefixFold(line, "HANDOFF:"):
			a.Handoff = strings.TrimSpace(line[len("HANDOFF:"):])

		default:
			spoken = append(spoken, line)
		}
	}

	a.Spoken = strings.TrimSpace(strings.Join(spoken, "\n"))

	return a
}

func hasPrefixFold(s, prefix string) bool {
	return len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix)
}
