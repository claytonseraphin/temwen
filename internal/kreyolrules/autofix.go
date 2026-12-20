package kreyolrules

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// ApplyAutoFix replaces, in text, every whole-word match of an auto_fix rule's
// avoid phrase with its first prefer phrase, ignoring case. Rules run in order,
// each on the result of the previous one. applied lists each rule that changed
// something, as "avoid→prefer"; a regex rule lists the texts it replaced, as
// "nan 1801→an 1801".
//
// Word boundaries follow the kreyol_rules check: the characters on both sides
// must not be letters, digits or accent marks, so "te abolisyone" is untouched.
func ApplyAutoFix(text string, rules []Rule) (fixed string, applied []string) {
	fixed = text
	for _, r := range rules {
		if !r.AutoFix || len(r.Prefer) == 0 {
			continue
		}
		if r.re != nil {
			var changes []string
			fixed, changes = r.replaceRegex(fixed)
			applied = append(applied, changes...)
			continue
		}
		if r.Avoid == "" {
			continue
		}
		var changed bool
		fixed, changed = replacePhrase(fixed, r.Avoid, r.Prefer[0])
		if changed {
			applied = append(applied, r.Avoid+"→"+r.Prefer[0])
		}
	}
	return fixed, applied
}

// replacePhrase replaces every whole-word, case-insensitive match of phrase in
// text. Scanning resumes after each replacement, so a replacement that contains
// the phrase is never matched again.
func replacePhrase(text, phrase, replacement string) (string, bool) {
	var b strings.Builder
	changed := false
	last := 0 // end of the text already copied to b

	for i := 0; i < len(text); {
		end := i + len(phrase)
		// EqualFold on the original text, not on a lowercased copy, so i stays
		// a valid position. A match whose case form has another byte length is
		// skipped; Kreyòl letters (è/È, ò/Ò) have the same length.
		if end <= len(text) && strings.EqualFold(text[i:end], phrase) {
			before, _ := utf8.DecodeLastRuneInString(text[:i])
			after, _ := utf8.DecodeRuneInString(text[end:])
			if !isWordRune(before) && !isWordRune(after) {
				b.WriteString(text[last:i])
				b.WriteString(matchCase(text[i:end], replacement))
				last, i = end, end
				changed = true
				continue
			}
		}
		_, size := utf8.DecodeRuneInString(text[i:])
		i += size
	}

	if !changed {
		return text, false
	}
	b.WriteString(text[last:])
	return b.String(), true
}

// matchCase adapts replacement to the case of matched, in the simple cases
// only: an all-caps match gives all caps, a match starting with a capital gives
// a capital first letter. Case is only raised, never lowered, so a replacement
// written with a capital (a name) keeps it.
func matchCase(matched, replacement string) string {
	letters, upper := 0, 0
	for _, r := range matched {
		if unicode.IsLetter(r) {
			letters++
			if unicode.IsUpper(r) {
				upper++
			}
		}
	}
	if letters > 1 && upper == letters {
		return strings.ToUpper(replacement)
	}

	first, _ := utf8.DecodeRuneInString(matched)
	if unicode.IsUpper(first) {
		r, size := utf8.DecodeRuneInString(replacement)
		return string(unicode.ToUpper(r)) + replacement[size:]
	}
	return replacement
}

// isWordRune reports whether r can be part of a word or number. At the start or
// end of a text, decoding gives utf8.RuneError, which is not a word rune. Same
// rule as the kreyol_rules check in package evals.
func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r)
}
