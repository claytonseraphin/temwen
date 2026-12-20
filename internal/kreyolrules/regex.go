package kreyolrules

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// groupRef matches the group references Go expands in a replacement: $1,
// $name, ${1}, ${name}. "$$" is a literal dollar sign and has no group.
var groupRef = regexp.MustCompile(`\$(?:\$|\{(\w+)\}|(\w+))`)

// compileRegex prepares an avoid_regex rule: the pattern, always matched
// ignoring case, and the groups its first prefer phrase uses.
func (r *Rule) compileRegex() error {
	if strings.TrimSpace(r.Display) == "" {
		return errors.New("display is required with avoid_regex")
	}
	re, err := regexp.Compile("(?i)" + r.AvoidRegex)
	if err != nil {
		return fmt.Errorf("invalid avoid_regex: %w", err)
	}

	// Go expands an unknown group to nothing, which would silently delete part
	// of the answer. "$1an" is such a trap: it means the group named "1an".
	for _, ref := range groupRef.FindAllStringSubmatch(r.Prefer[0], -1) {
		name := ref[1] + ref[2]
		if name == "" {
			continue // "$$"
		}
		n, err := strconv.Atoi(name)
		if known := err == nil && n <= re.NumSubexp() || re.SubexpIndex(name) >= 0; !known {
			return fmt.Errorf("prefer uses group %q, which avoid_regex does not have", name)
		}
	}
	r.re = re
	return nil
}

// FindRegex returns each distinct text in which an avoid_regex rule matches, in
// order. It returns nil for a literal rule.
func (r Rule) FindRegex(text string) []string {
	var found []string
	seen := map[string]bool{}
	for _, loc := range r.regexMatches(text) {
		if m := text[loc[0]:loc[1]]; !seen[m] {
			seen[m] = true
			found = append(found, m)
		}
	}
	return found
}

// replaceRegex replaces every match with Prefer[0], its $1-style groups filled
// in and its case adapted like a literal rule's. applied lists each distinct
// change as "matched→replacement".
func (r Rule) replaceRegex(text string) (fixed string, applied []string) {
	var b strings.Builder
	seen := map[string]bool{}
	last := 0 // end of the text already copied to b

	for _, loc := range r.regexMatches(text) {
		matched := text[loc[0]:loc[1]]
		replacement := matchCase(matched, string(r.re.ExpandString(nil, r.Prefer[0], text, loc)))
		b.WriteString(text[last:loc[0]])
		b.WriteString(replacement)
		last = loc[1]
		if !seen[matched] {
			seen[matched] = true
			applied = append(applied, matched+"→"+replacement)
		}
	}
	b.WriteString(text[last:])
	return b.String(), applied
}

// regexMatches returns the positions of the rule's matches, groups included.
// The check and the auto-fix both use it, so they always agree.
//
// Go's \b only knows ASCII letters and would start a word after "è", so the
// characters on both sides of a match are tested as for literal phrases.
func (r Rule) regexMatches(text string) [][]int {
	if r.re == nil {
		return nil
	}
	var matches [][]int
	for _, loc := range r.re.FindAllStringSubmatchIndex(text, -1) {
		if loc[0] == loc[1] {
			continue // an empty match is not a phrase
		}
		before, _ := utf8.DecodeLastRuneInString(text[:loc[0]])
		after, _ := utf8.DecodeRuneInString(text[loc[1]:])
		if !isWordRune(before) && !isWordRune(after) {
			matches = append(matches, loc)
		}
	}
	return matches
}
