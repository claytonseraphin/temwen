# Temwen — Project Status

_Last updated: 2026-11-29_

Temwen ("witness" in Kreyòl) is a voice-first, multi-agent harness in Go. AI witnesses from different eras of Haitian history answer questions from curated sources and hand off to each other across eras.

---

## Where we are

**Phase 1: Witnesses 1 and 2, text only, local Qwen.**
The registry, the LLM client and a first end-to-end run all work. Next: the eval runner.

---

## Done

### Project setup
- [x] Go module `github.com/claytonseraphin/temwen`
- [x] Folder structure: `cmd/`, `internal/`, `config/`, `prompts/`, `data/sources/`, `evals/`, `docs/`, `scripts/`
- [x] `.gitignore` (eval runs, full library, model weights, secrets, build output)
- [x] GitHub Actions CI: gofmt, go vet, go build, go test on every push and PR
- [x] Repository renamed and the local remote updated

### `internal/config`: the registry
- [x] `config/registry.yaml` with `witnesses`, `models` and `default_model`
- [x] YAML via `go.yaml.in/yaml/v3` (the maintained fork; `gopkg.in/yaml.v3` is archived)
- [x] `Load(path)`: decode, set witness and model IDs, read prompts relative to the config file, hash prompt versions
- [x] Custom `Date` and `Duration` types with `UnmarshalYAML`
- [x] `validate()`: handoff targets exist, no self-handoff
- [x] `validateModels()`: default model exists, known provider, URL required for openai-compatible, `max_tokens > 0`
- [x] Tests: `TestLoad`, table-driven `TestValidate` and `TestValidateModels`

### `internal/llm`: the client
- [x] `Message`, `Reply` (content, finish reason, tokens, latency) and the `ChatModel` interface
- [x] `OpenAIClient` for OpenAI-compatible servers (mlx_lm.server, Ollama, LM Studio)
- [x] `Extra` options merged at the top level of the request (for example `chat_template_kwargs`)
- [x] `model` omitted from the request when empty, so the local server uses its own model
- [x] Clear errors: non-200 status with the server's message, `content: null` (thinking mode), no choices
- [x] `New(model)` picks the implementation by provider
- [x] Tests with `httptest`: request body, reply decoding, error cases, omitted model

### First end-to-end run (`cmd/temwen-eval`, Slice A)
- [x] Loads the registry, picks `w1` and the default model, sends one question, prints the answer and stats
- [x] Witness 1 prompt: era boundary, sources-only facts, no self-introduction, spoken style, Kreyòl terms, example answer, `SOURCES:` and `HANDOFF:` lines
- [x] "No sources, no facts" rule plus an explicit `SOURCES: (none provided)` block

### Evals data
- [x] `evals/cases.jsonl` (`w1-0001` to `w1-0005`) and `evals/reviews.jsonl`
- [x] Correction log design: cases (the test) vs reviews (what happened) vs shared Kreyòl rules

### Docs
- [x] Source library by era, rights strategy, the Konbit design (project doc: `source-library-by-era.md`)

---

## Next: the eval runner

- [ ] **Slice B: load cases.** `internal/evals`: `Case` and `Expect` structs, `LoadCases` for JSONL (skip blank lines, errors with line numbers, larger scanner buffer). `main.go` loops over the `w1` cases.
  - Settle one field: use `no_numbers: true` everywhere (update `w1-0003`).
  - Until Slice C, cases with `source_ids` are sent without their sources, so their results are placeholders.
- [ ] **Slice C: sources.** Convert `data/sources/sources-w1.xml` to JSONL. Build the user message from each case: `SOURCES: (none provided)` when a case has no `source_ids`, otherwise the source texts in `<source id="...">` blocks.
- [ ] **Slice D: parse and check.** Split answers into spoken text and the `SOURCES:` and `HANDOFF:` lines. Checks:
  - required facts, banned phrases, no numbers when no sources
  - citations: missing, over-listed, and **fabricated** (cited but not provided)
  - handoff, spoken length, no markdown, `finish_reason == "stop"`
  - shared Kreyòl rules from `evals/kreyol-rules.jsonl`, applied to every Kreyòl answer
- [ ] **Slice E: record results.** Write each run to `evals/runs/` (JSONL with prompt version and model), print a pass/fail summary.
- [ ] Later: an LLM judge (Haiku or Sonnet) for claims a substring can't judge, such as "did it claim Toussaint created the republic?"
- [ ] Later: run each case several times, since answers vary between runs.

---

## After the eval runner

- [ ] Witness 2 prompt and its sources (Phase 1 is Witnesses 1 and 2)
- [ ] Anthropic client (`provider: anthropic`, Haiku 5.5) for comparison runs; API key read from an environment variable at client creation
- [ ] Source library: Postgres with pgvector in Docker Compose; `documents`, `chunks`, `entities` and `entity_aliases` tables; ingestion of public-domain sources; retrieval filtered by era
- [ ] Orchestrator and handoffs: a real `invite_witness` tool call, shared transcript, handoff limits, citation checking in code (drop IDs that weren't provided)
- [ ] Voice: speech-to-text (Whisper) and Kreyòl text-to-speech
- [ ] Phase 2: Witnesses 3 and 4. Phase 3: the Konbit.

---

## Open findings

- **Fabricated citations:** with no sources, Qwen cited `w1-001` / `w1-002` / `w1-003`. Never trust a model's citations without checking them in code.
- **Answering from memory:** after saying its records don't cover a question, the witness sometimes adds a fact anyway ("men mwen konnen…"). The prompt now says to stop there; the eval's no-numbers check catches it.
- **Repetition loops:** Qwen 9B can loop on a phrase until `max_tokens`. Try `repetition_penalty: 1.05–1.2` in the model's `extra`. Quoting a banned phrase in the prompt may prime it.
- **Prompt example:** the example in `witness-1.md` uses the same question as `w1-0001`, so that case measures copying more than grounding. Change the example's question.
- **Kreyòl quality:** recurring phrasing issues (for example `kòmanse pou l`, `sou Plèn Dinò` → `nan Plèn Dinò`). Rules must be specific phrases, not grammar generalizations ("sou Dèlma" is correct).
- **Performance:** a long-running `mlx_lm.server` slowed to about 4 tokens/s after heavy swapping. A restart brought a witness turn to about 3–7 s. When Qwen gets slow, check memory pressure and restart the server first.

---

## Key decisions

- Go as the main language; Python only for ML sidecars if needed
- A curated source library per era is the foundation; web search only for the modern witness and the Konbit
- Local Qwen (MLX) for development experiments; Haiku 5.5 via the plan's monthly API credits for comparisons
- Registry as YAML (edit without recompiling), validated at load time
- Prompt versions are content hashes, computed automatically
- Witnesses are composite characters, never real historical figures
- Code under Apache 2.0 or AGPL (to decide); content and sources under separate terms
