package main

import (
	"context"
	"fmt"
	"log"

	"github.com/claytonseraphin/temwen/evals"
	"github.com/claytonseraphin/temwen/internal/config"
	"github.com/claytonseraphin/temwen/internal/llm"
)

func main() {
	ctx := context.Background()
	reg, err := config.Load("config/registry.yaml")
	if err != nil {
		log.Fatalf("load registry: %v", err)
	}

	witness, ok := reg.Witnesses["w1"]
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

	cases, err := evals.LoadCases("evals/cases.jsonl")
	if err != nil {
		log.Fatalf("load eval cases: %v", err)
	}

	ran, failed := 0, 0

	for _, c := range cases {
		if c.Witness != witness.ID {
			continue
		}
		ran++

		messages := []llm.Message{
			{Role: "system", Content: witness.PromptText},
			{Role: "user", Content: userMessage(c)},
		}

		fmt.Printf("=== %s | %s\n", c.CaseID, c.Question)

		reply, err := client.Chat(ctx, messages)
		if err != nil {
			fmt.Printf("ERROR: %v\n\n", err)
			failed++
			continue
		}

		fmt.Println(reply.Content)
		fmt.Printf("--- finish: %s | tokens: %d in, %d out | latency: %s\n\n",
			reply.FinishReason, reply.InputTokens, reply.OutputTokens, reply.Latency)
	}

	fmt.Printf("ran %d cases, %d errors\n", ran, failed)
}
