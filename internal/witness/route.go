package witness

import (
	"regexp"
	"strconv"

	"github.com/claytonseraphin/temwen/internal/config"
)

// yearPattern matches a whole 4-digit number from 1000 to 2099. \b keeps it
// from matching inside a longer number such as 12345.
var yearPattern = regexp.MustCompile(`\b(1\d{3}|20\d{2})\b`)

// RouteByYear reports whether the question should be handed off without
// asking the model, and to whom. A year before the start year of w's era goes
// to w's earlier handoff; a year at or after the end year goes to its later
// handoff. The era end is exclusive: an end of 1804-01-01 routes 1804 and
// later, and an end of 1915-07-28 routes 1915 too.
//
// A question that names any year inside the era is never routed: the witness
// answers it, so a question spanning two eras is not passed back and forth.
// Otherwise the first year in the question with a handoff on its side picks
// the target. ok is false when nothing routes.
//
// Any 4-digit number in range counts as a year, so a count such as
// "2000 sòlda" is also routed.
func RouteByYear(question string, w config.Witness) (target string, h config.Handoff, ok bool) {
	for _, match := range yearPattern.FindAllString(question, -1) {
		year, err := strconv.Atoi(match)
		if err != nil {
			continue // cannot happen: the pattern only matches digits
		}

		var dir string
		switch {
		case !w.Era.Start.IsZero() && year < w.Era.Start.Year():
			dir = config.Earlier
		case !w.Era.End.IsZero() && year >= w.Era.End.Year():
			dir = config.Later
		default:
			return "", config.Handoff{}, false // a year inside the era
		}

		if ok {
			continue // a target is already chosen; keep looking for an in-era year
		}
		target, h, ok = w.HandoffTo(dir)
	}
	return target, h, ok
}
