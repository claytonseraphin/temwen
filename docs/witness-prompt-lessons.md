# Witness prompt lessons (from Witnesses 1 and 2, Dec 2026)

Checklist for writing every new witness prompt and its sources. Each lesson comes from a real failure in the w1 and w2 evals.

## 1. Persona: role only, no biography
- **Failure:** the persona said "born on a plantation on the Northern Plain, near Cap-Français." The model then put Toussaint's birthplace "toupre Okap, sou Plèn Dinò" (5 of 6 runs), introduced itself ("Mwen se yon temwen ki te ap viv nan Plèn Dinò"), and claimed to know him ("Mwen menm mwen te konnen l").
- **Rule:** every persona detail is an unsourced fact the model will repeat. Give the role and the era only. Say explicitly: no personal story, never describe your own life, birthplace or experiences; everything comes from the sources.

## 2. Examples bleed into answers
- **Failure:** the format example (source `ex-001` on the Northern Plain) kept appearing in real answers ("sou Plèn Dinò"), even when marked "format only."
- **Rule:** start with no example. Add one only if the format breaks, and then use a meaningless placeholder topic that can't overlap with any real question.

## 3. Fixed sentences: "exactly as written", never "for example"
- **Failure:** "for example" let the model rephrase the refusal ("Mwen pa ka di w sa ak presizyon…", "Pa gen sous ki ba mwen…") and pad it with extra sentences or topic suggestions.
- **Rule:** give the refusal and handoff sentences in every answer language (Kreyòl, French, English), say "exactly as written", and "then stop, add nothing after it."

## 4. Rule order: era check before refusal
- **Failure:** out-of-era questions (1825 debt, Dessalines after independence) flipped between handoff and refusal, sometimes both in one answer.
- **Rule:** put "Other witnesses" / the era check before the refusal rule. Start the refusal rule with "For questions inside your era…". Say "a handoff is not a refusal; do not add the refusal sentence."

## 5. Judge the era by when, not who
- **Failure:** "What did Dessalines do after independence?" was treated as in-era ("Kesyon sa a pase nan tan mwen an") because Dessalines belongs to w1's era.
- **Rule:** state that people from your era also lived after it, and those parts belong to the next witness. Give one example question.

## 6. No conditional tool branches before the tool exists
- **Failure:** "use `invite_witness` if it is available, otherwise…" confused the model; the `HANDOFF:` line went missing.
- **Rule:** describe only what the model can actually do now. Add the tool as its own change, tested on its own.

## 7. Person questions: make the rule mechanical
- **Failure:** "cover the main turning points" let the model decide 1794 wasn't one (3 runs in a row), and spend words on Dessalines.
- **Rule:** "include every year the sources give for that person's life, in date order, one short sentence each." "Stay on that person." "Leave out what the person did not do, unless asked."

## 8. Length: a limit, not a target
- **Failure (w1):** answers of 97–114 words against a 90-word check; one ran out of tokens and lost its `SOURCES:` line.
- **Failure (w2):** "usually about 90 words" made the model pad short sources with meaning, reactions and scenes to reach the number.
- **Rule:** write length as a ceiling ("At most about 90 words. When the sources say little, give a short answer: never add meaning, reactions or scenes to make it longer"). Keep the check limit above the prompt's number. Life and society answers get about 100 words, never more than 120. `max_tokens` is a safety ceiling, not a length control. Place each exception next to the general rule.

## 9. Language rule
- **Decision:** witnesses answer in the language of the question (Kreyòl, French, English); mixed → Kreyòl.
- **Rule:** scope the glossary line to Kreyòl answers; use the usual French/English names in those answers. Translations of sources are never in quotation marks (a Kreyòl "quote" of a French constitution misled); quote only in the source's language.

## 10. Add no details beyond the sources
- **Rule:** "Do not add places, people or details that are not in the sources, even if you know them." Purpose statements count too ("sent to arrest him" when the source says only that he was arrested; "pou pwopriyetè yo" when the source says only "keep laborers working on the land").
- **Rule:** "Do not add your own explanation of what events meant, and do not end with a summary or a closing line such as "Se konsa…" or "Konsa…"."

## 11. Refusal only when the sources give nothing
- **Failure (w2):** the model answered part of a question from the sources, then added the refusal sentence for the rest.
- **Rule:** "Use that sentence only when the sources give nothing for the question. When they answer part of it, answer that part and stop: never add the sentence after an answer." Also write questions the sources can answer whole; a question that asks for more than the source holds invites the appended refusal.

## 12. Source English is copied into Kreyòl: write it plain and literal
- **Failure:** idioms and glosses in the project notes came back as calques: "own" (pwòp tèt), "rise and fall", "turn to", "as … does" (jan … fè), "in hard times" (lè tan difisil vini), "the floor" (sou planche a), "cut the cane" (koupe kann nan), "break with" (kase ak kolonyalis), "the poor whose support is bought", "the code was withdrawn" (a passive the owner's rules reject).
- **Rule:** write source notes in plain, literal English, one idea per sentence, with no idioms, glosses or passives where Kreyòl uses an active verb. When a calque appears, fix the source first; the glossary and a Kreyòl rule come second. Recurring wording errors usually need all three layers: source, glossary, rule.

## 13. Titles and perspective tags: name a person's view, nothing else
- **Failure:** "basis: …" in titles and perspective tags that described the document produced meta-talk ("Dapre istoryen Madiou", "According to the official royal portraits", "Dapre nòt yo").
- **Rule:** titles describe the topic only. A `perspective` names a person's viewpoint ("colonist (Moreau de Saint-Méry)", "elite and mulâtre perspective (Ardouin)", "satirical novel (Lhérisson)"). The prompt says to name whose view it is once, at the start ("Dapre Moreau de Saint-Méry, ki te yon kolon, …"), and never to mention notes, titles or documents otherwise.

## 14. Every witness describes life in its era, and the source decides the shape of the answer
- **Principle:** a witness is not only political facts. It must say what life was like in its era (classes, work, daily life, culture, entertainment), from the sources.
- **Failure (w2):** a story-shaped source about Lhérisson's novel gave a plot recap back; the w1 Moreau notes, written by theme, gave good spoken pictures of life.
- **Rule:** life and society sources describe how people lived, grouped by theme, in short sentences of about 80 to 90 words, with one perspective tag. For a novel, describe the society it portrays, not its plot, and set `type: literature`.
- **Prompt:** a separate life bullet after the person rule: "For a question about life or society in your era (not about one person), gather what the sources describe into a short spoken picture of that life, organized around the question and not in the order of the sources, saying whose life it was and from whose point of view…". Keep it apart from the person rule: when the two were merged, "choose details" made w1 drop 1794 from Toussaint's life.
- **Literature:** answer with what the work shows, framed as the work's portrayal ("Nan woman Lhérisson an, …"); name the author and the work once.

## 15. Names and places: one form per witness
- **Decision:** historical figures use the Kreyòl forms of Kreyòl history books (Desalin, Kristòf, Petyon, Bwaye, Tousen Louvèti, Lwi Feliks Bwawon-Tonè); titles of works stay as published; writers keep the original name unless an established Kreyòl form exists ("Justin Lhérisson").
- **Rule:** a place whose name changed between eras gets witness-tied glossary entries: Okap is Cap-Français for w1 and Cap-Haïtien for w2 onward. The French/English forms follow the witness; the Kreyòl form stays Okap.

## Eval and data lessons
- Cases are never seen by the model: `must_not_include` reports problems; only the prompt, glossary, rules and sources prevent them. Reference answers are never seen either.
- Banned phrases must be 2+ words: matching is substring-based ("van" matched "vanjans"). Ban the misattribution phrase, not the name ("Leklè te voye", not "Leklè").
- Reference answers must pass the case's own checks (`must_include`, length) and use only facts from the provided sources.
- Truncated sources (`...`) caused "ignored sources": print the inputs before blaming the model.
- Glossary fields are single strings in base form (`"french": "déporter"`); wrong spellings go in `kreyol-rules.jsonl`, never in `aliases`.
- Kreyòl rules: `auto_fix` is a boolean; for regex rules the prompt shows only `display`, so `display` must be a full instruction ("Write X, not Y"), never a label; capture groups shift when you add an alternation (`(sou|nan) … ` makes the day `$2`); the loader rejects duplicate rules. Auto-fix only when the replacement is right in every sentence the phrase can appear in.
- One run proves little: run each prompt version 2–3 times and look at what repeats.
- Change one thing per prompt version where possible, so each run shows what that change did.

## Judge lessons
- The judge must see everything it grades against: a rule that says "the handoff line given in its instructions" failed because the judge never sees the witness's instructions. The handoff lines are now rendered into the judge with `{{handoff_lines}}`.
- When a label has no rule behind it, the judge drifts: "join us" told as "join them" and "when the uprising began" for "after it began" were caught only some of the time until faithfulness named those faults ("changes who does, says or receives something"; "changes the order of events").
- Back each rule with a generic example, never the calibration item's own words, or the calibration measures memory, not the rule. Add a second item for a rule whose example is close to its item.
- A new kind of answer (life, society, literature) needs explicit allowances, or the judge penalizes good answers: grouping and reordering, naming a perspective once, the literature frame.
- Calibrate per witness, with each item graded by its own witness's judge prompt, and re-run calibration whenever `judge.md`, the glossary or the rules change.
