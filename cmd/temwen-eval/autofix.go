package main

import "github.com/claytonseraphin/temwen/internal/kreyolrules"

// autofix returns the spoken text after the Kreyòl auto-fix rules, and which
// rules applied. Only Kreyòl answers are fixed; others come back unchanged.
func autofix(lang, spoken string, rules []kreyolrules.Rule) (fixed string, applied []string) {
	if lang != "ht" {
		return spoken, nil
	}
	return kreyolrules.ApplyAutoFix(spoken, rules)
}
