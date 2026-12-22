package sources

import (
	"bufio"
	"bytes"
	"fmt"
	"os"

	"github.com/claytonseraphin/temwen/internal/jsonl"
)

type Source struct {
	ID     string   `json:"id"`
	Shelf  string   `json:"shelf"`
	Title  string   `json:"title"`
	Date   string   `json:"date"`
	Type   string   `json:"type"`
	Lang   string   `json:"lang"`
	Rights []string `json:"rights"`
	Text   string   `json:"text"`
}

func LoadSources(path string) (map[string]Source, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("reading sources: %w", err)
	}
	defer file.Close()

	var sources = make(map[string]Source)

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

		var s Source
		if err := jsonl.Decode(line, &s); err != nil {
			return nil, fmt.Errorf("%s line %d: %w", path, lineNumber, err)
		}

		if s.ID == "" || s.Shelf == "" || s.Title == "" {
			return nil, fmt.Errorf("%s line %d: source id, shelf and title are required", path, lineNumber)
		}

		_, ok := sources[s.ID]
		if ok {
			return nil, fmt.Errorf("%s line %d: duplicate source id %q", path, lineNumber, s.ID)
		}

		sources[s.ID] = s
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading file: %w", err)
	}

	return sources, nil

}
