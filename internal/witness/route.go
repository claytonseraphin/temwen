package witness

import (
	"regexp"
	"strconv"

	"github.com/claytonseraphin/temwen/internal/config"
)

// yearPattern matches a whole 4-digit number from 1000 to 2099. \b keeps it
// from matching inside a longer number such as 12345.
var yearPattern = regexp.MustCompile(`\b(1\d{3}|20\d{2})\b`)

// RouteByYear reports whether the question names a year at or after the end of
// w's era, so it should be handed off without asking the model. The era end is
// exclusive: an end of 1804-01-01 routes 1804 and later. A witness with no era
// end, or with no witness to hand off to, never routes.
//
// Any 4-digit number in range counts as a year, so a count such as
// "2000 sòlda" is also routed.
func RouteByYear(question string, w config.Witness) (handoff bool) {
	if w.Era.End.IsZero() || len(w.HandoffTo) == 0 {
		return false
	}
	endYear := w.Era.End.Year()
	for _, match := range yearPattern.FindAllString(question, -1) {
		year, err := strconv.Atoi(match)
		if err != nil {
			continue // cannot happen: the pattern only matches digits
		}
		if year >= endYear {
			return true
		}
	}
	return false
}
