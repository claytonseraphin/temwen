package glossary

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/claytonseraphin/temwen/internal/jsonl"
)

type Entry struct {
	Kreyol  string   `json:"kreyol"`
	French  string   `json:"french"`
	English string   `json:"english"`
	Type    string   `json:"type"`
	Aliases []string `json:"aliases"`
	// Witnesses ties the entry to some witnesses only, for names that change
	// with the era ("Okap" is Cap-Français for w1, Cap-Haïtien for w2). Empty
	// means shared: the entry is rendered for every witness.
	Witnesses []string `json:"witnesses,omitempty"`
}

var knownTypes = map[string]bool{"person": true, "place": true, "term": true}

// Load reads the glossary at path. known is the set of witness IDs in the
// registry: every ID in an entry's witnesses must be one of them. The same
// Kreyòl form may appear in several entries only if their witness sets do not
// overlap; a shared entry overlaps with every witness.
func Load(path string, known map[string]bool) ([]Entry, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("reading glossary: %w", err)
	}
	defer file.Close()

	var entries []Entry
	seen := map[string][]seenEntry{} // kreyol → earlier entries with that form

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

		if err := checkWitnesses(e.Witnesses, known); err != nil {
			return nil, fmt.Errorf("%s line %d: %w", path, lineNumber, err)
		}

		for _, prev := range seen[e.Kreyol] {
			if overlap(prev.witnesses, e.Witnesses) {
				return nil, fmt.Errorf("%s line %d: duplicate entry: %q overlaps line %d: %s",
					path, lineNumber, e.Kreyol, prev.line, overlapDetail(prev.witnesses, e.Witnesses))
			}
		}
		seen[e.Kreyol] = append(seen[e.Kreyol], seenEntry{line: lineNumber, witnesses: e.Witnesses})

		entries = append(entries, e)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading glossary: %w", err)
	}

	return entries, nil
}

// seenEntry is an earlier entry with the same Kreyòl form, for error messages.
type seenEntry struct {
	line      int
	witnesses []string
}

// checkWitnesses checks that every ID in ids is a registry witness, listed once.
func checkWitnesses(ids []string, known map[string]bool) error {
	listed := map[string]bool{}
	for _, id := range ids {
		if !known[id] {
			return fmt.Errorf("unknown witness %q in witnesses: it must be a witness in the registry (a planned witness such as w3 needs its registry entry first)", id)
		}
		if listed[id] {
			return fmt.Errorf("witness %q is listed twice in witnesses", id)
		}
		listed[id] = true
	}
	return nil
}

// overlap reports whether two entries' witness sets share a witness. An empty
// set is shared by every witness, so it overlaps with any set.
func overlap(a, b []string) bool {
	if len(a) == 0 || len(b) == 0 {
		return true
	}
	return len(common(a, b)) > 0
}

// common returns the IDs in both a and b, in a's order.
func common(a, b []string) []string {
	inB := map[string]bool{}
	for _, id := range b {
		inB[id] = true
	}
	var both []string
	for _, id := range a {
		if inB[id] {
			both = append(both, id)
		}
	}
	return both
}

// overlapDetail says why two overlapping witness sets clash.
func overlapDetail(a, b []string) string {
	switch {
	case len(a) == 0 && len(b) == 0:
		return "both are shared by every witness"
	case len(a) == 0:
		return "the earlier entry is shared by every witness"
	case len(b) == 0:
		return "this entry is shared by every witness"
	}
	return "both are for " + strings.Join(common(a, b), ", ")
}

// ForWitness returns the entries rendered for witness id: the shared entries
// (no witnesses) and the entries for id, in file order.
func ForWitness(entries []Entry, id string) []Entry {
	var out []Entry
	for _, e := range entries {
		if len(e.Witnesses) == 0 || slices.Contains(e.Witnesses, id) {
			out = append(out, e)
		}
	}
	return out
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
