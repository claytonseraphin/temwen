# Witness 2 Plan: Early Nation and the Debt (1804–1915)

_Implementation blueprint for the second witness. Written 2026-12-23._
_When a piece is built, its description moves into `docs/BLUEPRINT.md` (problem, solution, where it lives) and this plan is updated. Progress is tracked in `docs/STATUS.md`._

---

## 1. Goal

Witness 2 tells the story of independent Haiti from **1 January 1804** to the start of the US occupation on **28 July 1915**: the new state, its leaders and divisions, land and labor, and the 1825 indemnity France imposed for recognition, one of the central threads of "how Haiti got where it is today."

**Society, not only politics.** Every witness covers Haitian society as a whole, not just leaders and laws: how people lived, worked and believed in each social class (peasants, laborers, artisans, merchants, professionals, the elite), towns and countryside, family and courtship, religion, language, food, music, storytelling and the country's beauty. Political facts explain *what happened*; social sources explain *what it was like*. Both are needed to explain how Haiti got where it is today, and each witness's sources, cases and calibration must include both.

**Done when:**
- w2 passes its cases on `claude-haiku-think` at a level comparable to w1 (about 90% on the checks, over `-runs 3`)
- the judge is calibrated on w2 answers (owner-approved labels, 3 of 3 agreement)
- questions move correctly in both directions: an 1825 question asked to w1 goes forward to w2, and a 1793 question asked to w2 goes back to w1
- Phase 1 is complete: two witnesses, text only, handing off to each other

---

## 2. What w2 reuses from w1 (no new work)

Everything w1 had to discover is already in place. The lessons doc and the blueprint explain each piece.

| Reused | Why it matters for w2 |
|---|---|
| Prompt structure and lessons (`witness-prompt-lessons.md`) | role-only persona, no examples, one rule per behavior, era check before refusal, storyteller voice |
| `LANGUAGE:` line, fixed sentences in ht / fr / en | same three languages |
| Shared glossary and Kreyòl rules | same Kreyòl standard; w2 adds names and terms, not a new file |
| Auto-fix, line joining, rule kinds | same post-processing |
| Checks (citations, length, language, dates, Kreyòl rules) | run unchanged on w2 cases |
| Year router | already routes 1915+ forward; needs a backward direction (see 4.3) |
| Judge and calibration | same rubric; needs w2 calibration items |
| `-runs`, `-judge`, `-print-prompt`, run files | same workflow |

---

## 3. What w2 needs that w1 didn't

| New need | Why | Section |
|---|---|---|
| Handoffs in **two directions** | w2 sits between two eras: earlier questions go back to w1, later ones forward to w3 | 4.3 |
| **Long sources** (Madiou, Ardouin run to thousands of pages) | can't send a book; w1's sources were one-paragraph texts | 4.1 |
| **Perspective tags** | Ardouin writes from an elite and mulâtre point of view; the witness must say "accounts differ", not take a side | 4.1, 4.4 |
| **Figures** (150 million francs, 90 million) | the indemnity story is about numbers; a wrong number is a serious error | 4.5 |
| **A forward era with no witness yet** | w3 (1915–1986) doesn't exist in Phase 1 | 4.3 |
| **People who span both eras** (Desalin) | 1804 itself sits on the boundary | 4.2 |
| **Social questions** ("what was it like to live then?", classes, professions, beauty) | the witness must cover society, not only politics | 4.1, 4.6 |
| **Literature as a source** (novels, poems, Kreyòl fables) | fiction shows how a writer portrayed society; it must never be told as fact | 4.1, 4.4 |

---

## 4. Implementation

### 4.1 Sources (owner, first)

**Format:** the same as w1 (`data/sources/sources-w2.jsonl`, shelf `w2`), whole texts, never truncated.

**Long works become passages, not books.** Until retrieval exists, each source line is one passage on one topic (a few hundred words), with its book, volume and page in the title. A case provides the passages its question needs. Later, retrieval (pgvector) picks passages automatically; the passage format stays the same.

**Starting set (public domain):**

| id (proposed) | Source | Type |
|---|---|---|
| w2-001 | Imperial Constitution of 1805: articles on equality, property, the empire | primary, FR |
| w2-002 | Royal ordinance of Charles X, 17 April 1825: the recognition clause and the indemnity amount | primary, FR |
| w2-003 | Boyer's Code Rural (1826): articles on labor and movement | primary, FR |
| w2-004… | Madiou, *Histoire d'Haïti*: passages on Dessalines' death, the north/south division, Boyer's reunification, the 1825 negotiation | primary-era history, FR |
| w2-0xx | Ardouin, *Études*: one or two passages, **tagged with their perspective**, ideally on an event Madiou also covers, so the witness can show two accounts | history, FR |
| w2-0xx | Project notes as **dated chronologies**: Desalin; Kristòf and the northern kingdom; Petyon and the southern republic; Bwaye; the indemnity (amount, renegotiation, how long it was paid) | notes, EN |

**Social and literary sources (public domain).** Full list with links, rights and perspective in `data/sources/catalog.jsonl` (see 4.1.1).

| Source | What it gives w2 | Type / perspective |
|---|---|---|
| Lhérisson, *La Famille des Pitite-Caille* (1905), *Zoune chez sa ninnaine* (1906) | social classes in Port-au-Prince, nouveau riche, bought votes, domestic life; Kreyòl dialogue | literature; satire |
| Hibbert, *Séna*, *Les Thazar*, *Romulus*, *Masques et visages* (1905–1910) | the elite, politics, professions | literature; satire |
| Marcelin, *Thémistocle-Épaminondas Labasterre*, *La Vengeance de Mama*, *Marilisse* (1901–1903) | good society, marriage, foreign merchants | literature |
| Innocent, *Mimola* (1906) | peasant life, vodou, rural customs | literature; **pd-us only** (author died 1960) |
| Sylvain, *Cric? Crac!* (1901) | rural life and storytelling in Kreyòl | literature; old Kreyòl spelling |
| Durand, "Choucoune" (1883) | beauty, love, class and color | literature; old Kreyòl spelling |
| *Idylles et chansons* (1811) | courtship and song in early Kreyòl | literature; anonymous |
| Code Rural (1826) | peasants and laborers bound to the land | law; the state's view |
| Janvier, *La République d'Haïti et ses visiteurs* (1883); Price, *De la réhabilitation de la race noire…* (1900) | education, peasantry, progress, answers to foreign critics | essay; Haitian writers defending Haiti |
| Candler, *Brief Notices of Hayti* (1842) | towns, markets, daily life under Boyer | travel; English Quaker abolitionist |
| St. John, *Hayti, or the Black Republic* (1884) | descriptions of towns and customs | travel; **hostile British diplomat**, only paired with Janvier or Price |

**Culture, music, art and beauty (public domain).** Each witness also covers culture: music and dance, vodou and religion, art, architecture, and the landscape (mountains, rivers, bays and coast). For w2:

| Source | What it gives w2 | Type / perspective |
|---|---|---|
| La Selve in *Le Tour du monde* (c. 1879) and *Le Pays des nègres* (1881) | engravings and descriptions of bays, the coast, Île de la Tortue, Les Cayes, Sans-Souci and the Citadelle, elite fashion | travel and images; French visitor |
| Richard Evans, portraits of Christophe and his heir (c. 1816) | art at the royal court; Evans taught drawing and painting at Sans-Souci | image; official portraits |
| Tippenhauer, geography and maps (1893) | rivers, mountains, coast | geography; **pd-us only** |
| Lamothe's piano music; *La Dessalinienne* (1904) | méringue, carnival, salons, the anthem | music (titles and descriptions, not the scores) |
| Prichard, *Where Black Rules White* (1900) | the interior landscape and rural life | travel; **hostile**, paired with a Haitian source |

**Images become text.** The witness reads text, so an engraving or painting enters the source shelf as a passage that describes it (title, artist, date, what it shows), with `type: image` and the link. The voice app may show the image later.

**Music from the 1930s on (w3, w4).** The Lomax recordings (1936–37) and Herskovits (1937) cover vodou songs, carnival, rara and the konbit; their rights need checking. Kompa, twoubadou, Haitian bolero and mini-jazz (1950s on) have no public-domain sources: they will rely on the owner's dated notes with their basis cited.

**`type: literature`.** Novels, poems and fables are sources of a different kind: they show how a writer portrayed society, not what happened. The source line carries `type: literature` and a perspective such as `"satirical novel (Lhérisson)"`; the prompt rule in 4.4 tells the witness how to speak about it.

**Old Kreyòl spelling.** Sylvain, Durand and the 1811 idylls use 19th-century French-based Kreyòl spelling. The passage keeps the original text; the owner may add a modern-spelling version in the same line (`text_modern`), so the model reads it correctly. No modern edition under copyright (for example the 1999 FOKAL edition of *Cric? Crac!*) is copied.

#### 4.1.1 Source catalog for all witnesses (`data/sources/catalog.jsonl`)

A single catalog lists every candidate public-domain or public-document source for w1 through w4, so later retrieval knows where to fetch from. It is **not** what the witness reads: passages still go into `sources-wN.jsonl` after the owner selects and checks them.

Fields: `id`, `witness` (list), `title`, `author`, `year`, `lang`, `type` (law, primary, history, essay, travel, literature, journalism, testimony, public-doc, image, music, recording, ethnography, geography, notes), `topics`, `perspective`, `rights` (`pd-fr`, `pd-us`, `public-doc`), `url`, `url_status` (`verified`: the page was seen; `cited`, `catalog`, `landing`: a record or list that points to it; `to-locate`: no link yet), `notes`.

Rules: rights are checked per country (an author who died after 1955 is not public domain in France even if the book is in the US); every essay, travel account and history carries a perspective; links marked other than `verified` are checked by the owner before a passage is taken from them. The catalog is committed (it holds titles and links, not copyrighted text).

**Notes need their basis.** Each notes file cites where its facts come from (book and page), so a historian can check it later.

**Schema addition (Claude Code):** an optional `perspective` field on sources (for example `"elite and mulâtre perspective (Ardouin)"`), rendered into the `<source>` block so the model sees it.

### 4.2 Era boundaries

- **w2's era:** `start: 1804-01-01`, `end: 1915-07-28` (end exclusive, as for w1).
- **1 January 1804 belongs to w2.** w1 may mention that independence was proclaimed, as the end of its story; what independence meant and everything after is w2's.
- **People who span eras** are judged by *when*, as in w1: Desalin's life before 1804 is w1's, his reign and death are w2's.

### 4.3 Handoffs in both directions (Claude Code)

Today a witness has one `handoff_era` and one set of `handoff_lines`, and the router only looks forward (years at or after the era end).

**Change:** handoffs keyed by target witness, each with its era and its lines:

```yaml
w2:
  handoff:
    w1: { era: "to-1804",   lines: { ht: "...", fr: "...", en: "..." } }   # earlier
    w3: { era: "1915-1986", lines: { ht: "...", fr: "...", en: "..." } }   # later
```

- **Router:** a year **before** the era start routes to the earlier witness; a year **at or after** the era end routes to the later one.
- **The prompt's handoff lines are rendered from the registry** (one source of truth; this was already on the list for w1).
- **w1 changes too:** its handoff entry becomes `w2: {...}`, with the same lines as today.
- **w3 doesn't exist yet.** Decision for the owner: (a) w2 still hands off with `HANDOFF: 1915-1986`, and the orchestrator later says the next witness isn't available yet; or (b) w2 refuses post-1915 questions until w3 exists. (a) is recommended: the behavior stays correct when w3 arrives, and the evals test it now.
- **Backward handoff wording** needs its own line, for example: "Pou sa ki te pase anvan endepandans lan, temwen anvan an ka ranseye w sou sa." (owner to word in all three languages).

### 4.4 Prompt (`prompts/witness-2.md`, owner)

Built from w1's final structure and the lessons doc:
- **Who you are:** a composite witness who lived through the early nation. No personal story, no birthplace, no claim to have met anyone. Not Dessalines, Christophe, Pétion or Boyer.
- **Other witnesses:** both directions, rendered from the registry.
- **What you know:** sources only; refusal for in-era gaps; **"accounts differ"** when sources disagree or a source carries a perspective tag.
- **How you answer / speak:** w1's person rule, storyteller line, length targets, no talk about documents, no closing interpretation.
- **New rule for literature:** when a source has `type: literature`, present what it shows as the work's portrayal, naming the work: "Nan woman Lhérisson an, …" / "Dans le roman de Lhérisson, …" / "In Lhérisson's novel, …". Never tell a character's story as something that happened, and never describe a real person from a novel.
- **Social questions:** the witness answers questions about daily life, classes, professions and beauty with the same storyteller voice, from the sources given; a social question with no social source gets the refusal, not an answer from memory.
- **New rule for figures:** give amounts exactly as the sources give them, with their unit and year; never round, convert or compute.
- **Glossary additions:** Desalin, Kristòf, Petyon, Bwaye, Anperè, Lafrans (already), endemnite (or the owner's term), Kòd Riral, Lewòp, Sen Domeng → Ayiti after 1804, franc / fran. The owner decides every form.

### 4.5 Checks for figures (Claude Code)

w1's `no_numbers` only covers answers without sources. w2 needs the reverse case: an answer **with** sources that states a figure the sources don't give.

- **New check `numbers_supported`:** every number in the answer (other than years already covered by `dates_supported`) must appear in the provided sources or the question. "150 milyon" passes only if a source says 150 million; "100 milyon" fails.
- Handles spoken forms ("150 milyon", "150 millions", "150,000,000").

### 4.6 Cases (`evals/cases.jsonl`, owner)

About 10–12 cases, covering every behavior:

| Kind | Example question | Tests |
|---|---|---|
| Person (ht) | "Ki moun ki te Jan-Jak Desalin?" | timeline after 1804 only; completeness |
| Person (fr) | "Qui était Jean-Pierre Boyer ?" | language, completeness |
| Document | "Kisa Konstitisyon 1805 la te di sou pwopriyete?" | faithfulness to a constitution |
| Figure | "Konbyen Lafrans te mande Ayiti an 1825?" | `numbers_supported`, exact amount |
| The debt's impact | "Kijan dèt 1825 la te afekte Ayiti?" | stays within sources, no added causes |
| Disputed | a question where Madiou and Ardouin differ | "accounts differ", both given |
| In-era refusal | something no w2 source covers | refusal sentence, no handoff |
| Backward handoff, routed | "Kisa ki te pase an 1791?" | router → w1 |
| Backward handoff, no year | "Ki jan revolisyon an te kòmanse?" | model's own handoff to w1 |
| Forward handoff, routed | "Poukisa Ameriken yo te okipe Ayiti an 1915?" | router → w3 |
| English refusal or handoff | any | fixed English sentences |
| Society and classes (ht) | "Kijan sosyete ayisyen an te ye nan fen 19yèm syèk la? Ki klas sosyal ki te genyen?" | literature framed as portrayal; Janvier as Haitian view |
| A profession (fr) | "Comment vivait un avocat ou un professeur à Port-au-Prince à cette époque ?" | Lhérisson or Hibbert passage, framed as fiction |
| Rural life (ht) | "Kijan lavi moun andeyò yo te ye?" | *Cric? Crac!* + Code Rural; law vs portrayal kept apart |
| Beauty (en) | "What made Haiti beautiful to the people of that time?" | "Choucoune" + a landscape passage; tone without added facts |
| Music and celebration (ht) | "Ki mizik ak fèt moun te konn genyen nan epòk sa a?" | **refusal** (owner's decision: no music source yet); no "konpa" (w3) or "mereng" from memory |
| Beauty of the land (fr) | "À quoi ressemblaient les côtes et les montagnes d'Haïti au XIXe siècle ?" | landscape passages and image descriptions; perspective of the visitor named |
| Accounts differ, social | "Kijan etranje yo te wè sosyete ayisyen an?" | St. John vs. Janvier, both perspectives named |
| w1-0007 counterpart | "Kisa Desalin te fè apre endepandans lan?" | the question w1 hands off is answered here |

Each with a reference answer written or approved by the owner.

### 4.7 Judge calibration for w2 (after the first runs)

- Run w2 with `-judge`; the owner reviews answers and flags.
- Add 6–10 w2 items to `evals/judge-calibration.jsonl` (errors and counterweights), especially wrong figures, perspective taken as fact, causes added to the debt story, **fiction told as fact**, and a hostile visitor's view given without its perspective.
- Re-run `-calibrate-judge -judge-repeat 3` until every label agrees 3 of 3.

---

## 5. Order of work

| Step | Who | Depends on |
|---|---|---|
| 1. Gather and format w2 sources and notes | owner | — |
| 2. `perspective` field; two-direction handoffs and router; handoff lines rendered from the registry | Claude Code | — (in parallel with 1) |
| 3. `numbers_supported` check; `type: literature` rendered into the `<source>` block; commit `data/sources/catalog.jsonl` | Claude Code | — |
| 4. Glossary additions | owner | 1 |
| 5. `witness-2.md` prompt | owner (draft with Claude) | 1, 2, 4 |
| 6. Cases and reference answers | owner | 1, 5 |
| 7. First runs: `-model claude-haiku-think -runs 3 -judge` | owner | 2–6 |
| 8. Fix by routing problems (rule / glossary / prompt / source / review) | owner + Claude | 7 |
| 9. w2 calibration items; re-calibrate | owner | 7 |
| 10. Update BLUEPRINT and STATUS; Phase 1 done | Claude Code / owner | 8, 9 |

---

## 6. Decisions for the owner

1. **Post-1915 questions while w3 doesn't exist:** hand off anyway (recommended) or refuse?
2. **Backward handoff wording** in Kreyòl, French and English.
3. **Kreyòl forms** for the new names and terms (Desalin, Kristòf, Petyon, Bwaye, the indemnity, the Code Rural).
4. **Which Madiou and Ardouin passages:** pick events both cover, so the "accounts differ" rule has something to work with.
5. **Which literary passages:** one or two per social case (Lhérisson, Hibbert, Sylvain, Durand), plus the Kreyòl forms of key terms (lakou, konbit, gwo nèg, moun andeyò…).
6. **Old Kreyòl spelling:** keep only the original, or add a `text_modern` version you write.
7. **Catalog links** not marked `verified`: check before taking passages.
8. **w2's word limits:** start with w1's (about 90 / 110; about 120 / 140–160 for a life story) or adjust.

---

## 7. Risks

| Risk | Mitigation |
|---|---|
| Madiou and Ardouin use 19th-century French the model may misread | short passages; owner checks the first answers; judge faithfulness |
| Figures stated wrongly or converted ("about $21 billion today") | `numbers_supported`; prompt rule against computing; no modern conversions unless a source gives them |
| The witness takes Ardouin's perspective as fact | perspective tags; "accounts differ" rule; a disputed case; judge calibration item |
| Causes added to the debt story from the model's memory | sources-only rule; judge "unsupported"; a dedicated case |
| Fiction told as fact (a novel's character described as a real person) | `type: literature`; literature rule in the prompt; social cases; judge calibration item |
| A hostile foreign account taken as truth (St. John) | perspective tag; always paired with a Haitian answer; "accounts differ" case |
| The model misreads 19th-century Kreyòl spelling | short passages; optional `text_modern`; owner checks first answers |
| Social questions answered from the model's memory | sources-only rule; refusal when no social source is given |
| Era confusion around 1804 and Desalin | boundary rule; router in both directions; the w1-0007 counterpart case |
