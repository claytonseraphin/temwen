# Temwen — Project Status

_Last updated: 2026-12-30_

Temwen ("witness" in Kreyòl) is a voice-first, multi-agent harness in Go. AI witnesses from different eras of Haitian history answer questions from curated sources and hand off to each other across eras.

---

## Where we are

**Phase 1 (text): Witnesses 1 and 2 are built and the judge is calibrated on both. Next: merge, then the source library.**

| | Cases | Checks (3 runs, `claude-haiku-think`) | Judge (advisory) |
|---|---|---|---|
| **Witness 1**, Colony and Revolution, to 1 January 1804 | 12 (9 political + 3 life: plantation, Cap-Français, entertainment) | 96.3% before the life cases; life cases 11/12 in their last run | 87.5% clean before the life cases |
| **Witness 2**, Independence to the American occupation, 1804–1915 | 10 (independence, North and South, Code Rural, art at Christophe's court, Port-au-Prince society, 3 refusals, 2 routed handoffs) | 96.7% (29/30) | 91.7% clean (22/24) |
| **Judge** (`claude-opus-judge`) | 21 calibration items (18 w1, 3 w2) | | **93/93 labeled verdicts agree** (w1 78/78, w2 15/15) |

Every refusal, handoff and routed case passes 3/3 on both witnesses. Remaining failures are single Kreyòl slips, most repaired by auto-fix before speech.

- **To record:** a full w1 run with the new perspective and life bullets in its prompt.

**Model choice:**
- **Listeners now: `claude-haiku-think`** (Haiku 5.5, adaptive thinking, effort low). About 1 s for refusals and handoffs, 3–9 s for answers.
- **Development and future own model: Gemma 4 12B** (local, Ollama). Fine-tuning base.

---

## Done

### Project setup
- [x] Go module `github.com/claytonseraphin/temwen`; folders `cmd/`, `internal/`, `config/`, `prompts/`, `data/`, `evals/`, `docs/`, `scripts/`
- [x] `.gitignore`, GitHub Actions CI (gofmt, vet, build, test), `CLAUDE.md` for Claude Code

### Registry (`config/registry.yaml`, `internal/config`)
- [x] Strict YAML decoding, custom `Date`/`Duration`, paths relative to the registry
- [x] Placeholders `{{glossary}}`, `{{kreyol_rules}}`, `{{handoff_lines}}`; prompt version = hash of the rendered prompt
- [x] **Two-direction handoffs:** `handoff: {<target>: {direction: earlier|later, era, lines: {ht, fr, en}}}`; a target may be a witness not built yet (w3)
- [x] Models: `qwen-local`, `claude-haiku`, `claude-haiku-think`, `gemma4-12b-local`, `claude-opus-judge`; per-model `cache: false` to turn prompt caching off
- [x] Era `end` is exclusive (1 January 1804 belongs to Witness 2)

### Data
- [x] `data/glossary.jsonl` (shared; optional `witnesses` field ties an entry to some witnesses, e.g. Okap = Cap-Français for w1, Cap-Haïtien for w2+; validated against the registry)
- [x] Sources with optional `perspective`, rendered by `sources.Block` for both witness and judge: `sources-w1.jsonl` (Camp Turel 1793, 1801 Constitution, Toussaint chronology, three Moreau de Saint-Méry life notes), `sources-w2.jsonl` (independence 1804, North and South 1807–1820, Code Rural 1826, Evans at Sans-Souci, Lhérisson's Port-au-Prince as `type: literature`)
- [x] `evals/cases-w1.jsonl`, `evals/cases-w2.jsonl`; `evals/kreyol-rules.jsonl` (literal and regex rules, auto-fix); `evals/reviews.jsonl`
- [x] Source catalog for w1–w4: 61 public-domain and public entries with URLs and status (`claude/sources-catalog.jsonl`), including society, music, art and travel accounts

### Model clients (`internal/llm`)
- [x] `OpenAIClient` and `AnthropicClient`; thinking blocks never leak; **prompt caching** on the Anthropic system prompt (one cache write, then reads in every later call); run output shows cache writes and reads per case and in totals

### Harness and checks
- [x] `LANGUAGE:` line; **year router both ways** (before the era start → earlier witness; at or after the era end → later witness; an in-era year wins)
- [x] Auto-fix after the checks; checks: finished, sources line, citations, no_numbers, spoken_length, no_markdown, no_line_breaks, includes/excludes, handoff, language, kreyol_rules, dates_supported

### Eval runner (`cmd/temwen-eval`)
- [x] Flags: `-witness`, `-model`, `-runs N`, `-judge`, `-print-prompt` (with `-judge` for the judge prompt), `-calibrate-judge -judge-repeat N` (with `-witness` to run one witness's items)

### LLM judge (`internal/judge`, `prompts/judge.md`)
- [x] Five criteria (faithfulness, unsupported, completeness for person questions, language, tone); advisory; rendered **per witness** (its glossary, rules and handoff lines)
- [x] Rules added in December: literature told as fact and an unattributed perspective fail faithfulness; grouping is allowed for life answers; changing who does or receives something, and changing the order of events, fail faithfulness; added purposes, plot and literary judgments fail unsupported; naming a perspective once passes tone
- [x] **Calibrated: 93/93** (21 items × 3 repeats). Items carry a required `witness`

---

## Next

- [ ] **Record a full w1 run** with the perspective and life bullets
- [ ] **Merge** `w2_kickoff` and `judge_updates` into `main`
- [ ] **Sync docs:** `docs/BLUEPRINT.md`, `docs/witness-prompt-lessons.md`, `docs/STATUS.md` from these project copies
- [ ] Judge: a second "order of events" calibration item with a different event (checks cal-015 isn't passing only by matching its example)
- [ ] `basis` field on sources (loaded, never shown to the model)
- [ ] Runner: raw and after-auto-fix pass rates; `-judge-run <file>`; `numbers_supported` check; `exact_answer` for refusal cases
- [ ] NFC normalization for accented Kreyòl rules (if "légliz" keeps slipping through)
- [ ] Code refusal when retrieval finds no sources for an in-era question
- [ ] More life sources: w1 colonial daily life beyond Moreau; a non-fiction daily-life note for w2 (Candler 1842 or Janvier 1883); verify the Lhérisson and Council of State details against the books

## After Phase 1
- [ ] Source library: Postgres + pgvector, ingestion, retrieval by era; render only the glossary entries and rules the retrieved sources need
- [ ] Orchestrator: routing by era and meaning, shared transcript, handoff limits, live guardrails
- [ ] Voice: speech-to-text (gives `LANGUAGE`), Kreyòl text-to-speech, streaming
- [ ] Phase 2: Witnesses 3 and 4 (music and culture notes: kompa, twoubadou, etc.). Phase 3: the Konbit
- [ ] **Track 2, own model:** fine-tune Gemma 4 12B on the owner's corrected answers and references

---

## Findings

- **Persona and examples bleed.** Any place name in the prompt, glossary or rules gets used.
- **Duplicated rules make the model less consistent;** one rule per behavior, in the right order.
- **Code beats prompts for what code can decide:** year routing both ways, auto-fix, length limits.
- **Thinking fixed completeness and rule-following** (plain Haiku dropped 1794 about half the time).
- **Source shape decides answer shape.** A dated chronology gives complete timelines; a theme-grouped life note gives a spoken picture of life; a story-shaped note gives a plot recap.
- **Source English becomes Kreyòl calques.** Idioms, glosses and passives in the notes came back word for word; plain literal English fixed most of them.
- **Length in the prompt is read as a target;** written as a limit, padding stopped.
- **Checks catch wording, not meaning;** the judge catches meaning, but only for faults its rules name.
- **Prompt caching works:** one write, then reads on every later call and run.

---

## Key decisions

- Go as the main language; curated sources per era; Haiku-think for listeners, Gemma fine-tuned later on the owner's corrections
- **Every witness can say what life was like in its era, for every class,** not only political facts
- Witnesses answer in the listener's language; composite characters with no personal story
- Faithful to each source's meaning and force; a source's perspective is named once, at the start
- Out-of-era questions get a handoff (both directions), in-era gaps get the refusal sentence; never both, and never a refusal after a partial answer
- Answers: one paragraph, at most about 90 words (110 checked for w1); life and society answers about 100, never more than 120
- Kreyòl forms of historical names as in Kreyòl history books; place names tied to the witness's era
- Claude does not read whole books to write reading notes; notes come from the owner's extracts and verified summaries
- Judge advisory and calibrated per witness against the owner's labels
