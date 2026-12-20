package main

import (
	"strings"

	"github.com/claytonseraphin/temwen/internal/kreyolrules"
	"github.com/claytonseraphin/temwen/internal/witness"
)

// lineBreakFix is the autofix_applied entry for joined lines.
const lineBreakFix = "line breaks→paragraph"

// autofix returns the spoken text after the automatic fixes, and which ones
// applied. Lines are joined into one paragraph in every language; the Kreyòl
// auto-fix rules then run on Kreyòl answers only.
func autofix(lang, spoken string, rules []kreyolrules.Rule) (fixed string, applied []string) {
	fixed, _ = witness.JoinLines(spoken)
	if strings.Contains(spoken, "\n") {
		applied = append(applied, lineBreakFix)
	}
	if lang != "ht" {
		return fixed, applied
	}
	fixed, ruleFixes := kreyolrules.ApplyAutoFix(fixed, rules)
	return fixed, append(applied, ruleFixes...)
}
