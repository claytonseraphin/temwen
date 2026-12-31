# Temwen Blueprint

_How Temwen works and why each piece exists. Written for anyone joining the project._
_Last updated: 2026-12-22. Progress and next steps live in `docs/STATUS.md`; prompt-writing lessons in `docs/witness-prompt-lessons.md`._

---

## 1. What Temwen is

Temwen ("witness" in Kreyòl) is a voice-first, multi-agent system in Go. Listeners talk with **witnesses**, one per era of Haitian history, to understand how Haiti got where it is today. Each witness answers **only from curated sources** and hands the listener to the next witness when a question leaves its era.

### Principles (they explain most design choices below)
1. **Truth over fluency.** A witness never states a fact that isn't in the sources it was given. A refusal beats an invention.
2. **Composite witnesses.** Each witness is a role, not a real person, and has no personal story. Anything personal would be invented.
3. **Kreyòl first, but the listener's language.** Witnesses answer in Kreyòl, French or English, whichever the listener uses. The project owner, a native speaker, is the judge of Kreyòl quality.
4. **Spoken, not written.** Answers are converted to speech: one paragraph, no formatting, a storyteller's voice, a length a listener can follow.
5. **Code for what code can decide.** Anything a rule can decide for certain (routing by year, fixing a known wrong word, length) is done in code, not left to the model.
6. **Measure everything.** Every change is judged by the eval runner, never by one good-looking answer.

---

## 2. How one answer flows

```
listener question (voice → text, later)
        │
        ▼
 LANGUAGE line (ht / fr / en)  ← from speech-to-text later; from the case in evals
        │
        ▼
 Year router ── year outside the era, none inside? ──► target's handoff line + HANDOFF: <era>   (no model call)
        │ no
        ▼
 Witness prompt (persona, rules, glossary, Kreyòl rules)
 + user message (LANGUAGE, SOURCES, QUESTION)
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
 (evals only) LLM judge ──► advisory verdicts on meaning, language, tone
```

---

## 3. Repository map

| Path | What it holds |
|---|---|
| `cmd/temwen-eval/` | The eval runner (flags, per-case loop, report, summary, calibration); `-witness` picks the witness and its data files |
| `internal/config/` | Registry loading, prompt rendering and versioning, validation |
| `internal/llm/` | Model clients behind the `ChatModel` interface (OpenAI-compatible, Anthropic) |
| `internal/witness/` | `ParseAnswer`, `RouteByYear` |
| `internal/evals/` | Cases, checks, run records, month table, language detection |
| `internal/kreyolrules/` | Kreyòl rules loader, rendering, auto-fix |
| `internal/judge/` | Judge message building, strict parsing, grading, calibration |
| `internal/glossary/`, `internal/sources/`, `internal/jsonl/` | Data loaders (strict JSONL) |
| `config/registry.yaml` | Witnesses, models, judge, paths |
| `prompts/` | `witness-1.md`, `witness-2.md`, `judge.md` |
| `data/glossary.jsonl`, `data/sources/` | Shared glossary; sources per witness shelf |
| `evals/` | `cases-<witness>.jsonl` (`cases-w1.jsonl`, `cases-w2.jsonl`), `kreyol-rules.jsonl`, `reviews.jsonl`, `judge-calibration.jsonl`, `runs/` (gitignored) |
| `CLAUDE.md` | Rules for AI coding assistants working in the repo |

---

## 4. Components: the problem, the solution, where it lives

Each entry: **Problem** (what went wrong or was needed), **Solution**, **Where**, and **Notes** where useful.

### 4.1 Registry
- **Problem:** witnesses, models and paths change often; hard-coding them meant recompiling, and typos failed silently.
- **Solution:** one YAML registry, **strictly decoded** (unknown keys are errors) and validated at load: providers, handoffs, `max_tokens` above any thinking budget, `default_max_words > 0`. Paths are relative to the registry file.
- **Handoffs** are keyed by target witness: `handoff: {w1: {direction: earlier, era: "to-1804", lines: {ht, fr, en}}, w3: {direction: later, era: "1915-1986", lines: …}}`. Validation: no handoff to itself; `direction` is `earlier` or `later`, at most one target per side; `era` and all three lines required; the witness's era has a start (for `earlier`) or an end (for `later`) to route from; when the target witness exists, its era lies wholly on that side. A target with no witness yet (w3 while w2 is built) is allowed, so the handoff is already right and tested before the next witness exists; the orchestrator will later say it isn't available yet.
- **Where:** `config/registry.yaml`, `internal/config/witnesses.go`.

### 4.2 Prompt rendering and versioning
- **Problem:** the glossary and Kreyòl rules must reach the model, and every run must record exactly which prompt produced it.
- **Solution:** placeholders `{{glossary}}`, `{{kreyol_rules}}` and `{{handoff_lines}}` are rendered at load, once per witness (each witness has its own glossary, §4.5); the judge prompt is rendered once per witness too, so the judge grading a witness sees that witness's glossary. `{{handoff_lines}}` lists the witness's handoff lines from the registry (earlier side, then later, each with its era, target and ht/fr/en line; `config.RenderHandoffLines`), so the judge can accept a handoff line word for word: w1 has only a later line, w2 an earlier and a later one. Using it for a witness with no handoff is a load error. The **version is a hash of the rendered prompt** (`witness-1@…`, `judge@…`), so a glossary or rule change gives a new version, and a glossary entry tied to one witness changes only that witness's version and its judge version. `-print-prompt` (with `-witness`, and `-judge` for the judge prompt) shows exactly what the model receives.
- **Where:** `internal/config` (`renderPrompt`, `loadPrompt`).

### 4.3 The witness prompt
- **Problem:** early answers invented places ("Plèn Dinò", "toupre Okap"), claimed personal encounters ("Mwen menm mwen te konnen l"), flip-flopped between refusing and handing off, and read like lists.
- **Solution:** a fixed structure, one rule per behavior, in this order: Language → Who you are (role only, no personal story) → Other witnesses (era check and handoff) → What you know (sources only, refusal) → How you answer (person rule) → How you speak (storyteller voice, one paragraph, length) → Citations.
- **Notes:** the full list of lessons (persona bleed, example bleed, duplicates, "exactly as written", priming by quoted phrases) is in `docs/witness-prompt-lessons.md`. Read it before writing a new witness prompt.

### 4.4 Sources
- **Problem:** truncated sources (ending in `...`) made the model "ignore" facts it never received; prose sources led models to skip dated events (1794 was dropped again and again).
- **Solution:** sources are stored whole, one JSON object per line with `id`, `shelf`, `title`, `date`, `type` (primary, scholarship, notes, literature, image), `lang`, `rights`, optional `perspective`, `text`. `sources.Block` renders each one as the `<source>` block that both the witness and the judge read, with a `perspective="…"` attribute only when it is set. Project notes are written as a **dated chronology** ("1791: … 1794: …"), which made timelines far more complete.
- **Notes:** a fact is only sayable if a source says it. When a true fact is missing (the British, the appointed assembly), it is added to the source, with its basis, not tolerated from the model's memory.
- **Where:** `data/sources/sources-<shelf>.jsonl` (one file per witness shelf: `sources-w1.jsonl`, `sources-w2.jsonl`), `internal/sources`.

### 4.5 Glossary
- **Problem:** models copied French spellings from sources (Bréda, Repiblik Fransè) or invented forms.
- **Solution:** one shared glossary of Kreyòl forms with French and English equivalents, rendered into every prompt. Fields are single strings in base form; wrong spellings never go in `aliases` (that would mark them as accepted).
- **Tied to witnesses:** some names change with the era while their Kreyòl form stays the same: "Okap" is Cap-Français in the colony (w1) but Cap-Haïtien after independence (w2 and after), so one shared entry can't be right for every witness. An entry may set `witnesses` (e.g. `["w1"]`): it is then rendered only for those witnesses. Without it, the entry is shared by every witness. `{{glossary}}` is rendered per witness: the shared entries plus that witness's own, in file order (`glossary.ForWitness`).
- **Validation at load:** every ID in `witnesses` must be a witness in the registry (a planned witness such as w3 is an error until it has a registry entry). The same Kreyòl form may appear in several entries only if their witness sets don't overlap; a shared entry overlaps with every witness. Errors name the line, and for a duplicate the earlier line it clashes with.
- **Notes:** any place name in the glossary is used by the model, so only entries the sources need belong there (Plèn Dinò and Okap were removed for that reason). Filtering by witness is the first step toward rendering only the entries relevant to the sources retrieved for a question.
- **Where:** `data/glossary.jsonl`, `internal/glossary` (`Load`, `ForWitness`, `Render`), rendered in `config.Load`.

### 4.6 The LANGUAGE line
- **Problem:** the model guessed the answer language and often answered a French question in Kreyòl.
- **Solution:** the harness decides: `LANGUAGE: ht|fr|en` is the first line of the user message (from the case in evals, from speech-to-text in production). Fixed sentences (refusal, handoff) exist in all three languages. A `language` check verifies the answer by marker words.

### 4.7 Year router
- **Problem:** the out-of-era question about the 1825 debt flipped between a handoff and a refusal for days, whatever the prompt said.
- **Solution:** before calling the model, `RouteByYear` looks at the years in the question. A year before the era's start year goes to the `earlier` handoff, a year at or after its end year to the `later` one (end exclusive by year: w2's end of 1915-07-28 routes 1915). The harness then returns that target's line and `HANDOFF: <era>` itself: zero tokens, zero latency, always right. The prompt's handoff stays as the fallback for questions without a year.
- **A year inside the era wins:** a question naming any in-era year is never routed, even if it also names another era's year ("ant 1791 ak 1825"). Otherwise w1 would send it to w2 and w2 back to w1. Without an in-era year, the first year that has a handoff on its side picks the target.
- **Notes:** any 4-digit number counts as a year ("2000 sòlda" would be routed). The real orchestrator will route on meaning; this is the first piece of it.
- **Where:** `internal/witness/route.go`, `cmd/temwen-eval/route.go`.

### 4.8 Refusal vs. handoff
- **Rule:** an in-era question the sources don't cover gets the fixed refusal sentence; an out-of-era question gets the handoff line. Never both. The listener learns either "there is a gap in the record" or "ask the next witness".
- **Why it matters:** a refusal for an out-of-era question tells the listener nobody can answer, when the next witness could.

### 4.9 Model clients and thinking
- **Problem:** thinking modes returned empty answers (`content: null`) or used up `max_tokens`; Haiku 5.5 rejects `temperature` and `budget_tokens`.
- **Solution:** provider-specific options go in `extra` and are passed through; `temperature` is sent only when set; thinking blocks never leak into the answer (tested). `claude-haiku-think` uses adaptive thinking at low effort with `max_tokens: 4000`.
- **Why thinking:** plain Haiku dropped dates from timelines about half the time through every prompt and source rewrite; with thinking, timelines were complete and Kreyòl rules were followed.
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
| `dates_supported` | a month and year the sources don't give ("jwiyè 1802" when the source says June) |

- **Where:** `internal/evals/checks.go` and neighbors.
- **Notes:** banned phrases must be narrow and whole-word ("van" once matched "vanjans"). Checks catch wording, not meaning: that is the judge's job.

### 4.12 Kreyòl rules and auto-fix
- **Problem:** the same Kreyòl errors kept coming back ("te abolisyon", "rèyen", "nan 1801", "li te arete") even when the rule was in the prompt.
- **Solution:** `evals/kreyol-rules.jsonl`. Each rule has `avoid` (literal) or `avoid_regex` (one rule for a whole family, like "nan + year"), `prefer`, a `display` line for regex rules, a `kind` and an optional `auto_fix`.
  - Rules are **rendered into the prompt** (prevention) and **checked** (detection).
  - **`kind`:** `spelling` (sounds the same, e.g. Bréda → Breda: warning only, since listeners hear no difference), `word` or `grammar` (fail).
  - **`auto_fix`:** safe replacements are applied **after** the checks, so the listener hears the right form while the evals still measure the model. A rule is safe only if the replacement is right in every sentence the phrase can appear in. Never auto-fix when the fix depends on context ("li te arete") or could change a fact ("jwiyè" means July; turning it into June would hide a wrong date).
- **Notes:** a rule that names a place primes the model to use it; a quoted banned phrase in the prompt primes it too.
- **Where:** `internal/kreyolrules/`, `evals/kreyol-rules.jsonl`.

### 4.13 Length
- **Problem:** a fixed 90-word limit cut real life stories short; a storyteller needs room.
- **Solution:** prompt targets below check limits (about 90 / 110 checked; about 120 / 140–160 for a life story). The limit resolves case `max_words` → witness `default_max_words` → built-in 90, and the failure detail names which one applied.
- **Notes:** `max_tokens` is a safety ceiling, not a length control.

### 4.14 Cases, reviews, run files
- **Cases** (`evals/cases-<witness>.jsonl`, one file per witness): question, `lang`, `question_type` (`person` or empty), `source_ids`, `reference_answers`, and `expect` (required/banned phrases, expected/allowed sources, `max_words`, `should_handoff`, `no_numbers`). Strictly decoded: a misplaced field is an error with its line number.
- **Reviews** (`evals/reviews.jsonl`): the owner's corrections of real answers (`model_answer`, `corrected_answer`, `issues`, `notes`). They are never sent to the model. They feed rules, the glossary, the prompt, judge calibration and, later, fine-tuning.
- **Run files** (`evals/runs/`, gitignored): every case of every run with raw and fixed answers, checks, judge verdicts, prompt version and git commit. **Commit before every paid run** so the commit identifies the exact code, prompt and data.
- **`-witness ID`** (default `w1`): picks the witness from the registry, its prompt, its cases from `evals/cases-<id>.jsonl` and its sources from `data/sources/sources-<source_shelf>.jsonl`. Every case in the file must name that witness. `-print-prompt` uses the selected witness too; with `-calibrate-judge`, `-witness` only narrows the run to that witness's items (without it, every item runs, each with its own witness).
- **`-runs N`:** repeats the set and reports pass rates per case, because one run proves little.

### 4.15 The LLM judge
- **Why it was needed:** the checks only see wording. Gemma reversed the 1801 constitution ("everyone born enslaved" instead of "born free") in every run and passed every check. Two models looked equal on the checks while differing a lot in meaning.
- **What it does:** with `-judge`, a second, stronger model (Opus 5.5) grades each answer on **faithfulness**, **unsupported** content, **completeness** (person questions only), **language** (by the owner's glossary and rules) and **tone**. Each verdict has a reason quoting the answer.
- **Design choices:**
  - **Advisory:** it never changes PASS/FAIL or the exit code; the owner has the last word.
  - **Judges from the sources only;** reference answers show acceptable wording but are not sources of facts.
  - **Owner decisions are in its prompt:** "dwe" keeps a law's force; what a person did not do is not a required stage.
  - **Generic examples only,** so it isn't taught the calibration answers.
- **Calibration:** `evals/judge-calibration.jsonl` holds full answers with owner-approved labels: known errors plus **counterweights** (the same answers corrected), so a judge that failed everything couldn't look accurate. `-calibrate-judge -judge-repeat 3` must agree on every label, 3 out of 3, before the judge is trusted. First result: 60/60. Re-run it whenever `judge.md`, the glossary or the rules change, and add items for each new witness.
- **Per-witness calibration:** every item names its `witness` (required; a missing or unknown one is a load error naming the item). The judge prompt differs per witness (glossary, rules), so an item is graded with the prompt rendered for its own witness, and its case and sources come from that witness's files; before this field, every item was graded as w1. One judge client is shared, with one judge per witness, so items of the same witness share one prompt (and one prompt cache). Each call's line shows the witness (`cal-016  w2-0003  w2  run 1/3 …`), each record saves it, and the summary adds `agreement by witness:` (labeled verdicts agreed, and calls where every label agreed). The run file is named after the judge prompt version when one witness runs, and after the judge prompt file (`judge`) when several do; each record keeps its own `prompt_version`. `-witness wN` runs only that witness's items.
- **How its flags are used:**

| Judge flags | Where it goes |
|---|---|
| The same wrong word or phrase, again and again | A Kreyòl rule (auto-fix if safe) |
| A name or term spelled differently each time | The glossary |
| A behavior across many answers (meta-talk, adding interpretation, mixing sources) | The prompt |
| One-off meaning or wording errors | Owner's review, with the correction |

- **Where:** `internal/judge/` (`calibration.go`: items, loading), `prompts/judge.md`, `cmd/temwen-eval/calibrate.go` (per-witness judges, inputs, tally).

### 4.16 Prompt caching (Anthropic)
- **Problem:** the system prompt (persona, rules, rendered glossary and Kreyòl rules) is the same on every call of a run, yet it was paid in full on every witness and judge call.
- **Solution:** the Anthropic client sends the system prompt as one text block with `cache_control: {type: ephemeral}`. The first call writes it to the cache (1.25× input price); every later call within 5 minutes reads it (about 0.1× on Haiku 5.5, 0.05× on Opus 5.5), and each hit refreshes the 5 minutes, so a full run and `-runs 3` stay cached. Only the user message (LANGUAGE, sources, question) is paid in full. The witness and the judge share the client, so both are cached, each in its own cache (caches are per model).
- **Visible:** `cache_write_tokens` and `cache_read_tokens` are saved in the run file next to the token counts, for the witness and for the judge (`input_tokens` is then only the uncached part). A case's line shows `cache write N` or `cache read N`, and each run ends with `witness cache: 1 write (… tokens), 8 reads (… tokens)` and, with `-judge`, a `judge cache:` line.
- **Off switch:** `cache: false` on a model in the registry; on by default for `anthropic`, and a load error on other providers. The OpenAI-compatible client (Ollama, mlx) is unchanged.
- **Notes:** any glossary, rule or prompt change makes a new prompt and so one new cache write; that is expected. **Zero reads** across a run on a caching model means something in the system block changes between calls (a date, a case ID, sources): only fixed text may go there. Prompts under the model's minimum cacheable length (512 tokens on Haiku 5.5 and Opus 5.5) silently don't cache. Changing the model's thinking or effort settings also starts a new cache.
- **Where:** `internal/llm/anthropic.go` (`requestBody`), `internal/config` (`Model.Cache`), `cmd/temwen-eval/cache.go`.

---

## 5. Model strategy

| Role | Model | Why |
|---|---|---|
| Listeners now | `claude-haiku-think` | complete timelines, follows rules, few meaning errors; ~1 s simple, 5–9 s life stories |
| Judge | `claude-opus-judge` | stronger than the witness, so it doesn't share its mistakes |
| Development, own model later | Gemma 4 12B (Ollama), Qwen 3.5 9B (MLX) | free local runs; fine-tuning base |

**Two tracks:** Temwen runs on Haiku-think now; the owner's corrections (reviews and reference answers) build the dataset to fine-tune a local model later, measured with the same evals. Train on the owner's corrections, not on raw Claude outputs (check Anthropic's terms first).

---

## 6. Workflows

### Improving a witness
1. Commit, then run: `go run ./cmd/temwen-eval -witness w1 -model claude-haiku-think -runs 3 -judge`.
2. Read the failures and the judge flags; read the Kreyòl yourself.
3. Route each problem: rule, glossary, prompt, source, or review (see the judge table).
4. Change one thing at a time where possible; `-print-prompt` before committing.
5. Re-run and compare pass rates, not single answers.

### Adding a witness
1. Gather full public-domain sources; write notes as dated chronologies.
2. Write the prompt from the lessons doc; no persona details, no examples, one rule per behavior.
3. Registry entry with era, `handoff` (one entry per neighboring witness, with `direction`, `era` and `lines`), `default_max_words`; add the new witness to its neighbors' handoffs too.
4. Cases in `evals/cases-<id>.jsonl`, sources in `data/sources/sources-<shelf>.jsonl`: person, document, in-era refusal, out-of-era handoff, each language.
5. Judge calibration items for the new kinds of errors.
6. Review the glossary entries tied to witnesses (witnesses field) and add the new witness to every entry that applies to its era, such as Okap → Cap-Haïtien from w2 on.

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
| Answer in the listener's language, chosen by the harness | the model guessed wrong |
| Faithful to meaning and force, not word for word | a law's guarantee may be rendered with "dwe"; a wish must not become a declaration |
| Handoff for out-of-era questions, refusal for in-era gaps, never both | tells the listener the right thing |
| Code decides what rules can decide (router, auto-fix, limits) | prompts can't guarantee it |
| Spelling-only errors warn | listeners hear no difference |
| Judge is advisory and calibrated against the owner | the owner is the authority; trust is measured |
| Haiku-think for listeners; Gemma/Qwen fine-tuned later | quality now, own model later |
| Era end dates are exclusive | 1 January 1804 belongs to Witness 2 |
| Sources carry an optional `perspective`, rendered into the `<source>` block | the model and the judge must know whose view a source gives (Ardouin's elite view, a satirical novel), to say "accounts differ" and not tell a novel as fact |
| Handoffs keyed by target witness, with an explicit `direction` | one witness hands off both ways; the direction can't be inferred for a target that has no witness (or era) yet |
| A handoff target may have no witness yet | w2 hands off to w3 with `HANDOFF: 1915-1986` now, so the behavior is already right and tested when w3 arrives |
| An in-era year in the question blocks routing | a question spanning two eras would otherwise be passed back and forth between witnesses |
| One case file and one source file per witness, picked by `-witness` | each witness is run and measured on its own; the file names follow from the registry, so adding a witness needs no code change |
| Glossary entries may be tied to witnesses; shared by default | names change with the era ("Okap" is Cap-Français for w1, Cap-Haïtien for w2); a default of shared kept every existing entry and prompt version unchanged |
| The judge prompt is rendered per witness, with a version per witness | the judge must grade by the same glossary the witness was given, or it would flag w2's correct "Cap-Haïtien" against w1's entry |
| The judge's handoff lines come from the registry, through `{{handoff_lines}}` | the judge prompt once hard-coded w1's line, so a correct w2 handoff would fail; the registry is already the one place the lines live (the router speaks them), so the judge can't drift from them |
| Calibration items name their witness; required, no default | an item graded with another witness's prompt and sources measures nothing; a default of w1 would silently mis-grade every w2 item added without the field |
| Cache only the system prompt, on by default for Anthropic models | it is the only part that repeats on every call; the user message changes, so caching it would pay the write premium for nothing |
