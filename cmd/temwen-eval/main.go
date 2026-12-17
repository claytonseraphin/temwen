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
	"github.com/claytonseraphin/temwen/internal/llm"
	"github.com/claytonseraphin/temwen/internal/sources"
	"github.com/claytonseraphin/temwen/internal/witness"
)

func joinOrNone(items []string) string {
	if len(items) == 0 {
		return "none"
	}
	return strings.Join(items, ", ")
}

// printPrompt writes the system prompt exactly as the model receives it, then
// its version alone on the last line.
func printPrompt(out io.Writer, w config.Witness) error {
	end := "\n"
	if strings.HasSuffix(w.PromptText, "\n") {
		end = "" // the prompt already ends its last line
	}
	if _, err := fmt.Fprintf(out, "%s%s%s\n", w.PromptText, end, w.PromptVersion); err != nil {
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

func main() {
	showPrompt := flag.Bool("print-prompt", false, "print the rendered system prompt and its version, then exit")
	modelID := flag.String("model", "", "model ID from the registry (default: its default_model)")
	flag.Parse()

	ctx := context.Background()
	reg, err := config.Load("config/registry.yaml")
	if err != nil {
		log.Fatalf("load registry: %v", err)
	}

	selected, ok := reg.Witnesses["w1"]
	if !ok {
		log.Fatalf("witness w1 not found in registry")
	}

	// Before llm.New, so it needs no API key.
	if *showPrompt {
		if err := printPrompt(os.Stdout, selected); err != nil {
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

	sources, err := sources.LoadSources("data/sources/sources-w1.jsonl")
	if err != nil {
		log.Fatalf("load witness sources: %v", err)
	}

	cases, err := evals.LoadCases("evals/cases.jsonl")
	if err != nil {
		log.Fatalf("load eval cases: %v", err)
	}

	commit, dirty, err := gitState(".")
	if err != nil {
		log.Fatalf("read git state: %v", err)
	}

	runLog, err := evals.CreateRunLog("evals/runs", evals.RunFileName(time.Now(), selected.PromptVersion, model.ID))
	if err != nil {
		log.Fatalf("start run log: %v", err)
	}

	fmt.Printf("witness:        %s\nmodel:          %s\nprompt version: %s\nwriting to:     %s\n\n",
		selected.ID, model.ID, selected.PromptVersion, runLog.Path())

	// failed counts FAIL verdicts; errored counts cases with no answer to check.
	passed, failed, errored := 0, 0, 0

	for _, c := range cases {
		if c.Witness != selected.ID {
			continue
		}

		content, err := userMessage(c, sources)
		fmt.Println(content)
		if err != nil {
			log.Fatalf("building user content: %v", err)
		}
		messages := []llm.Message{
			{Role: "system", Content: selected.PromptText},
			{Role: "user", Content: content},
		}

		record := evals.RunRecord{
			CaseID:        c.CaseID,
			Model:         model.ID,
			PromptVersion: selected.PromptVersion,
			GitCommit:     commit,
			GitDirty:      dirty,
		}

		reply, err := client.Chat(ctx, messages)
		if err != nil {
			fmt.Printf("ERROR: %v\n\n", err)
			errored++
			record.Error = err.Error()
			if err := runLog.Write(record); err != nil {
				log.Fatalf("save run: %v", err)
			}
			continue
		}

		a := witness.ParseAnswer(reply.Content)

		results := evals.Check(c, a, reply.FinishReason, reg.Rules)

		record.RawAnswer = reply.Content
		record.Cited = a.Cited
		record.Handoff = a.Handoff
		record.Checks = results
		record.InputTokens = reply.InputTokens
		record.OutputTokens = reply.OutputTokens
		record.LatencyMS = reply.Latency.Milliseconds()
		if err := runLog.Write(record); err != nil {
			log.Fatalf("save run: %v", err)
		}

		//fmt.Println(reply.Content)
		//fmt.Println(results)

		ok := true
		var failures strings.Builder
		for _, r := range results {
			if !r.Pass {
				ok = false
				fmt.Fprintf(&failures, "  x %s  %s\n", r.Name, r.Detail)
			}
		}

		verdict := "PASS"
		if ok {
			passed++
		} else {
			verdict = "FAIL"
			failed++
		}

		fmt.Printf("provided: %s\ncited:    %s\nexpected: %s\n> %s\n%s%s  (%d tokens out, %s)\n\n",
			joinOrNone(c.SourceIDs),
			joinOrNone(a.Cited),
			joinOrNone(c.Expect.ExpectedSources),
			a.Spoken,
			failures.String(),
			verdict,
			reply.OutputTokens,
			reply.Latency.Round(100*time.Millisecond),
		)
	}

	// Closed here, not with defer: os.Exit below would skip a deferred call.
	if err := runLog.Close(); err != nil {
		log.Fatalf("save run: %v", err)
	}

	fmt.Printf("%d passed / %d failed / %d errors\n", passed, failed, errored)
	if failed > 0 || errored > 0 {
		os.Exit(1)
	}
}
