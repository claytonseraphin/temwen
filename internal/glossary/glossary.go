package glossary

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"strings"

	"github.com/claytonseraphin/temwen/internal/jsonl"
)

type Entry struct {
	Kreyol  string   `json:"kreyol"`
	French  string   `json:"french"`
	English string   `json:"english"`
	Type    string   `json:"type"`
	Aliases []string `json:"aliases"`
}

var knownTypes = map[string]bool{"person": true, "place": true, "term": true}

func Load(path string) ([]Entry, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("reading glossary: %w", err)
	}
	defer file.Close()

	var entries []Entry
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

		var e Entry

		if err := jsonl.Decode(line, &e); err != nil {
			return nil, fmt.Errorf("%s line %d: %w", path, lineNumber, err)
		}

		if e.Kreyol == "" {
			return nil, fmt.Errorf("%s line %d: kreyol is required", path, lineNumber)
		}

		if !knownTypes[e.Type] {
			return nil, fmt.Errorf("%s line %d: unknown type %q", path, lineNumber, e.Type)
		}

		if seen[e.Kreyol] {
			return nil, fmt.Errorf("%s line %d: duplicate entry: %q", path, lineNumber, e.Kreyol)
		}
		seen[e.Kreyol] = true

		entries = append(entries, e)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading glossary: %w", err)
	}

	return entries, nil
}

func Render(entries []Entry) string {
	parts := make([]string, 0, len(entries))
	for _, e := range entries {
		var forms []string
		if e.French != "" {
			forms = append(forms, e.French)
		}
		if e.English != "" {
			forms = append(forms, e.English)
		}

		if len(forms) == 0 {
			parts = append(parts, e.Kreyol)
		} else {
			parts = append(parts, fmt.Sprintf("%s (%s)", e.Kreyol, strings.Join(forms, " / ")))
		}
	}
	return strings.Join(parts, ", ")
}
