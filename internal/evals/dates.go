package evals

import (
	"cmp"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/claytonseraphin/temwen/internal/sources"
)

// monthWord is a month name found in a text. Years are written as in the text:
// "1802", or "1770s" for a decade.
type monthWord struct {
	word   string // lowercase
	number int
	year   string // the year directly after the month; empty if none
	entry  string // the year opening the chronology entry around it; empty if none
}

// unsupportedDates returns the dates in spoken, each listed once, that the
// provided sources do not support. A month directly followed by a year must
// match a source's month and year; a month alone must appear in a source with
// any year.
//
// A source gives a month and year through its date (1801-07-08 is July 1801)
// and its text: the year directly after the month ("April 1803"), or else the
// year opening its chronology entry ("1802: ... arrested in June").
//
// Limitation: it checks that the date exists in the sources, not that it goes
// with the right event.
func unsupportedDates(spoken string, provided []sources.Source) []string {
	years := map[int][]string{} // month number → its years in the sources; "" is unknown
	add := func(month int, year string) {
		if !slices.Contains(years[month], year) {
			years[month] = append(years[month], year)
		}
	}
	for _, s := range provided {
		// Dates that are empty or only a year name no month.
		if date, err := time.Parse(time.DateOnly, s.Date); err == nil {
			add(int(date.Month()), date.Format("2006"))
		}
		for _, m := range monthsIn(s.Text) {
			add(m.number, cmp.Or(m.year, m.entry))
		}
	}

	var missing []string
	for _, m := range monthsIn(spoken) {
		known := years[m.number]
		supported := len(known) > 0
		detail := m.word
		if m.year != "" {
			supported = slices.ContainsFunc(known, func(y string) bool { return yearMatches(m.year, y) })
			detail += " " + m.year
			if len(known) > 0 {
				detail += " (sources: " + sourceDates(m.number, known) + ")"
			}
		}
		if !supported && !slices.Contains(missing, detail) {
			missing = append(missing, detail)
		}
	}
	return missing
}

// yearMatches reports whether an answer's year fits a source's: the same year,
// or one inside the source's decade.
func yearMatches(year, source string) bool {
	if decade, ok := strings.CutSuffix(source, "0s"); ok {
		return strings.HasPrefix(year, decade)
	}
	return year == source
}

// sourceDates lists a month with each of its years: "July 1801, July 1802".
func sourceDates(month int, years []string) string {
	dates := make([]string, len(years))
	for i, y := range years {
		dates[i] = strings.TrimSpace(time.Month(month).String() + " " + y)
	}
	return strings.Join(dates, ", ")
}

// monthsIn returns the month names in text, in order. Only whole words count;
// ambiguous names need a year after or "mwa" before. A chronology entry starts
// at "<year>:" or "<year>s:" and runs until the next one.
func monthsIn(text string) []monthWord {
	var months []monthWord
	text = strings.ToLower(text)
	words := wordSpans(text)
	entry := ""
	for i, w := range words {
		word := text[w.start:w.end]
		if isYear(strings.TrimSuffix(word, "s")) {
			// French puts a space before the colon.
			rest := strings.TrimLeftFunc(text[w.end:], unicode.IsSpace)
			if strings.HasPrefix(rest, ":") {
				entry = word
			}
			continue
		}
		number, ok := monthNumbers[word]
		if !ok {
			continue
		}

		year := ""
		if i+1 < len(words) && onlySpace(text[w.end:words[i+1].start]) {
			if next := text[words[i+1].start:words[i+1].end]; isYear(next) {
				year = next
			}
		}
		if ambiguousMonths[word] && year == "" {
			afterMwa := i > 0 && text[words[i-1].start:words[i-1].end] == "mwa" &&
				onlySpace(text[words[i-1].end:w.start])
			if !afterMwa {
				continue
			}
		}
		months = append(months, monthWord{word: word, number: number, year: year, entry: entry})
	}
	return months
}

// span is the position of a word in a text.
type span struct{ start, end int }

// wordSpans returns the position of every run of word characters in text.
func wordSpans(text string) []span {
	var spans []span
	start := -1 // start of the current word, or -1 between words
	for i, r := range text {
		switch {
		case isWordRune(r) && start < 0:
			start = i
		case !isWordRune(r) && start >= 0:
			spans = append(spans, span{start, i})
			start = -1
		}
	}
	if start >= 0 {
		spans = append(spans, span{start, len(text)})
	}
	return spans
}

func onlySpace(s string) bool {
	return strings.TrimSpace(s) == ""
}

// isYear reports whether word is exactly 4 digits.
func isYear(word string) bool {
	return len(word) == 4 && digitRun.FindString(word) == word
}
