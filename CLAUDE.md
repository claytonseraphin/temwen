# CLAUDE.md — Temwen

Temwen ("witness" in Haitian Kreyòl) is a voice-first, multi-agent harness in Go. AI witnesses, one per era of Haitian history, answer questions **only from curated sources** and hand off to each other across eras. The goal: explain how Haiti got where it is today, truthfully.

Current phase: **Phase 1 — Witnesses 1 and 2, text only.** Voice, retrieval (Postgres + pgvector) and the orchestrator come later. See `docs/` for the design and status.

---

## How to work in this repo

- **Explain before writing non-trivial code.** Describe the design (types, functions, where they live, why) before implementing. The owner is learning Go through this project; keep explanations concrete.
- **Small, focused changes.** One feature or fix per change, with its tests. Don't refactor unrelated code in the same change.
- **Before saying a task is done**, run: `gofmt -l .` (must print nothing), `go vet ./...`, `go build ./...`, `go test ./...`. CI runs the same checks.
- **Never loosen a check or validation rule to make a test pass.** If a rule is tightened and old test data breaks, update the test data.
- **Never edit `evals/cases-*.jsonl` expectations, `evals/reviews.jsonl`, `data/glossary.jsonl` or `evals/kreyol-rules.jsonl` without asking.** These encode the owner's historical and linguistic judgment.
- **Kreyòl quality is judged by the owner, a native speaker.** Don't "correct" Kreyòl phrasing on your own; flag what looks off and ask.
- **Before blaming a model for an answer, print exactly what it received** (the rendered system prompt and user message). Truncated or wrong inputs have caused "model failures" before.

---

## Commands

```bash
go test ./...                                  # all tests
go test ./internal/evals/ -run TestCheck -v    # one package / one test (use -count=1 to bypass cache)
go run ./cmd/temwen-eval                       # run w1's eval cases (from the repo root)
go run ./cmd/temwen-eval -witness w2           # run another witness: evals/cases-w2.jsonl, data/sources/sources-<shelf>.jsonl
go run ./cmd/temwen-eval -model claude-haiku-think   # run with another registry model instead of default_model
go run ./cmd/temwen-eval -print-prompt         # show exactly what the model receives as its system prompt (no API key, no model call)
go run ./cmd/temwen-eval -calibrate-judge -judge-repeat 3   # grade evals/judge-calibration.jsonl (every witness; -witness wN for one)
gofmt -w .                                     # format
```

Local Qwen server (only when testing the `qwen-local` model):
```bash
mlx_lm.server --model ~/Documents/models/Qwen3.5-9B-MLX-4bit --port 8080
```
The Anthropic model needs `ANTHROPIC_API_KEY` exported in the shell. Never print or commit it.

---

## Layout

```
cmd/temwen-eval/       eval runner (package main): load → loop over cases → chat → parse → check → report; -witness picks the witness (default w1)
internal/config/       registry loader (registry.yaml → Registry: witnesses, models, glossary)
internal/glossary/     glossary Entry, Load, ForWitness, Render (Kreyòl terms rendered into prompts, per witness)
internal/kreyolrules/  Rule, Load, Render, ApplyAutoFix (phrases or regexes to avoid: rendered into prompts, checked, auto-fixed)
internal/llm/          ChatModel interface + OpenAIClient + AnthropicClient, New(model) picks by provider
internal/sources/      Source struct, Load → map[id]Source
internal/witness/      Answer, ParseAnswer (spoken text + SOURCES: + HANDOFF: lines), JoinLines
internal/evals/        Case/Expect, LoadCases, CheckTurn (no case needed) and Check (case checks); months.go = month names, owner-reviewed
config/registry.yaml   witnesses, models, default_model, glossary path
prompts/               witness system prompts (witness-1.md, …), may contain {{glossary}}, {{kreyol_rules}} and {{handoff_lines}}
data/glossary.jsonl    shared Kreyòl glossary
data/sources/          source texts, one JSONL file per witness shelf
evals/                 cases-<witness>.jsonl, reviews.jsonl, kreyol-rules.jsonl, runs/ (gitignored)
docs/                  design docs, status, diagrams
```

Dependencies point one way: `cmd` → `internal/*`; `evals` → `witness`, `kreyolrules`, `sources`; `config` → `glossary`, `kreyolrules`. No package imports `cmd`, and `witness` knows nothing about `evals`.

---

## Architecture

**Startup (once):** `config.Load` decodes `registry.yaml` with a `yaml.Decoder` and `KnownFields(true)`: any key without a matching struct field is an error listing its line (including `id` and `prompt_version`, which are set in code), except under a model's free-form `extra`. It then sets each witness/model `ID` from its map key, resolves prompt, glossary and Kreyòl rules paths **relative to the registry file**, loads the glossary (checking its `witnesses` IDs against the registry) and the rules once, renders the glossary **per witness** (shared entries + that witness's, `glossary.ForWitness`), replaces `{{glossary}}`, `{{kreyol_rules}}` and `{{handoff_lines}}` (that witness's registry handoff lines, earlier side then later, ht/fr/en: `config.RenderHandoffLines`) in each witness prompt and in the judge prompt rendered for that witness (`Witness.JudgePromptText`/`JudgePromptVersion`, so the judge sees the glossary and handoff lines of the witness it grades) (error if a placeholder is used with no file configured, or `{{handoff_lines}}` for a witness with no handoff), then computes `PromptVersion` as `<prompt file name>@<first 12 hash characters>` (e.g. `witness-1@cc2fd71b9ef0`), hashing the **rendered** prompt. Then `validate` (handoffs: keyed by target, `direction` earlier/later with one per side, `era` and ht/fr/en `lines` required, no self-handoff, a target with no witness yet allowed; `default_max_words` > 0 when set) and `validateModels`.

**Witness `default_max_words`** (optional int in `registry.yaml`): the witness's `spoken_length` limit when a case sets no `max_words`. A `*int`, so an explicit `0` is a load error, not "unset"; `Witness.MaxWords()` returns 0 when unset.

**Era dates:** a witness's `era.end` is exclusive: the era covers dates from `start` up to, but not including, `end`, so one era's `end` can equal the next era's `start`.

**Per case:** `userMessage(case, sources)` builds the user message: `LANGUAGE: <case lang>` + sources (`SOURCES: (none provided)` or one `<source id=…>` block per `source_ids` entry, in order; unknown IDs are errors) + `QUESTION:`. Messages are `[system: witness.PromptText, user: userMessage]`, built fresh per case. `client.Chat` → `witness.ParseAnswer(reply.Content)` → `evals.Check(case, answer, reply.FinishReason, reg.Rules, sources)` → `autofix` → report. Checks judge the raw answer, never the fixed one. `autofix` joins lines into one paragraph (every language, logged as `line breaks→paragraph`), then applies the `auto_fix` Kreyòl rules (`ht` only); the result is saved as `spoken_fixed` and `autofix_applied`.

**Checks are two layers:**
- `CheckTurn(question, answer, providedSourceIDs, finishReason, limit)` — needs no case; reusable as live guardrails later: `finished`, `has_sources_line`, `citations_fabricated` (cited but not provided), `no_numbers` (when no sources were sent; numbers repeated from the question are allowed), `spoken_length` (≤ `limit.Max`; `limit` is a `WordLimit{Max, From}`, zero value = built-in 90; the detail names the limit and its origin, e.g. `134 words (max 110, witness default)`), `no_markdown`, `no_line_breaks` (spoken text is one paragraph).
- `Check(case, answer, finishReason, witnessMaxWords, rules, sources)` = `CheckTurn` (limit from `ResolveWordLimit`: case `max_words` → witness `default_max_words` → built-in 90; 0 = not set) + `kreyol_rules` (`ht` cases only: no `avoid` phrase or `avoid_regex` match in the spoken text, lines joined first; matches of `kind: spelling` rules are only warnings: reported as `! spelling: …` and counted apart, they never fail the case), `language` (marker-word count vs. the case's `lang`; ties and answers under 5 words pass), `dates_supported` (skipped without sources: a month directly followed by a 4-digit year must match a month+year pair in the provided sources; a month alone must appear in them with any year. Source pairs come from `YYYY-MM-DD` dates, from the year directly after a month in the text ("April 1803"), or else from the year opening its chronology entry, `<year>:` or `<year>s:` ("1802: … arrested in June" = June 1802). It checks that the date exists, not that it goes with the right event), `includes:*`, `excludes:*` (whole words or phrases, case-insensitive), `citations_overlisted` (provided but neither expected nor allowed), `citations_missing`, `handoff`.
- Base checks on what was **provided** (ground truth), never only on what the model **cited** (a claim).

---

## Models (`config/registry.yaml`)

- `openai-compatible` (mlx_lm.server, Ollama, LM Studio): requires `url`. `model` may be empty — then it is omitted and the server uses its loaded model.
- `anthropic`: requires `model` and `api_key_env` (the **name** of the env var); `url` defaults to the Messages API. The key is read in `NewAnthropicClient`, not at load time. System messages go in the top-level `system` field as one text block with `cache_control: ephemeral` (prompt caching; `cache: false` on the model turns it off; nothing variable may go in the system prompt, or the cache never hits); cache tokens are saved as `cache_write_tokens`/`cache_read_tokens`; only `text` content blocks are read; `end_turn`/`stop_sequence` → `stop`, `max_tokens` → `length`.
- `extra` is merged into the request body as-is for model-specific options.
- **Thinking stays disabled for witness turns by default**: it counts toward `max_tokens` and can leave no room for the answer:
  - Qwen: `extra: {chat_template_kwargs: {enable_thinking: false}}`
  - Haiku 5.5: `extra: {thinking: {type: disabled}}`, and **no `temperature`** (rejected for this model).
- `claude-haiku-think` (adaptive thinking) is an experiment for person questions, not the default; see its runs in `evals/runs/`. Haiku 5.5 rejects `budget_tokens`: use `extra: {thinking: {type: adaptive}, output_config: {effort: low}}`.
- Haiku 5.5 is the main development model. Qwen 9B stays in the evals as a future fine-tuning target; its Kreyòl and speed limits are model limits.

---

## Data formats

All data files are **JSONL: one complete JSON object per line**, no trailing commas, no multi-line records. Loaders skip blank lines, report errors as `<path> line <n>: …`, require key fields and reject duplicate IDs.

- `evals/cases-<witness>.jsonl` — the test, one file per witness (every case's `witness` must match): `case_id`, `witness`, `lang` (`ht`, `fr` or `en`), `question`, `source_ids`, `reference_answers` (owner-written ideal answers), `expect` {`must_include`, `must_not_include`, `no_numbers`, `expected_sources`, `allowed_sources`, `should_handoff`, `max_words` (optional, overrides the witness's `default_max_words` and the built-in 90-word `spoken_length` limit; must not be negative)}.
- `evals/reviews.jsonl` — what happened: `case_id`, `reviewed_at`, `model`, `prompt_version`, `model_answer`, `corrected_answer`, `issues` (tags), `notes`. Append-only.
- `evals/kreyol-rules.jsonl` — exactly one of `avoid` (a specific phrase) or `avoid_regex` (Go regexp, matched ignoring case, whole words only); `prefer` (list, best first), `auto_fix` (optional: replace with `prefer[0]`), `kind` (optional: `spelling` only warns, `word` and `grammar` fail the check; default `grammar`), `note`. Regex rules also require `display`, the line shown in the prompt instead of the regex, and `prefer[0]` may use groups (`an $1`; write `${1}` before a letter or digit). In JSON, double the backslashes: `"\\bnan (1[0-9]{3})\\b"`. Rules are narrow phrases, never grammar generalizations ("sou Dèlma" is correct Kreyòl).
- `internal/evals/months.go` — month names (Kreyòl, French, English, known misspellings) for `dates_supported`. Don't add variants without asking the owner. Names that are also common words (`me`, `mas`, `out`, `may`, `march`) count only right before a 4-digit year or right after "mwa".
- `data/glossary.jsonl` — `kreyol`, `french`, `english` (optional), `type` (person/place/term), `aliases`, `witnesses` (optional list of registry witness IDs: the entry is rendered only for them; missing or empty = shared by every witness). Every ID must be a registry witness (planned ones like w3 are an error until registered). The same `kreyol` may repeat only in entries whose witness sets don't overlap (a shared entry overlaps with all), e.g. "Okap" = Cap-Français for `["w1"]`, Cap-Haïtien for `["w2"]`.
- `data/sources/*.jsonl` — `id`, `shelf`, `title`, `date`, `type` (primary/scholarship/notes), `lang`, `rights` (list, e.g. `pd-us`, `pd-fr`, `notes`), `text` (**full text, never abbreviated with `...`**).

Issue tags in use: `kreyol_phrasing`, `kreyol_grammar`, `citation_fabricated`, `citation_overlist`, `citation_missing`, `answered_without_sources`, `overstated_source`, `unsupported_claim`, `missing_fact`, `banned_content`, `too_long`, `format`, `missed_handoff`, `guessed`.

---

## History and truthfulness rules

- Witnesses are **composite characters**, never real historical figures, and must never claim to have personally met or known anyone.
- Facts come only from the sources in each message. No facts from model memory; if sources don't cover a question, the witness says so ("Mwen pa ka di w, paske dokiman mwen yo pa kouvri sa.") and stops.
- Watch for **overstated sources**: e.g. the 1793 Camp Turel proclamation calls people to fight for liberty; it did not declare freedom (Sonthonax's emancipation proclamation is a different document of the same date).
- Disputed evidence (e.g. Bois Caïman) must be presented as disputed.
- Prompt examples use `ex-` source IDs and are marked "format only" — their facts must never leak into answers.

---

## Go conventions used here

- Errors: short, lowercase, wrapped with `%w` and context (`fmt.Errorf("read prompt %s: %w", path, err)`). Only `main` logs and exits.
- No package-level mutable state; functions build and return their own values (e.g. a local `add` closure in checks).
- Comma-ok for map lookups that may miss; maps as sets (`map[string]bool`).
- Optional config values that can legitimately be zero use pointers (e.g. `Temperature *float64`).
- Tests: table-driven with `t.Run`; `t.TempDir()` for files; `httptest.NewServer` for HTTP clients; `t.Setenv` for env vars; check error **substrings** to confirm the right failure; compare unordered results after sorting.
- Keep pure functions pure (`ParseAnswer`, `Render`, `CheckTurn`): no I/O inside them.

---

## Never

- Commit secrets (`.env`, API keys), model weights, `evals/runs/`, or the full source library (`data/library/`, copyrighted texts).
- Put copyrighted book text into `data/sources/`; use public-domain texts or the owner's own notes, and record `rights` on every source.
- Train or fine-tune on Claude-generated answers without the owner checking Anthropic's terms first.

## Blueprint
- `docs/BLUEPRINT.md` explains every component: the problem that required it, what it does, where it lives, and the decisions behind it.
- Read it before changing a component.
- When you add or change a feature, update the blueprint in the same change: the problem it solves, the goal, how it works, where the code is, and any decision or trade-off (add a row to the decisions log).
- A feature isn't done until the blueprint describes it.