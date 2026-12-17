# Temwen
Temwen: a voice-first multi-agent harness where AI witnesses from each era of Haitian history, grounded in primary sources, explain how Haiti got where it is today. Built in Go.

## Running the evals

`temwen-eval` asks a witness every question in `evals/cases.jsonl`, checks the answers and saves the results in `evals/runs/`. Run it from the repo root.

The Anthropic models need an API key, and each run makes paid API calls:

```bash
export ANTHROPIC_API_KEY=...
```

Run with the default model (`default_model` in `config/registry.yaml`):

```bash
go run ./cmd/temwen-eval
```

Run with another model from the registry:

```bash
go run ./cmd/temwen-eval -model claude-haiku-think
```

Print the witness's system prompt exactly as the model receives it, with the glossary and the Kreyòl rules filled in:

```bash
go run ./cmd/temwen-eval -print-prompt
```

This needs no API key and calls no model. The last line is the prompt version, which changes whenever the prompt, the glossary or the Kreyòl rules change what the model sees.

| Flag | What it does |
|---|---|
| `-model <id>` | Use this model from `config/registry.yaml` instead of `default_model`. An unknown ID is an error that lists the valid ones. |
| `-print-prompt` | Print the rendered system prompt and its version, then exit. |
