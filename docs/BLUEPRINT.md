# Temwen Blueprint

_How Temwen works and why each piece exists. Written for anyone joining the project._
_Last updated: 2026-12-30. Progress and next steps live in `docs/STATUS.md`; prompt-writing lessons in `docs/witness-prompt-lessons.md`._

---

## 1. What Temwen is

Temwen ("witness" in Kreyòl) is a voice-first, multi-agent system in Go. Listeners talk with **witnesses**, one per era of Haitian history, to understand how Haiti got where it is today. Each witness answers **only from curated sources** and hands the listener to the earlier or later witness when a question leaves its era.

### Principles (they explain most design choices below)
1. **Truth over fluency.** A witness never states a fact that isn't in the sources it was given. A refusal beats an invention.
2. **Composite witnesses.** Each witness is a role, not a real person, and has no personal story. Anything personal would be invented.
3. **Kreyòl first, but the listener's language.** Witnesses answer in Kreyòl, French or English, whichever the listener uses. The project owner, a native speaker, is the judge of Kreyòl quality.
4. **Spoken, not written.** Answers are converted to speech: one paragraph, no formatting, a storyteller's voice, a length a listener can follow.
5. **Code for what code can decide.** Anything a rule can decide for certain (routing by year, fixing a known wrong word, length) is done in code, not left to the model.
6. **Measure everything.** Every change is judged by the eval runner, never by one good-looking answer.
7. **Life in the era, not only politics.** Every witness can say what life was like in its era, for every class: work, social classes, daily life, culture, music, art, entertainment. If a witness can only list political events, Temwen misses its purpose.

---

## 2. How one answer flows

```
listener question (voice → text, later)
        │
        ▼
 LANGUAGE line (ht / fr / en)  ← from speech-to-text later; from the case in evals
        │
        ▼
 Year router ── year before era start? ──► earlier witness's handoff line  (no model call)
        │      year at/after era end?  ──► later witness's handoff line    (no model call)
        │      any in-era year wins
        │ no routing
        ▼
 Witness prompt (role, rules, glossary, Kreyòl rules)  ← cached (Anthropic prompt caching)
 + user message (LANGUAGE, SOURCES with perspective, QUESTION)
        │
        ▼
 Model (Haiku-think for listeners; Gemma / Qwen local for development)
        │
        ▼
 ParseAnswer: spoken text · SOURCES: line · HANDOFF: line
        │
        ▼
 Checks (on the raw answer) ──► PASS / FAIL in evals; guardrails later in live use
        │
        ▼
 Auto-fix (safe Kreyòl rules, lines joined) ──► text that is spoken
        │
        ▼
 (evals only) LLM judge, rendered for this witness ──► advisory verdicts
```

---

## 3. Repository map

| Path | What it holds |
|---|---|
| `cmd/temwen-eval/` | The eval runner (flags, per-case loop, report, summary, calibration) |
| `internal/config/` | Registry loading, prompt rendering and versioning, validation |
| `internal/llm/` | Model clients behind the `ChatModel` interface (OpenAI-compatible, Anthropic with prompt caching) |
| `internal/witness/` | `ParseAnswer`, year routing |
| `internal/evals/` | Cases, checks, run records, month table, language detection |
| `internal/kreyolrules/` | Kreyòl rules loader, rendering, auto-fix |
| `internal/judge/` | Judge message building, strict parsing, grading, calibration |
| `internal/glossary/`, `internal/sources/`, `internal/jsonl/` | Data loaders (strict JSONL); `sources.Block` renders sources for witness and judge |
| `config/registry.yaml` | Witnesses, handoffs, models, judge, paths |
| `prompts/` | `witness-1.md`, `witness-2.md`, `judge.md` |
| `data/glossary.jsonl`, `data/sources/` | Shared glossary (entries may be tied to witnesses); sources per witness shelf |
| `evals/` | `cases-w1.jsonl`, `cases-w2.jsonl`, `kreyol-rules.jsonl`, `reviews.jsonl`, `judge-calibration.jsonl`, `runs/` (gitignored) |
| `CLAUDE.md` | Rules for AI coding assistants working in the repo |

---

## 4. Components: the problem, the solution, where it lives

Each entry: **Problem** (what went wrong or was needed), **Solution**, **Where**, and **Notes** where useful.

### 4.1 Registry
- **Problem:** witnesses, models and paths change often; hard-coding them meant recompiling, and typos failed silently.
- **Solution:** one YAML registry, **strictly decoded** (unknown keys are errors) and validated at load: providers, handoff targets and lines, `max_tokens` above any thinking budget, `default_max_words > 0`. Paths are relative to the registry file.
- **Handoffs:** each witness lists its neighbors: `handoff: {<target>: {direction: earlier|later, era, lines: {ht, fr, en}}}`. A target may be a witness not built yet (w2 hands off to w3).
- **Where:** `config/registry.yaml`, `internal/config/witnesses.go`.

### 4.2 Prompt rendering and versioning
- **Problem:** the glossary, Kreyòl rules and handoff lines must reach the model and the judge, and every run must record exactly which prompt produced it.
- **Solution:** placeholders `{{glossary}}`, `{{kreyol_rules}}` and `{{handoff_lines}}` are rendered at load, **per witness**; the **version is a hash of the rendered prompt** (`witness-2@…`, `judge@…`), so a glossary, rule or handoff change gives a new version. Each witness has its own judge version. `-print-prompt` (with `-judge` for the judge) shows exactly what the model receives.
- **Where:** `internal/config` (`renderPrompt`, `loadPrompt`).

### 4.3 The witness prompt
- **Problem:** early answers invented places, claimed personal encounters, flip-flopped between refusing and handing off, padded short sources, and appended the refusal after a partial answer.
- **Solution:** a fixed structure, one rule per behavior, in this order: Language → Who you are (role only, no personal story) → Other witnesses (era check, handoff lines both ways) → What you know (sources only; refusal only when the sources give nothing; perspective named once at the start; literature framed as the work's portrayal) → How you answer (person rule; a separate life and society rule) → How you speak (storyteller voice, one paragraph, length as a limit, no closing summary) → Citations.
- **Notes:** the full list of lessons is in `docs/witness-prompt-lessons.md`. Read it before writing a new witness prompt.

### 4.4 Sources
- **Problem:** truncated sources made the model "ignore" facts; prose sources led models to skip dated events; idioms in source English came back as Kreyòl calques; story-shaped notes gave plot recaps instead of a picture of life.
- **Solution:** sources are stored whole, one JSON object per line with `id`, `shelf`, `title`, `date`, `type`, `lang`, `rights`, optional `perspective`, `text`, rendered as `<source …>` blocks by `sources.Block` for both witness and judge.
  - **Event notes:** a dated chronology ("1791: … 1794: …").
  - **Life notes:** how people lived, grouped by theme, short sentences, about 80–90 words, one perspective tag.
  - **Literature** (`type: literature`): the society the work portrays, not its plot.
  - **All notes:** plain, literal English with no idioms or passives; titles describe the topic only; `perspective` names a person's viewpoint ("colonist (Moreau de Saint-Méry)").
- **Notes:** a fact is only sayable if a source says it. Notes come from the owner's extracts and verified summaries; Claude does not read whole books to write them. The public-domain catalog for w1–w4 is `claude/sources-catalog.jsonl`.
- **Where:** `data/sources/sources-w1.jsonl`, `data/sources/sources-w2.jsonl`, `internal/sources`.

### 4.5 Glossary
- **Problem:** models copied French spellings from sources or invented forms; some names changed between eras (Okap was Cap-Français in the colony, Cap-Haïtien after independence).
- **Solution:** one shared glossary of Kreyòl forms with French and English equivalents, rendered into every prompt. Fields are single strings in base form; wrong spellings never go in `aliases`. An optional `witnesses: ["w1"]` field ties an entry to some witnesses (shared if absent), validated against the registry; the same Kreyòl form may appear only in non-overlapping witness sets.
- **Notes:** historical figures use the Kreyòl forms of Kreyòl history books (Desalin, Kristòf, Petyon, Bwaye, Tousen Louvèti); titles of works stay as published. Any place name in the glossary gets used, so only entries the sources need belong there.
- **Where:** `data/glossary.jsonl`.

### 4.6 The LANGUAGE line
- **Problem:** the model guessed the answer language and often answered a French question in Kreyòl.
- **Solution:** the harness decides: `LANGUAGE: ht|fr|en` is the first line of the user message. Fixed sentences (refusal, handoffs) exist in all three languages. A `language` check verifies the answer by marker words.

### 4.7 Year router
- **Problem:** out-of-era questions flipped between a handoff and a refusal, whatever the prompt said.
- **Solution:** before calling the model, the router looks at the years in the question: a year before the era start goes to the earlier witness, a year at or after the era end to the later witness, and any in-era year means no routing ("in-era year wins"). The harness returns the registry's handoff line and `HANDOFF: <era>` itself: zero tokens, always right. The prompt's handoff stays as the fallback for questions without a year.
- **Notes:** any 4-digit number counts as a year. The real orchestrator will route on meaning; this is the first piece of it.
- **Where:** `internal/witness/route.go`, `cmd/temwen-eval/route.go`.

### 4.8 Refusal vs. handoff
- **Rule:** an in-era question the sources don't cover gets the fixed refusal sentence; an out-of-era question gets the handoff line. Never both, and never the refusal after a partial answer.

### 4.9 Model clients, thinking and caching
- **Problem:** thinking modes returned empty answers or used up `max_tokens`; the system prompt is identical on every call and costly to resend.
- **Solution:** provider options in `extra`; `temperature` only when set; thinking blocks never leak (tested). `claude-haiku-think` uses adaptive thinking at low effort with `max_tokens: 4000`. The Anthropic system prompt is sent as one block with `cache_control: ephemeral`: one cache write, then reads; `cache: false` per model turns it off; runs report cache writes and reads.
- **Where:** `internal/llm/`.

### 4.10 Answer format and parsing
- The model ends every answer with `SOURCES: <ids>` (never spoken) and, for handoffs, `HANDOFF: <era>`. `ParseAnswer` splits spoken text, citations and handoff. Citations are checked in code, never trusted.

### 4.11 Checks
Deterministic checks run on the **raw** answer, so they always measure the model:

| Check | Problem it catches |
|---|---|
| `finished` | answer cut off by `max_tokens` |
| `has_sources_line`, `citations_fabricated`, `citations_overlisted`, `citations_missing` | invented or wrong citations |
| `no_numbers` | numbers stated with no source (numbers in the question allowed) |
| `spoken_length` | answers too long to listen to (limit: case → witness default → 90) |
| `no_markdown`, `no_line_breaks` | text that can't be spoken cleanly |
| `includes:` / `excludes:` | required facts; known wrong phrases (whole-word matching) |
| `handoff` | missing or unwanted `HANDOFF:` line |
| `language` | wrong answer language |
| `kreyol_rules` | known Kreyòl errors (spelling-only rules warn, others fail) |
| `dates_supported` | a month and year the sources don't give |

- **Notes:** checks catch wording, not meaning: that is the judge's job.

### 4.12 Kreyòl rules and auto-fix
- **Problem:** the same Kreyòl errors kept coming back even when the rule was in the prompt.
- **Solution:** `evals/kreyol-rules.jsonl`. Each rule has `avoid` (literal) or `avoid_regex`, `prefer`, a `display` line for regex rules (a full "Write X, not Y" instruction, since the prompt shows only `display`), a `kind` (`spelling` warns; `word`, `grammar` fail) and an optional boolean `auto_fix` (Go regexp replacement, `$1`, `$2` = capture groups). Duplicates are a load error.
  - Rules are **rendered into the prompt** (prevention) and **checked** (detection); auto-fix runs **after** the checks.
  - Auto-fix only when the replacement is right in every sentence the phrase can appear in.
- **Notes:** a recurring calque usually comes from the source English; fix the source first, then the glossary, then a rule.

### 4.13 Length
- **Problem:** a fixed limit cut life stories short; a number written as "usually about 90 words" made the model pad short sources.
- **Solution:** length is written as a limit in the prompt (at most about 90 words; never add meaning to make it longer); life and society answers about 100, never more than 120. The check limit resolves case `max_words` → witness `default_max_words` → built-in 90.
- **Notes:** `max_tokens` is a safety ceiling, not a length control.

### 4.14 Cases, reviews, run files
- **Cases** (`evals/cases-<witness>.jsonl`): `case_id`, `witness`, `lang`, `question`, `question_type` (`person` or empty), `source_ids`, `reference_answers`, and `expect`. Every case names the witness being run; strictly decoded.
- **Reviews** (`evals/reviews.jsonl`): the owner's corrections of real answers. Never sent to the model. They feed rules, the glossary, the prompt, judge calibration and, later, fine-tuning.
- **Run files** (`evals/runs/`, gitignored): every case with raw and fixed answers, checks, judge verdicts, prompt version, cache use and git commit. **Commit before every paid run.**

### 4.15 The LLM judge
- **Why it was needed:** the checks only see wording; two models looked equal on the checks while differing a lot in meaning.
- **What it does:** with `-judge`, Opus 5.5 grades each answer on **faithfulness**, **unsupported** content, **completeness** (person questions only), **language** and **tone**, with a reason quoting the answer. It is rendered **per witness**: its glossary, Kreyòl rules and handoff lines.
- **Design choices:**
  - **Advisory:** it never changes PASS/FAIL or the exit code.
  - **Judges from the sources only;** reference answers show acceptable wording but are not sources of facts.
  - **Every fault needs a named rule:** changing who does or receives something, changing the order of events, literature told as fact, an unattributed perspective. Life answers may group and reorder; naming a perspective once is not meta-talk.
  - **Generic examples only,** so it isn't taught the calibration answers.
- **Calibration:** `evals/judge-calibration.jsonl` holds full answers with owner-approved labels and a required `witness`; known errors plus counterweights. `-calibrate-judge -judge-repeat 3` (optionally `-witness wN`) must agree on every label before the judge is trusted. Current: **93/93** (21 items). Re-run it whenever `judge.md`, the glossary or the rules change, and add items for each new witness and kind of answer.
- **How its flags are used:**

| Judge flags | Where it goes |
|---|---|
| The same wrong word or phrase, again and again | A Kreyòl rule (auto-fix if safe), and the source English |
| A name or term spelled differently each time | The glossary |
| A behavior across many answers (meta-talk, adding interpretation, padding) | The prompt or the source shape |
| One-off meaning or wording errors | Owner's review, with the correction |

- **Where:** `internal/judge/`, `prompts/judge.md`.

---

## 5. Model strategy

| Role | Model | Why |
|---|---|---|
| Listeners now | `claude-haiku-think` | complete timelines, follows rules, few meaning errors |
| Judge | `claude-opus-judge` | stronger than the witness, so it doesn't share its mistakes |
| Development, own model later | Gemma 4 12B (Ollama), Qwen 3.5 9B (MLX) | free local runs; fine-tuning base |

**Two tracks:** Temwen runs on Haiku-think now; the owner's corrections build the dataset to fine-tune a local model later. Train on the owner's corrections, not on raw Claude outputs (check Anthropic's terms first).

---

## 6. Workflows

### Commands
- Checks: `gofmt -l .`, `go vet ./...`, `go build ./...`, `go test ./...`
- Standard runs (commit first): `go run ./cmd/temwen-eval -witness w1 -model claude-haiku-think -runs 3 -judge` (and `-witness w2`)
- See the prompts: `go run ./cmd/temwen-eval -witness w2 -print-prompt` (add `-judge` for the judge prompt)
- Calibrate the judge: `go run ./cmd/temwen-eval -calibrate-judge -judge-repeat 3` (add `-witness wN` for one witness)
- Local models: `OLLAMA_KEEP_ALIVE=-1 OLLAMA_CONTEXT_LENGTH=8192 OLLAMA_FLASH_ATTENTION=1 OLLAMA_KV_CACHE_TYPE=q8_0 ollama serve`

### Improving a witness
1. Commit, then run the standard command for that witness.
2. Read the failures and the judge flags; read the Kreyòl yourself.
3. Route each problem: source, rule, glossary, prompt, or review (see the judge table).
4. Change one thing at a time where possible; `-print-prompt` before committing.
5. Re-run and compare pass rates, not single answers.

### Adding a witness
1. Gather public-domain sources from the catalog; write event notes as dated chronologies and life notes by theme, in plain literal English, with perspective tags.
2. Write the prompt from the lessons doc: no persona details, no examples, one rule per behavior, a person rule and a separate life rule.
3. Registry entry with era, handoffs both ways (direction, era, lines in ht/fr/en), `default_max_words`; add the new witness to its neighbors' handoffs.
4. Glossary: tie entries whose form changes by era to the right witnesses (`witnesses: [...]`).
5. Cases (`evals/cases-wN.jsonl`): person, document, life and society, in-era refusal, routed handoffs both ways, each language.
6. Judge calibration items for the new witness and the new kinds of answers.

### Working with Claude Code
- `CLAUDE.md` holds the rules: explain the plan first, small changes, gofmt/vet/build/test before done, never loosen checks to pass, never edit cases, reviews, glossary, rules or prompts without asking, never run paid evals.
- The owner runs paid evals and approves every label and Kreyòl correction.

---

## 7. Decisions log

| Decision | Why |
|---|---|
| Go as the main language | owner's choice; one static binary; Python only for ML sidecars |
| Curated sources per era, not web search | truthfulness; web search only for the modern witness and the Konbit |
| Composite witnesses with no personal story | personal details were always invented |
| Every witness describes life in its era, for every class | Temwen explains how Haiti got here, not only its politics |
| Answer in the listener's language, chosen by the harness | the model guessed wrong |
| Faithful to meaning and force, not word for word | a law's guarantee may be rendered with "dwe"; a wish must not become a declaration |
| A source's perspective is named once, at the start | listeners know whose view it is; no other talk about the documents |
| Handoffs both ways; refusal for in-era gaps; never both | tells the listener the right thing |
| Code decides what rules can decide (router, auto-fix, limits) | prompts can't guarantee it |
| Spelling-only errors warn | listeners hear no difference |
| Kreyòl names as in Kreyòl history books; place names tied to the era | consistency with how Haitians learn their history |
| No Claude-written reading notes from whole books | cost; notes come from the owner's extracts and verified summaries |
| Prompt caching on the system prompt | the prompt is identical on every call |
| Judge advisory, rendered per witness, calibrated against the owner | the owner is the authority; trust is measured |
| Haiku-think for listeners; Gemma/Qwen fine-tuned later | quality now, own model later |
| Era end dates are exclusive | 1 January 1804 belongs to Witness 2 |
