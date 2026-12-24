package evals

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/claytonseraphin/temwen/internal/judge"
)

// RunRecord is one line of a run file: what one case produced in one run.
type RunRecord struct {
	CaseID         string        `json:"case_id"`
	Model          string        `json:"model"`          // registry ID, e.g. "claude-haiku"
	PromptVersion  string        `json:"prompt_version"` // e.g. "witness-1@cc2fd71b9ef0"
	GitCommit      string        `json:"git_commit"`     // short SHA
	GitDirty       bool          `json:"git_dirty"`      // true if there were uncommitted changes
	RawAnswer      string        `json:"raw_answer"`
	SpokenRaw      string        `json:"spoken_raw"`      // spoken text as parsed from the answer; what the checks judged
	SpokenFixed    string        `json:"spoken_fixed"`    // spoken text after Kreyòl auto-fix; equals SpokenRaw when nothing applied
	AutofixApplied []string      `json:"autofix_applied"` // "avoid→prefer" for each auto-fix rule that applied
	Cited          []string      `json:"cited"`
	Handoff        string        `json:"handoff"`
	Checks         []CheckResult `json:"checks"`
	InputTokens    int           `json:"input_tokens"` // with caching: the uncached part of the prompt only
	OutputTokens   int           `json:"output_tokens"`
	// CacheWriteTokens and CacheReadTokens are the prompt tokens written to
	// and read from the prompt cache (0 without caching).
	CacheWriteTokens int    `json:"cache_write_tokens"`
	CacheReadTokens  int    `json:"cache_read_tokens"`
	LatencyMS        int64  `json:"latency_ms"`
	Routed           bool   `json:"routed"`          // answered by RouteByYear, without a model call
	Error            string `json:"error,omitempty"` // set when the model call failed
	// Judge is the judge's grading, present only when the run used -judge and
	// the case was judged (not routed, not errored, not empty).
	Judge *judge.Record `json:"judge,omitempty"`
}

// RunFileName returns "<timestamp>-<prompt version>-<model>.jsonl". The time is
// UTC without colons, so names sort by date and are valid on every OS.
func RunFileName(start time.Time, promptVersion, model string) string {
	// A "/" in a model ID would otherwise be read as a folder.
	model = strings.ReplaceAll(model, "/", "_")
	return fmt.Sprintf("%s-%s-%s.jsonl", start.UTC().Format("20060102T150405Z"), promptVersion, model)
}

// RunLog writes run records to one JSONL file.
type RunLog struct {
	file *os.File
}

// CreateRunLog creates dir if needed and a new file in it. An existing file is
// an error: a run never overwrites another.
func CreateRunLog(dir, name string) (*RunLog, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create runs folder: %w", err)
	}
	file, err := os.OpenFile(filepath.Join(dir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return nil, fmt.Errorf("create run file: %w", err)
	}
	return &RunLog{file: file}, nil
}

// Path returns where the run is being written.
func (l *RunLog) Path() string {
	return l.file.Name()
}

// Write adds one record as one line. It is not buffered, so finished cases
// survive if the run is stopped.
func (l *RunLog) Write(r RunRecord) error {
	// Write empty lists as [], not null, so readers need no special case.
	if r.Cited == nil {
		r.Cited = []string{}
	}
	if r.Checks == nil {
		r.Checks = []CheckResult{}
	}
	if r.AutofixApplied == nil {
		r.AutofixApplied = []string{}
	}
	if r.Judge != nil && r.Judge.Criteria == nil {
		j := *r.Judge // a copy, so the caller's record is left as it was
		j.Criteria = []judge.Criterion{}
		r.Judge = &j
	}

	enc := json.NewEncoder(l.file) // Encode ends each record with a newline
	enc.SetEscapeHTML(false)       // keep <, > and & readable in answers
	if err := enc.Encode(r); err != nil {
		return fmt.Errorf("write run record %s: %w", r.CaseID, err)
	}
	return nil
}

// Close closes the run file.
func (l *RunLog) Close() error {
	if err := l.file.Close(); err != nil {
		return fmt.Errorf("close run file: %w", err)
	}
	return nil
}
