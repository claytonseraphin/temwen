package main

import (
	"github.com/claytonseraphin/temwen/evals"
)

func userMessage(c evals.Case) string {
	return "SOURCES: (none provided)\n\nQUESTION: " + c.Question
}
