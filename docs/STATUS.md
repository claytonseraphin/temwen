# Temwen — Project Status

_Last updated: 2026-12-13_

Temwen ("witness" in Kreyòl) is a voice-first, multi-agent harness in Go. AI witnesses from different eras of Haitian history answer questions from curated sources and hand off to each other across eras.

---

## Where we are

**Phase 1: Witnesses 1 and 2, text only.**
The eval runner works end to end on two models: it loads the registry (with the shared glossary rendered into each prompt), sends each case its own sources, parses the answer, runs the checks and prints PASS/FAIL. Development now uses **Claude Haiku 5.5** as the main model; Qwen stays in the evals as the future fine-tuning target.

---

## Done

### Project setup
- [x] Go module `github.com/claytonseraphin/temwen`; folders `cmd/`, `internal/`, `config/`, `prompts/`, `data/`, `evals/`, `docs/`, `scripts/`
- [x] `.gitignore` (eval runs, full library, model weights, secrets, build output)
- [x] GitHub Actions CI: gofmt, go vet, go build, go test on every push and PR
- [x] Architecture diagrams: `docs/temwen-eval-runner.pdf` (startup and per-case loop)

### `internal/config`: the registry (`config/registry.yaml`)
- [x] Witnesses, models, `default_model`, and a top-level `glossary` path
- [x] `Load`: IDs from map keys, prompts and glossary resolved relative to the registry file, `{{glossary}}` replaced, prompt version hashed **after** the replacement
- [x] Custom `Date` and `Duration` types; error if a prompt uses `{{glossary}}` with no glossary configured
- [x] Validation: handoff targets exist (no self-handoff); default model exists; known provider; `openai-compatible` needs `url`; `anthropic` needs `model` and `api_key_env`; `max_tokens > 0`
- [x] Table-driven tests for every rule

### `internal/glossary`
- [x] `data/glossary.jsonl` (Kreyòl form, French, optional English, type, aliases) — one shared file for all witnesses
- [x] `Load` (required `kreyol`, known `type`, no duplicates) and `Render` (`Okap (Cap-Français), fèt esklav (né esclave / born into slavery), …`)

### `internal/llm`: model clients behind the `ChatModel` interface
- [x] `OpenAIClient` (mlx_lm.server, Ollama, LM Studio): `Extra` merged at top level, `model` omitted when empty, clear errors for non-200, `content: null`, no choices
- [x] `AnthropicClient` (Haiku 5.5): system messages moved to the top-level `system` field, `x-api-key` from the env var named by `api_key_env` (checked at client creation), text read from every `text` block (thinking blocks skipped), `end_turn`→`stop`, `max_tokens`→`length`
- [x] `New(model)` picks the client by provider; tests with `httptest` and `t.Setenv`
- [x] Haiku registry entry: `thinking: {type: disabled}` in `extra`; **no `temperature`** (deprecated for Haiku 5.5)

### `internal/sources`, `internal/witness`, `internal/evals`
- [x] `sources.Load`: `data/sources/sources-w1.jsonl` into a map by ID
- [x] `witness.ParseAnswer`: spoken text, `SOURCES:` citations, `HANDOFF:` line (case-insensitive, handles `\r\n`, trailing commas, `none`)
- [x] `evals.LoadCases` (blank lines, line-numbered errors, required fields, duplicate IDs)
- [x] Two-layer checks: `CheckTurn` (no case needed: finished, sources line, fabricated citations, no numbers when no sources, length, no markdown) and `Check` (adds required/banned phrases, over-listed and missing citations, handoff)
- [x] `allowed_sources` in `expect`: a source that may be cited without counting as over-listed

### Eval runner (`cmd/temwen-eval`)
- [x] Loops over the witness's cases; builds each user message from the case's sources; per-case report: provided / cited / expected, spoken answer, failed checks, PASS/FAIL with tokens and latency

---

## Open decision

- **Answer length vs. turning points.** Covering a person's main turning points (1794, 1802, 1803…) needs ~100+ words, but the spoken-length rule is 2–4 sentences (~80 words, checked at 90). Options: (1) allow longer answers for broad questions; (2) keep answers short — "the two or three most important turning points" — and let the listener ask for more (leaning this way for voice); (3) per-case `max_words` in `expect`. Either way, raise `max_tokens` a bit (Qwen ~350) so long answers finish their `SOURCES:` line and the length check, not truncation, flags them.

---

## Next

- [ ] Fix the `ParseAnswer` panic on a bare `HANDOFF` line (matches the prefix without the colon, then slices past it)
- [ ] Turn on strict registry decoding (`yaml.NewDecoder` + `KnownFields(true)`) and fix what it surfaces (leftover `prompt_version` keys, the `era: { c}` typo in w2)
- [ ] Eval runner: print the summary (`passed / failed / errors`), count FAIL verdicts separately from API errors, exit non-zero when any case fails or errors
- [ ] Witness 1 prompt: make sure it asks for the `HANDOFF:` line when a question is outside its era, so `should_handoff` cases can pass
- [ ] Decide the answer-length question above; update the prompt and case `w1-0001` accordingly
- [ ] Prompt: forbid claiming personal encounters ("Mwen menm mwen te konnen Tousen…"); ask for the main turning points the sources contain
- [ ] `Temperature *float64` in the registry so it's sent only when set (Qwen keeps 0.3; Haiku has none)
- [ ] `sources.Load`: reject texts ending in `...`/`…` or shorter than ~40 characters (truncated sources silently broke earlier runs)
- [ ] Kreyòl rules check: `kreyol-rules.jsonl` loader + check in `CheckTurn`
- [ ] Optional `refusal_with_citations` check (refusal phrase while citing sources)
- [x] Slice E: write each run to `evals/runs/` (JSONL with model, prompt version, all check results)
- [ ] Command-line flags: `-witness`, `-model`, `-case`, `-v`
- [ ] Optional: generic `readJSONL[T]` for cases, sources, glossary and rules
- [ ] Later: LLM judge for claims substrings can't catch (overstated sources, unsupported claims); several runs per case

## After the eval runner

- [ ] Witness 2 prompt and sources (completes Phase 1)
- [ ] Source library: Postgres + pgvector in Docker Compose; ingestion of public-domain sources; retrieval by era; alias table from the glossary
- [ ] Orchestrator and handoffs: `invite_witness` tool call, shared transcript, handoff limits, live `CheckTurn` guardrails (drop fabricated citations, retry cut-offs)
- [ ] Voice: speech-to-text and Kreyòl text-to-speech
- [ ] Phase 2: Witnesses 3 and 4. Phase 3: the Konbit.
- [ ] Track 2: fine-tune Qwen on your own reference and corrected answers (LoRA with `mlx_lm.lora`), measured with the same evals

---

## Findings

- **Truncated sources:** `sources-w1.jsonl` held abbreviated texts ending in `...`, so models "ignored" facts that were never sent. Before blaming the model, print exactly what it received.
- **Haiku 5.5 vs Qwen 9B:** with full sources, Haiku is grounded, fast (~2–3 s), doesn't overstate the 1793 proclamation, and its Kreyòl reads more naturally. Qwen's Kreyòl limits ("nòt esklav", "plitàn", "Toussent") and slowness are model limits, not prompt issues.
- **Thinking eats `max_tokens`:** Qwen (`enable_thinking: false`) and Haiku (`thinking: {type: disabled}`) both returned no answer until thinking was turned off.
- **Fabricated citations and answering from memory:** caught by `citations_fabricated` and `no_numbers`; never trust a model's citations without checking them in code.
- **Overstated sources:** Qwen repeatedly said the 1793 Camp Turel proclamation "declared freedom" (likely mixing in Sonthonax's emancipation of the same date). Needs the LLM judge.
- **Personal-encounter invention:** Haiku once opened with "Mwen menm mwen te konnen Tousen Louvèti" — a claim no source supports.
- **Example bleed:** facts from the prompt's example source (Plèn Dinò) leaked into answers; the example is now marked "format only".
- **Kreyòl corrections so far:** `kòmanse pou l`, `sou Plèn Dinò` → `nan Plèn Dinò`, `dokiman mwen genyen pa` → `dokiman mwen yo pa`, `pa kouvèti` → `pa kouvri`, `naskans/nèt/nòt esklav` → `fèt esklav`, `li te vin konnen kòm` → `yo te vin konnen l sou non`, `Camp Turel` → `kan Tirèl`. Rules must be specific phrases ("sou Dèlma" is correct).
- **Local performance:** when Qwen slows down, check memory pressure (browsers especially) and restart `mlx_lm.server`.

---

## Key decisions

- Go as the main language; Python only for ML sidecars if needed
- A curated source library per era is the foundation; web search only for the modern witness and the Konbit
- **Two tracks:** build Temwen with Haiku 5.5 (API credits); keep Qwen in the evals and grow it into a Kreyòl model by fine-tuning on your own corrections (not on Claude outputs — check Anthropic's terms first)
- Registry as YAML (edit without recompiling), validated at load time; one shared glossary
- Prompt versions are content hashes of the rendered prompt
- Witnesses are composite characters, never real historical figures
- Code under Apache 2.0 or AGPL (to decide); content and sources under separate terms
