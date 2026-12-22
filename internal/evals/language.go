package evals

import (
	"fmt"
	"strings"
	"unicode"
)

// Shorter answers have too few words to judge their language.
const minLanguageWords = 5

// validLangs returns the languages a case can ask for.
func validLangs() map[string]bool {
	return toSet([]string{"ht", "fr", "en"})
}

// countMarkers counts, per language, how many words of text are common words
// of that language. It also returns the total number of words.
func countMarkers(text string) (counts map[string]int, words int) {
	markers := map[string]map[string]bool{
		"ht": toSet([]string{"mwen", "li", "te", "yo", "nan", "ak", "pou", "sa", "ki", "pa"}),
		"fr": toSet([]string{"le", "la", "les", "des", "est", "il", "et", "du", "une", "pas"}),
		"en": toSet([]string{"the", "and", "was", "he", "of", "to", "in", "is", "his", "not", "you", "my", "that", "i"}),
	}

	tokens := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r)
	})

	counts = make(map[string]int, len(markers))
	for _, token := range tokens {
		for lang, set := range markers {
			if set[token] {
				counts[lang]++
			}
		}
	}
	return counts, len(tokens)
}

// checkLanguage reports whether text looks like it is in lang. It passes when
// it cannot tell: a short text, or a tie for the highest count.
func checkLanguage(lang, text string) (pass bool, detail string) {
	counts, words := countMarkers(text)
	detail = fmt.Sprintf("expected=%s ht=%d fr=%d en=%d", lang, counts["ht"], counts["fr"], counts["en"])

	if words < minLanguageWords {
		return true, detail + " (too short to judge)"
	}

	highest := max(counts["ht"], counts["fr"], counts["en"])
	var leaders []string
	for _, l := range []string{"ht", "fr", "en"} {
		if counts[l] == highest {
			leaders = append(leaders, l)
		}
	}
	if len(leaders) > 1 {
		return true, detail + " (tie)"
	}
	return leaders[0] == lang, detail
}
