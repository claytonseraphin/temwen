package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"maps"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/claytonseraphin/temwen/internal/config"
	"github.com/claytonseraphin/temwen/internal/evals"
	"github.com/claytonseraphin/temwen/internal/judge"
	"github.com/claytonseraphin/temwen/internal/kreyolrules"
	"github.com/claytonseraphin/temwen/internal/llm"
	"github.com/claytonseraphin/temwen/internal/sources"
	"github.com/claytonseraphin/temwen/internal/witness"
)

// witnessData returns a witness's data files, relative to the repo root the
// runner is started from: its cases, evals/cases-<witness id>.jsonl, and its
// sources, data/sources/sources-<source_shelf>.jsonl.
func witnessData(w config.Witness) (casesPath, sourcesPath string, err error) {
	if w.SourceShelf == "" {
		return "", "", fmt.Errorf("witness %s: source_shelf is required to find its sources", w.ID)
	}
	return "evals/cases-" + w.ID + ".jsonl", "data/sources/sources-" + w.SourceShelf + ".jsonl", nil
}

// checkCaseWitness makes sure every case in a witness's case file is for that
// witness, so no case is run with another witness's prompt and sources.
func checkCaseWitness(cases []evals.Case, witnessID, path string) error {
	for _, c := range cases {
		if c.Witness != witnessID {
			return fmt.Errorf("%s: case %s is for witness %s, not %s", path, c.CaseID, c.Witness, witnessID)
		}
	}
	return nil
}

func joinOrNone(items []string) string {
	if len(items) == 0 {
		return "none"
	}
	return strings.Join(items, ", ")
}

// printPrompt writes a system prompt exactly as the model receives it, then
// its version alone on the last line.
func printPrompt(out io.Writer, text, version string) error {
	end := "\n"
	if strings.HasSuffix(text, "\n") {
		end = "" // the prompt already ends its last line
	}
	if _, err := fmt.Fprintf(out, "%s%s%s\n", text, end, version); err != nil {
		return fmt.Errorf("print prompt: %w", err)
	}
	return nil
}

// selectModel returns the model with the given ID, or the registry's default
// model when id is empty.
func selectModel(reg *config.Registry, id string) (config.Model, error) {
	if id == "" {
		id = reg.DefaultModel
	}
	model, ok := reg.Models[id]
	if !ok {
		known := slices.Sorted(maps.Keys(reg.Models))
		return config.Model{}, fmt.Errorf("unknown model %q, want one of: %s", id, strings.Join(known, ", "))
	}
	return model, nil
}

// selectWitness returns the witness with the given ID from the registry.
func selectWitness(reg *config.Registry, id string) (config.Witness, error) {
	w, ok := reg.Witnesses[id]
	if !ok {
		known := slices.Sorted(maps.Keys(reg.Witnesses))
		return config.Witness{}, fmt.Errorf("unknown witness %q, want one of: %s", id, strings.Join(known, ", "))
	}
	return w, nil
}

// batch holds what stays the same across the runs of one eval invocation.
type batch struct {
	client  llm.ChatModel
	witness config.Witness
	model   config.Model
	cases   []evals.Case
	sources map[string]sources.Source
	rules   []kreyolrules.Rule
	commit  string
	dirty   bool
	judge   *judge.Judge // nil unless -judge
}

// runOnce runs every case of the witness once, writes the records to a new run
// file called name, prints each answer and adds each case's result to sum.
// Model-call errors are recorded, not returned; returned errors stop the batch.
func (b batch) runOnce(ctx context.Context, name string, run, total int, sum *summary) error {
	runLog, err := evals.CreateRunLog("evals/runs", name)
	if err != nil {
		return fmt.Errorf("start run log: %w", err)
	}
	// Closing twice is harmless; the deferred call only matters on early returns.
	defer runLog.Close()

	if total > 1 {
		fmt.Printf("=== run %d/%d ===\n", run, total)
	}
	fmt.Printf("witness:        %s\nmodel:          %s\nprompt version: %s\n",
		b.witness.ID, b.model.ID, b.witness.PromptVersion)
	if b.judge != nil {
		fmt.Printf("judge:          %s (%s)\n", b.judge.ModelID, b.judge.PromptVersion)
	}
	fmt.Printf("writing to:     %s\n\n", runLog.Path())

	// failed counts FAIL verdicts; errored counts cases with no answer to check.
	// warned counts warnings, which never change a verdict.
	passed, failed, errored, warned := 0, 0, 0, 0
	// The judge's counts, apart: clean = no failed criterion and no error.
	judgeClean, judgeFlagged, judgeErrors := 0, 0, 0
	var witnessCache, judgeCache cacheTally // prompt-cache activity of this run

	for _, c := range b.cases {
		if c.Witness != b.witness.ID {
			continue
		}

		content, err := userMessage(c, b.sources)
		fmt.Println(content)
		if err != nil {
			return fmt.Errorf("build user content: %w", err)
		}
		messages := []llm.Message{
			{Role: "system", Content: b.witness.PromptText},
			{Role: "user", Content: content},
		}

		record := evals.RunRecord{
			CaseID:        c.CaseID,
			Model:         b.model.ID,
			PromptVersion: b.witness.PromptVersion,
			GitCommit:     b.commit,
			GitDirty:      b.dirty,
		}

		// A question about another era is handed off without asking the model.
		target, handoff, routed := witness.RouteByYear(c.Question, b.witness)
		record.Routed = routed

		var reply llm.Reply
		if routed {
			reply, err = routedReply(b.witness.ID, target, handoff, c.Lang)
			if err != nil {
				return fmt.Errorf("case %s: %w", c.CaseID, err)
			}
		} else {
			reply, err = b.client.Chat(ctx, messages)
		}
		if err != nil {
			fmt.Printf("ERROR: %v\n\n", err)
			errored++
			sum.add(c.CaseID, []string{errorCheck}, nil)
			record.Error = err.Error()
			if err := runLog.Write(record); err != nil {
				return fmt.Errorf("save run: %w", err)
			}
			continue
		}

		a := witness.ParseAnswer(reply.Content)

		// Checks judge the raw answer, so they measure the model, not the fix.
		results := evals.Check(c, a, reply.FinishReason, b.witness.MaxWords(), b.rules, b.sources)
		fixed, applied := autofix(c.Lang, a.Spoken, b.rules)

		record.RawAnswer = reply.Content
		record.SpokenRaw = a.Spoken
		record.SpokenFixed = fixed
		record.AutofixApplied = applied
		record.Cited = a.Cited
		record.Handoff = a.Handoff
		record.Checks = results
		record.InputTokens = reply.InputTokens
		record.OutputTokens = reply.OutputTokens
		record.CacheWriteTokens = reply.CacheWriteTokens
		record.CacheReadTokens = reply.CacheReadTokens
		witnessCache.add(reply.CacheWriteTokens, reply.CacheReadTokens)
		record.LatencyMS = reply.Latency.Milliseconds()

		// The judge grades the raw answer, like the checks. A routed answer is
		// a fixed line, and an empty one has nothing to grade.
		judgeReport := ""
		if b.judge != nil && !routed && strings.TrimSpace(a.Spoken) != "" {
			in, err := judgeInput(c, b.sources, a.Spoken)
			if err != nil {
				return err
			}
			rec := b.judge.Grade(ctx, in)
			record.Judge = &rec
			judgeCache.add(rec.CacheWriteTokens, rec.CacheReadTokens)
			judgeReport = judgeLines(rec)

			sum.addJudge(c.CaseID, rec)
			switch {
			case rec.Error != "":
				judgeErrors++
			case len(rec.Failed()) > 0:
				judgeFlagged++
			default:
				judgeClean++
			}
		}

		if err := runLog.Write(record); err != nil {
			return fmt.Errorf("save run: %w", err)
		}

		fails := failedChecks(results)
		warnings := checkWarnings(results)
		warned += len(warnings)
		sum.add(c.CaseID, fails, warnings)

		verdict := "PASS"
		if len(fails) == 0 {
			passed++
		} else {
			verdict = "FAIL"
			failed++
		}

		usage := fmt.Sprintf("(%d tokens out, %s%s)", reply.OutputTokens, reply.Latency.Round(100*time.Millisecond),
			cacheUsage(reply.CacheWriteTokens, reply.CacheReadTokens))
		if routed {
			usage = "ROUTED"
		}

		autofixLine := ""
		if len(applied) > 0 {
			autofixLine = fmt.Sprintf("  ~ autofix: %s\n", strings.Join(applied, ", "))
		}

		fmt.Printf("provided: %s\ncited:    %s\nexpected: %s\n> %s\n%s%s%s%s  %s\n\n",
			joinOrNone(c.SourceIDs),
			joinOrNone(a.Cited),
			joinOrNone(c.Expect.ExpectedSources),
			a.Spoken,
			autofixLine,
			problemLines(results),
			judgeReport,
			verdict,
			usage,
		)
	}

	if err := runLog.Close(); err != nil {
		return fmt.Errorf("save run: %w", err)
	}

	fmt.Printf("%d passed / %d failed / %d errors / %d warnings\n", passed, failed, errored, warned)
	if b.judge != nil {
		fmt.Printf("judge (advisory): %d clean / %d flagged / %d errors\n", judgeClean, judgeFlagged, judgeErrors)
	}
	// Zero reads on a caching model means the system prompt changed between
	// calls (or is under the model's minimum cacheable length).
	if caches(b.model) || witnessCache != (cacheTally{}) {
		fmt.Printf("witness cache: %s\n", witnessCache)
	}
	if b.judge != nil {
		fmt.Printf("judge cache: %s\n", judgeCache)
	}
	return nil
}

func main() {
	witnessID := flag.String("witness", "w1", "witness ID from the registry: picks its prompt, evals/cases-<id>.jsonl and data/sources/sources-<source_shelf>.jsonl; with -calibrate-judge, runs only that witness's items (default there: every item)")
	showPrompt := flag.Bool("print-prompt", false, "print the rendered system prompt and its version, then exit")
	modelID := flag.String("model", "", "model ID from the registry (default: its default_model)")
	runs := flag.Int("runs", 1, "run the whole case set this many times, one run file each")
	calibrateJudge := flag.Bool("calibrate-judge", false, "grade the saved answers in "+calibrationPath+" with the judge and compare with the owner's verdicts; no witness calls")
	judgeRepeat := flag.Int("judge-repeat", 1, "with -calibrate-judge, grade each saved answer this many times")
	useJudge := flag.Bool("judge", false, "grade each answer with the registry's judge_model (one extra model call per case); with -print-prompt, print the judge prompt")
	flag.Parse()
	witnessSet := false // -calibrate-judge runs every witness's items unless -witness is given
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "witness" {
			witnessSet = true
		}
	})

	if *runs < 1 {
		log.Fatalf("-runs must be at least 1, got %d", *runs)
	}
	if *judgeRepeat < 1 {
		log.Fatalf("-judge-repeat must be at least 1, got %d", *judgeRepeat)
	}
	if *judgeRepeat != 1 && !*calibrateJudge {
		log.Fatal("-judge-repeat only applies to -calibrate-judge")
	}
	if *calibrateJudge && (*modelID != "" || *runs != 1 || *showPrompt) {
		log.Fatal("-calibrate-judge makes no witness calls: drop -model, -runs and -print-prompt")
	}

	ctx := context.Background()
	reg, err := config.Load("config/registry.yaml")
	if err != nil {
		log.Fatalf("load registry: %v", err)
	}

	// Before the witness client: calibration needs only the judge, and each
	// item names its own witness.
	if *calibrateJudge {
		only := ""
		if witnessSet {
			only = *witnessID
		}
		agreed, err := calibrate(ctx, reg, only, *judgeRepeat)
		if err != nil {
			log.Fatal(err)
		}
		if !agreed {
			os.Exit(1)
		}
		return
	}

	selected, err := selectWitness(reg, *witnessID)
	if err != nil {
		log.Fatal(err)
	}
	casesPath, sourcesPath, err := witnessData(selected)
	if err != nil {
		log.Fatal(err)
	}

	// Before llm.New, so it needs no API key.
	if *showPrompt {
		text, version := selected.PromptText, selected.PromptVersion
		if *useJudge {
			if reg.JudgeModel == "" {
				log.Fatal(errNoJudge)
			}
			text, version = selected.JudgePromptText, selected.JudgePromptVersion
		}
		if err := printPrompt(os.Stdout, text, version); err != nil {
			log.Fatal(err)
		}
		return
	}

	model, err := selectModel(reg, *modelID)
	if err != nil {
		log.Fatal(err)
	}

	client, err := llm.New(model)
	if err != nil {
		log.Fatalf("create client: %v", err)
	}

	// Built before any call, so a missing judge key fails early.
	var j *judge.Judge
	if *useJudge {
		j, err = newJudge(reg, selected)
		if err != nil {
			log.Fatal(err)
		}
		if j.ModelID == model.ID {
			fmt.Printf("warning: the judge and the witness are the same model (%s); it may share the witness's blind spots\n\n", model.ID)
		}
	}

	sources, err := sources.LoadSources(sourcesPath)
	if err != nil {
		log.Fatalf("load witness sources: %v", err)
	}

	cases, err := evals.LoadCases(casesPath)
	if err != nil {
		log.Fatalf("load eval cases: %v", err)
	}
	if err := checkCaseWitness(cases, selected.ID, casesPath); err != nil {
		log.Fatal(err)
	}

	commit, dirty, err := gitState(".")
	if err != nil {
		log.Fatalf("read git state: %v", err)
	}

	b := batch{
		client:  client,
		witness: selected,
		model:   model,
		cases:   cases,
		sources: sources,
		rules:   reg.Rules,
		commit:  commit,
		dirty:   dirty,
		judge:   j,
	}
	start := time.Now() // shared by all run files of this batch
	var sum summary

	for run := 1; run <= *runs; run++ {
		name := runFileName(start, selected.PromptVersion, model.ID, run, *runs)
		if err := b.runOnce(ctx, name, run, *runs, &sum); err != nil {
			log.Fatal(err)
		}
	}

	if *runs > 1 {
		fmt.Printf("\nsummary over %d runs:\n", *runs)
		if err := sum.write(os.Stdout); err != nil {
			log.Fatal(err)
		}
	}

	if sum.anyFailed() {
		os.Exit(1)
	}
}
