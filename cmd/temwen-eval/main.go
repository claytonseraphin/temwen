package main

import (
	"context"
	"fmt"
	"log"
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

func main() {
	ctx := context.Background()
	reg, err := config.Load("config/registry.yaml")
	if err != nil {
		log.Fatalf("load registry: %v", err)
	}

	selected, ok := reg.Witnesses["w1"]
	if !ok {
		log.Fatalf("witness w1 not found in registry")
	}

	model, ok := reg.Models[reg.DefaultModel]
	if !ok {
		log.Fatalf("default model %q not found in registry", reg.DefaultModel)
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

	ran, failed := 0, 0

	for _, c := range cases {
		if c.Witness != selected.ID {
			continue
		}
		ran++

		content, err := userMessage(c, sources)
		fmt.Println(content)
		if err != nil {
			log.Fatalf("building user content: %v", err)
		}
		messages := []llm.Message{
			{Role: "system", Content: selected.PromptText},
			{Role: "user", Content: content},
		}

		reply, err := client.Chat(ctx, messages)
		if err != nil {
			fmt.Printf("ERROR: %v\n\n", err)
			failed++
			continue
		}

		a := witness.ParseAnswer(reply.Content)

		results := evals.Check(c, a, reply.FinishReason)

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
		if !ok {
			verdict = "FAIL"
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
}
