package main

import (
	"fmt"

	"github.com/claytonseraphin/temwen/internal/config"
)

// cacheTally counts the prompt-cache activity of a run's model calls: how
// many calls wrote to the cache and how many read from it, with their tokens.
type cacheTally struct {
	writes, writeTokens int
	reads, readTokens   int
}

// add counts one call's cache tokens. A call with neither counts as nothing.
func (t *cacheTally) add(write, read int) {
	if write > 0 {
		t.writes++
		t.writeTokens += write
	}
	if read > 0 {
		t.reads++
		t.readTokens += read
	}
}

// String gives the totals, e.g. "1 write (2840 tokens), 8 reads (22720 tokens)".
func (t cacheTally) String() string {
	return fmt.Sprintf("%s (%d tokens), %s (%d tokens)",
		plural(t.writes, "write"), t.writeTokens, plural(t.reads, "read"), t.readTokens)
}

func plural(n int, word string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", word)
	}
	return fmt.Sprintf("%d %ss", n, word)
}

// cacheUsage is what a case's usage line adds for the cache, e.g.
// ", cache read 2840", or "" when the call used no cache.
func cacheUsage(write, read int) string {
	s := ""
	if write > 0 {
		s += fmt.Sprintf(", cache write %d", write)
	}
	if read > 0 {
		s += fmt.Sprintf(", cache read %d", read)
	}
	return s
}

// caches reports whether calls to m use the prompt cache, so a run with
// zero cache reads is shown as such rather than hidden.
func caches(m config.Model) bool {
	return m.Provider == "anthropic" && m.CacheEnabled()
}
