# Temwen — Project Status

_Last updated: 2026-12-21_

Temwen ("witness" in Kreyòl) is a voice-first, multi-agent harness in Go. AI witnesses from different eras of Haitian history answer questions from curated sources and hand off to each other across eras.

---

## Where we are

**Phase 1: Witness 1 is done (text). Witness 2 is next.**

Witness 1 (Colony and Revolution, to 1 January 1804) passes **92.6%** over 3 runs on `claude-haiku-think` (9 cases, 3 languages). Every refusal, handoff and routed case passes 3/3. The only remaining failures are a long Kreyòl biography (complete and correct, slightly over the word limit) and Kreyòl wording that auto-fix repairs before speech.

**Model choice:**
- **Listeners now: `claude-haiku-think`** (Haiku 5.5, adaptive thinking, effort low). Complete timelines, follows the Kreyòl rules, few meaning errors. About 1 s for refusals and handoffs, 5–9 s for person questions.
- **Development and future own model: Gemma 4 12B** (local, Ollama). Free to run. Same prompt and cases: 81.5% raw, about 92% after auto-fix, but repeated meaning errors the checks miss, and 11–30 s latency on the Mac. It is the fine-tuning base.

| Same prompt and cases | Pass rate | Meaning errors | Latency |
|---|---|---|---|
| `claude-haiku-think` | 92.6% | few | ~1–9 s |
| `claude-haiku` (no thinking) | ~70–83% | drops 1794 about half the time | ~1–3 s |
| `gemma4-12b-local` | 81.5% raw, ~92% after auto-fix | constitution reversed ("fèt esklav"), "Hispanie", "renye" | 11–30 s |

---

## Done

### Project setup
- [x] Go module `github.com/claytonseraphin/temwen`; folders `cmd/`, `internal/`, `config/`, `prompts/`, `data/`, `evals/`, `docs/`, `scripts/`
- [x] `.gitignore`, GitHub Actions CI (gofmt, vet, build, test), `CLAUDE.md` for Claude Code
- [x] Architecture diagrams: `docs/temwen-eval-runner.pdf`

### Registry (`config/registry.yaml`, `internal/config`)
- [x] Strict YAML decoding (`KnownFields`), custom `Date`/`Duration`, prompts and data paths relative to the registry
- [x] Prompt placeholders `{{glossary}}` and `{{kreyol_rules}}`; prompt version = hash of the rendered prompt
- [x] Models: `qwen-local`, `claude-haiku`, `claude-haiku-think` (adaptive thinking; Haiku 5.5 rejects `budget_tokens`), `gemma4-12b-local` (Ollama, `reasoning_effort: none`)
- [x] Validation: providers, handoffs, `max_tokens > thinking budget`, `handoff_era` + `handoff_lines` (ht/fr/en) for witnesses that hand off, `default_max_words > 0`
- [x] Era `end` is exclusive (1 January 1804 belongs to Witness 2)

### Data
- [x] `data/glossary.jsonl` (shared, strict loader); `data/sources/sources-w1.jsonl`: Camp Turel proclamation (1793), 1801 Constitution art. 3, w1-003 career notes written as a **dated chronology**
- [x] `evals/kreyol-rules.jsonl`: literal and regex rules (`avoid_regex`, `display`), `kind` (spelling / word / grammar), `auto_fix`
- [x] `evals/cases.jsonl`: 9 cases (person questions in ht and fr, documents, in-era refusals, out-of-era handoffs, English refusal); per-case `max_words`
- [x] `evals/reviews.jsonl`: owner corrections, the future fine-tuning data

### Model clients (`internal/llm`)
- [x] `OpenAIClient` (mlx, Ollama, LM Studio) and `AnthropicClient`; thinking blocks never leak into the answer (tested); `Temperature` sent only when set

### Harness and checks (`internal/witness`, `internal/evals`, `internal/kreyolrules`, `internal/jsonl`)
- [x] `LANGUAGE:` line in the user message (from `case.lang`; later from speech-to-text)
- [x] **Year router:** a question naming a year at or after the era end gets the handoff line without calling the model
- [x] **Auto-fix** of safe Kreyòl rules after the checks (checks judge the raw answer); spoken text joined into one paragraph
- [x] Checks: finished, sources line, fabricated / over-listed / missing citations, no numbers without sources (numbers in the question allowed), length (case → witness default → 90), no markdown, no line breaks, includes / excludes (whole-word), handoff, `language` (marker words), `kreyol_rules` (spelling only warns), `dates_supported` (month + year must appear in the sources)
- [x] Strict JSONL decoding everywhere (`DisallowUnknownFields`, line numbers)

### Eval runner (`cmd/temwen-eval`)
- [x] Flags: `-model`, `-runs N`, `-print-prompt`; per-case report with auto-fix lines and warnings; per-case pass rates over N runs; run files with git commit/dirty, raw and fixed answers

---

## Next

- [ ] **Close Witness 1:** set `default_model: claude-haiku-think`; decide 160 words for w1-0001; add the latest rules (`kolonn lan`, `nom li`, `revòlt la te kraze` check-only)
- [ ] **LLM judge:** compares each answer with its sources and the reference answer; rubric: faithfulness (same meaning and force, nothing added), completeness, Kreyòl quality, warmth without invention. The checks now can't tell Haiku and Gemma apart on meaning; the judge can.
- [ ] Runner: show raw and after-auto-fix pass rates; print the spoken (fixed) answer next to the raw one
- [ ] `exact_answer` field for refusal cases (catches reworded refusal sentences)
- [ ] `-no-route` flag and a second no-year handoff case (keeps testing the model's own handoffs)
- [ ] Render the handoff lines into the prompt from the registry (one source of truth)
- [ ] Code refusal: when retrieval finds no sources for an in-era question, return the refusal without calling the model
- [x] Prompt caching for the Anthropic client (the system prompt is identical on every call): cached system block, cache tokens in run files and the report
- [ ] Ollama: fix keep-alive (`OLLAMA_KEEP_ALIVE=-1`, larger context) so local runs aren't 10 s per call

## Witness 2 (completes Phase 1)
- [ ] Sources with full public-domain texts: 1805 constitution, 1825 ordinance, Madiou passages, dated-chronology notes
- [ ] Prompt built from the lessons doc (`claude/witness-prompt-lessons.md`); `default_max_words`
- [ ] Cases: the 1825 question answered, refusals, handoff **back** to w1 (routing years before the era start)
- [ ] `handoff_to` both ways (w1 ↔ w2)

## After Phase 1
- [ ] Source library: Postgres + pgvector, ingestion, retrieval by era; render only the glossary entries and rules relevant to the retrieved sources
- [ ] Orchestrator: routing by era and meaning, shared transcript, handoff limits, live guardrails
- [ ] Voice: speech-to-text (gives `LANGUAGE`), Kreyòl text-to-speech, streaming and a short filler line while the model thinks
- [ ] Phase 2: Witnesses 3 and 4. Phase 3: the Konbit.
- [ ] **Track 2, own model:** fine-tune Gemma 4 12B (LoRA, rented GPU) on the owner's corrected answers and references; measure with the same evals against Haiku-think

---

## Findings

- **Persona and examples bleed.** A persona "born on the Northern Plain, near Cap-Français" and an example source about the Northern Plain put "Plèn Dinò" and "toupre Okap" into most Toussaint answers. Removing both fixed it. Any place name in the prompt, glossary or rules gets used.
- **Duplicated rules make the model less consistent.** Four refusal rules and three person rules produced flip-flopping; one rule per behavior, in the right order (era check before refusal), fixed it.
- **Conditional tool branches confuse the model** ("use `invite_witness` if available") — the handoff line went missing until the branch was removed.
- **Code beats prompts for what code can decide:** year routing, auto-fix of known Kreyòl errors, joining lines, length limits.
- **Thinking fixed completeness and rule-following.** Plain Haiku dropped 1794 about half the time through every prompt and source rewrite; Haiku-think kept it and broke almost no Kreyòl rules. Thinking needs room: `max_tokens` 4000, or answers are cut off before `SOURCES:`.
- **Source shape matters.** Rewriting w1-003 as a dated chronology made timelines more complete; the model copies spellings from sources (Bréda), so the glossary gives the Kreyòl form.
- **Checks catch wording, not meaning.** Gemma reversed the 1801 constitution ("born enslaved") in every run and passed every check.
- **Banned phrases must be whole-word and narrow** ("van" matched "vanjans"; "ekri yon konstitisyon" became wrong once the source named the assembly).
- **Spelling-only errors don't matter to a listener;** rules now separate spelling (warn) from word and grammar (fail).
- **Local models:** mlx-lm 0.32.2 garbled Gemma 4 (`<image|>` tokens); Ollama works. Ollama unloads the model between calls unless keep-alive is set.

---

## Key decisions

- Go as the main language; Python only for ML sidecars if needed
- A curated source library per era; web search only for the modern witness and the Konbit
- **Two tracks:** Haiku-think for listeners now; Gemma fine-tuned on the owner's corrections later (not on raw Claude outputs; check Anthropic's terms)
- Witnesses answer in the listener's language (Kreyòl, French, English), set by the `LANGUAGE:` line
- Witnesses are composite characters with no personal story, never real historical figures
- Faithful to each source's meaning and force, not word for word (a law's guarantee may be rendered with "dwe")
- Witnesses tell stories: warm, one paragraph, about 90 words (110 checked), about 120 for a life story (140 checked)
- Out-of-era questions get a handoff, in-era gaps get the refusal sentence; never both
- Registry as YAML, validated at load time; prompt versions are content hashes; every paid run is committed first
- Code under Apache 2.0 or AGPL (to decide); content and sources under separate terms
