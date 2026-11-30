package main

import (
	"context"
	"fmt"
	"log"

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

	model := reg.Models[reg.DefaultModel]
	if !ok {
		log.Fatalf("default model %q not found in registry", reg.DefaultModel)
	}

	client, err := llm.New(model)
	if err != nil {
		log.Fatalf("create client: %v", err)
	}

	messages := []llm.Message{
		{Role: "system", Content: witness.PromptText},
		{Role: "user", Content: "SOURCES: (none provided)\n\nQUESTION: Ki moun ki te Tousen Louvèti?"},
	}

	reply, err := client.Chat(ctx, messages)
	if err != nil {
		log.Fatalf("chat: %v", err)
	}

	fmt.Println(reply.Content)
	fmt.Printf("\n---\nfinish: %s | tokens: %d in, %d out | latency: %s\n",
		reply.FinishReason, reply.InputTokens, reply.OutputTokens, reply.Latency)
}
