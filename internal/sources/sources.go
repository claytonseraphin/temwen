package sources

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"strings"

	"github.com/claytonseraphin/temwen/internal/jsonl"
)

// Source is one source text on a witness's shelf. Type is primary,
// scholarship, notes, literature or image; it is not checked against a list.
type Source struct {
	ID     string   `json:"id"`
	Shelf  string   `json:"shelf"`
	Title  string   `json:"title"`
	Date   string   `json:"date"`
	Type   string   `json:"type"`
	Lang   string   `json:"lang"`
	Rights []string `json:"rights"`
	// Perspective says whose view the source gives, for example
	// "elite and mulâtre perspective (Ardouin)". Optional.
	Perspective string `json:"perspective"`
	Text        string `json:"text"`
}

// Block renders s as the <source> block a model reads: id, title, date and
// type, then perspective only when it is set, then the full text.
func Block(s Source) string {
	var b strings.Builder
	fmt.Fprintf(&b, "<source id=%q title=%q date=%q type=%q", s.ID, s.Title, s.Date, s.Type)
	if s.Perspective != "" {
		fmt.Fprintf(&b, " perspective=%q", s.Perspective)
	}
	fmt.Fprintf(&b, ">\n%s\n</source>", s.Text)
	return b.String()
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
