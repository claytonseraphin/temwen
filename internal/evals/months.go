package evals

// monthNumbers maps month names, in lowercase, to their number. The
// dates_supported check reads answers and sources with it.
//
// FOR THE OWNER TO REVIEW, above all the Kreyòl names. Misspellings that models
// write are entries of their own, mapped to the month they most likely mean.
// Do not add variants without asking the owner.
var monthNumbers = map[string]int{
	// Kreyòl
	"janvye":  1,
	"fevriye": 2,
	"mas":     3, // see ambiguousMonths
	"avril":   4, // also French
	"me":      5, // see ambiguousMonths
	"jen":     6,
	"jwen":    6, // also spelled this way; the verb "to find" is "jwenn"
	"jiyè":    7,
	"out":     8, // see ambiguousMonths
	"septanm": 9,
	"oktòb":   10,
	"novanm":  11,
	"desanm":  12,

	// Kreyòl, known misspellings
	"jwiyen": 6,
	"jwiyè":  7,

	// French
	"janvier":   1,
	"février":   2,
	"mars":      3,
	"mai":       5,
	"juin":      6,
	"juillet":   7,
	"août":      8,
	"septembre": 9,
	"octobre":   10,
	"novembre":  11,
	"décembre":  12,

	// English
	"january":   1,
	"february":  2,
	"march":     3, // see ambiguousMonths
	"april":     4,
	"may":       5, // see ambiguousMonths
	"june":      6,
	"july":      7,
	"august":    8,
	"september": 9,
	"october":   10,
	"november":  11,
	"december":  12,
}

// ambiguousMonths are month names that are also common words. They count as
// months only directly before a 4-digit year ("me 1803") or directly after
// "mwa" ("mwa me").
var ambiguousMonths = map[string]bool{
	"mas":   true, // Kreyòl: mass
	"me":    true, // English pronoun
	"out":   true, // English: "carried out"
	"march": true, // English verb
	"may":   true, // English verb
}
