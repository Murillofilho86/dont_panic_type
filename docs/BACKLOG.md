# Don't panic type!: Backlog

What to build after milestone 5 of [SPEC.md](../SPEC.md): 8 decisions and 12 epics. Written against commit `0111c19`; status last updated on 28 December 2026, at `v1.1.0`. Code practice, the library tabs and the OpenRouter provider came later; the epics below say how they treat code.

## TL;DR

- **Goal:** today the app trains copying. These epics turn it into a trainer that takes an interview answer from copied to remembered, in time for the interview.
- **Order:** make the data trustworthy (E0 to E2), add recall and the interview plan (E3 to E5), then drills and goals (E6, E7). E11, hearing the text, comes before E9 and E10.
- **Decide first:** accept or change the decisions in section 3. ADR-3 and ADR-5 change rules that SPEC.md sets today.
- **Status:** E0 to E8 and E11 are done. E9 and E10 are still to do.
- Every new feature works without an LLM. No epic adds a dependency.

---

## 1. How to use this file

- One epic is one milestone. Work in order and stop after each one for review, as CLAUDE.md asks.
- Do not start an epic while a decision it needs is still *Proposed*.
- Update the SPEC sections named in the epic before writing code. SPEC.md stays the source of truth; this file says what comes next.
- Stories are tagged with the agent that owns the files: `backend` or `frontend`. `qa` covers each epic in `e2e/`.
- Tick a criterion when a test proves it. Keep the status in section 2 up to date: To do, Doing, Done.
- "Checked" means that it was run against this commit while writing this file.

**Every epic is done when:**

- `make test` and `make e2e` pass.
- It works with no LLM configured, and with a `data.json` written before the epic.
- Nothing typed, generated or taken from the résumé reaches a log.
- No dependency was added.
- The screens keep to SPEC 4.7: usable from 900px, visible focus, labelled controls.

**Words used here**

| Word | Meaning |
|---|---|
| Stage | How much of the text is visible: Full text, Gaps, First letters, Key points, Question only (ADR-6) |
| Plan | The library texts being learned for the interview, each with its stage and next date |
| Weekly check | A fixed text per level, typed once a week, that is never used for training |
| Counted session | A full-text session that is not a drill. Only these feed averages, charts and weak keys. Prose and code are never mixed: E1.3 |

---

## 2. Overview

| Epic | Objective | Needs | Size | Status |
|---|---|---|---|---|
| E0. Documents match the code | Agents build on a SPEC that describes the real app | None | S | Done |
| E1. Sessions that can be compared | Know what each session practised, so progress compares like with like | ADR-1 | M | Done |
| E2. Fair key statistics | Find the keys that are really weak or slow | E1, ADR-2, ADR-3, ADR-4 | M | Done |
| E3. Recall stages | Make the user remember the answer instead of copying it | E1, ADR-5 | L | Done |
| E4. Interview plan | Bring each answer back on the right day until the interview | E3, ADR-6, ADR-7 | L | Done |
| E5. In your own words | Go from the exact text to the points, typed freely and then said aloud | E4 | M | Done |
| E6. Drill without an LLM | Train the weakest keys offline and show whether it worked | E2, E4 | M | Done |
| E7. Goals and predictions | Give each session one target, and show how well users judge their memory | E3 | S | Done |
| E8. Progress of one text | Show how the user got better at one answer | E1 | S | Done |
| E9. Keep your own version | Save what was typed in one's own words as the answer | E5 | S | To do |
| E10. Several interviews | Prepare more than one interview, each with its date and answers | E4 | L | To do |
| E11. Listen to the text | Hear how a text is pronounced, read once by the browser's voice | ADR-8 | S | Done |

Size compares epics with each other: S touches a few files, M changes both sides, L also adds new behaviour to the engine or new screens.

E11 was added on 28 December 2026 and comes before E9 and E10, at the user's request.

E2 comes before recall because its statistics need about 20 sessions of data before they are useful. The weekly check (E1.4) comes early for the same reason: it needs a baseline from before the new features.

---

## 3. Decisions

### ADR-1. Saved data only grows

**Status:** Accepted on 24 December 2026

**Context:** `store.read` treats a value of the wrong type as a corrupt file, and the app refuses to start. Checked: turning `keys` from counts into objects stops the app with "corrupt data file".

**Decision:** Never change the type or the meaning of a saved field. Add new optional fields (`omitempty` or `omitzero`). No version number, no migration. A session without `stage` is a full-text session. Without `textId`, `kind` or `level`, that part is unknown.

**Consequences:**
- Old files open as they are.
- An older binary drops the new fields the first time it writes (checked). README tells the user to copy `data.json` before going back to an older version.
- `store.Text` holds no slice or map, because the store tests compare it with `==`.

### ADR-2. Save totals per key, not every keystroke

**Status:** Accepted on 24 December 2026

**Context:** The whole file is read and written again on every change, and `GET /api/data` sends all of it to the page. Sizes measured on the built-in passages, with the indentation the store uses:

| What is saved | Per session | After 1,000 sessions |
|---|---|---|
| Totals per key | 4 to 6 KB | 4 to 6 MB |
| Totals per pair of letters | 15 to 38 KB | 15 to 38 MB |
| Every keystroke | 24 to 103 KB | 24 to 103 MB |

**Decision:** Save totals per key.

**Consequences:** Averages are possible, medians are not. The time a key takes also depends on the key before it, so pairs would be more precise. Come back to this if drills do not help (E6.3).

### ADR-3. One error per position

**Status:** Accepted on 24 December 2026. Changes SPEC 3.2.

**Context:** Every wrong key counts against the key that was expected. Skip one letter and type eight more before noticing, and that letter gets eight errors for one mistake (checked with `engine.js`).

**Decision:** Only the first wrong key at a position counts, for the key, the word and the accuracy. The formula in SPEC 3.3 stays the same.

**Consequences:** For the same typing, accuracy is equal to or slightly higher than before. Old sessions keep the value they were saved with.

### ADR-4. Rank weak keys by miss rate

**Status:** Accepted on 24 December 2026

**Context:** The list adds up errors, so frequent letters win. In a simulation on the built-in passages, a typist misses 3% of all keys and 12% of seven of them. After 20 sessions, today's top 8 holds one to three of the seven, depending on which they are.

**Decision:** `score = (missed + 20 × average) / (typed + 20)`, where `average` is the user's own miss rate over all keys.

**Consequences:**
- In the same simulation the top 8 holds four to six of the seven.
- A key typed only a few times stays near the average. The simpler `(missed + 1) / (typed + 2)` was tried and rejected: it gives 33% to a key typed once without a miss, and found two of the seven at best.
- The 20 is a starting value.

### ADR-5. Measure memory, never the quality of an answer

**Status:** Accepted on 24 December 2026. Changes SPEC 1.2.

**Context:** SPEC 1.2 says that only typing is evaluated. Recall (E3) and free answers (E5) need a score.

**Decision:** The app may score what the user remembered: hidden words typed without help, or key points that the user ticks. It never judges content, grammar or quality, with or without an LLM.

**Consequences:** The score of a free answer is as honest as the user who ticks it.

### ADR-6. One ladder decides what is hidden and when it returns

**Status:** Accepted on 24 December 2026

**Context:** A review needs a stage and a date. Schedulers such as FSRS are made for large card collections with a long history. Here there are a handful of answers and one deadline.

**Decision:** Five stages in a fixed order. Passing one moves the text to the next and sets how long it stays away.

| Stage | Saved as | What the user sees | Passed with | Returns after |
|---|---|---|---|---|
| 1. Full text | `full` | Everything, as today | The text typed to the end | 1 day |
| 2. Gaps | `gaps` | About four words in five | 80% of the hidden words | 2 days |
| 3. First letters | `letters` | The first letter of each word | 80% of the hidden words | 4 days |
| 4. Key points (E5) | `points` | The question and the key points | 80% of the points | 7 days |
| 5. Question only (E5) | `question` | The question | 80% of the points | 14 days, and stays here |

A text without key points has only the first three stages.

With an interview date, reviews move closer together when time is short:

```
passed  = stages passed so far, this one included
left    = days from this review to the day before the interview
reviews = stages - passed + 1            // stages still ahead, plus one last review
gap     = min(gaps[passed-1], left / reviews)   // whole days, rounded down; 0 means again today
```

- A text is due on the day it joins the plan.
- After a fail, the same stage returns after `min(1, left)` days.
- The plan of a text ends when its last stage is passed and `left` is 0. After the interview nothing is due.
- Without a date, the gap in the table applies.

Days on which a text is reviewed when every review is passed. Day 0 is the first one:

| Interview in | Three stages (E4) | Five stages (E5) |
|---|---|---|
| 4 days | 0, 1, 2, 3 | 0, 0, 0, 1, 2, 3 |
| 7 days | 0, 1, 3, 6 | 0, 1, 2, 3, 4, 6 |
| 14 days | 0, 1, 3, 7, 11, 13 | 0, 1, 3, 6, 9, 13 |
| 21 days | 0, 1, 3, 7, 11, 15, 19, 20 | 0, 1, 3, 7, 13, 20 |

**Consequences:**
- The rows above are test cases for E4.3. For any interview 1 to 120 days away, the last stage is reached and the last review falls on the day before (checked).
- Due dates are calculated, never saved, so a new interview date takes effect at once.
- The gaps and the 80% are starting values for this app, not research results. See section 7.
- The research behind this backlog suggested 90% on two different days before moving up. One pass at 80% is used instead, because a ladder with two passes per stage does not fit an interview one or two weeks away.

### ADR-7. One interview date for the whole app

**Status:** Accepted on 24 December 2026

**Context:** The app has one résumé and one library.

**Decision:** One saved date, `interviewDate`. Every text in the plan works towards it.

**Consequences:** With two interviews close together, the user sets the nearest one. Several interviews, each with its own answers, wait in section 6.

### ADR-8. Read the text with the browser's voice

**Status:** Accepted on 28 December 2026

**Context:** The user learns English and wants to hear how a text is pronounced. Four ways were compared:

| Voice | Sound | Where the text goes | Cost to build |
|---|---|---|---|
| The browser's speech synthesis (Web Speech API) | Depends on the browser | To Google, with Chrome's Google voices | Page only |
| Kokoro, a local model behind an OpenAI-compatible `/v1/audio/speech` | Natural | Stays on the machine | A server the user runs, and a route in Go |
| A cloud voice, such as OpenRouter's `/api/v1/audio/speech` | Natural | To the provider, résumé-based answers included | The same route, and a cost per character |
| A voice model inside the binary | Natural | Stays on the machine | Breaks the static binary |

Checked on 28 December 2026 on the user's machine: Chrome 159 lists 19 voices, among them Google US English, and the user heard a sentence read with it and found it good. Chromium has no voice and fails with `synthesis-failed`. Firefox 162 has none, because on Linux it needs speech-dispatcher, which is not installed.

**Decision:** The page reads the text with `speechSynthesis`, in Google Chrome only. It checks the browser first, with `navigator.userAgentData.brands`, which names Google Chrome there and not in Chromium, Brave, Edge or Firefox. The voice is Google US English if it is there, else another US English voice, else any English voice. No server, no Go code, no dependency. The text is read once, whole. Saying each word as it is typed was considered and dropped: the sound would have to be ready before the word ends, and a word alone can be ambiguous ("read", "live").

**Consequences:**
- Chrome's Google voices are online: the text is sent to Google to be read. The screen says so when the voice is not local.
- In any other browser the button stays visible but disabled, and says that Listen is only available in Google Chrome. In Chrome without an English voice it is off too, and says why.
- If Chrome's voice goes away, or the user moves to Firefox, a local Kokoro server can take its place behind the same button (section 6).

---

## 4. Epics

### E0. Documents match the code

**Objective:** Agents build on a SPEC that describes the real app.

**Description:** CLAUDE.md tells every agent to read SPEC.md before changing anything, but the code has moved ahead of it. Drills, `GET /api/stats` and the other LLM providers exist and SPEC.md does not mention them. This epic changes documents only.

#### E0.1 SPEC.md
- [x] 1.3 lists the drill as a text source.
- [x] 2.2 and 2.7 describe the provider registry (`internal/llm/providers`): `anthropic` by default, `opencode`, or any OpenAI-compatible API as `openai`.
- [x] 2.3 lists `internal/stats`, `e2e/` and `scripts/`.
- [x] 2.4 says that `-model` is empty by default and then means `LLM_MODEL` or the default of the provider.
- [x] 2.5 lists `GET /api/stats` and the kind `drill`.
- [x] Each box in 5.2 is ticked, or has a note saying what is missing.
- [x] 5.4 no longer lists the provider adapter and the drills as ideas for later.

#### E0.2 README.md and CLAUDE.md
- [x] README lists `LLM_PROVIDER`, `LLM_API_KEY`, `LLM_MODEL` and `LLM_BASE_URL`, with one example for OpenCode and one for another OpenAI-compatible API, and corrects the default of `-model`.
- [x] CLAUDE.md says that the milestones after 5 are the epics of BACKLOG.md.

---

### E1. Sessions that can be compared

**Objective:** Know what each session practised, so progress compares like with like.

**Description:** A session saves only the title of its text. The 7-day trend therefore mixes a 60-word beginner text with a 180-word advanced one, and nothing can follow one text over time. Sessions are also saved in UTC, so an evening session in Brazil counts on the next day. This epic saves what was practised, fixes the date and adds a weekly check, which measures learning instead of familiarity with a text.

#### E1.1 Save what was practised `backend` `frontend`
- [x] `store.Session` gains the optional strings `textId`, `kind`, `level` and `stage`. For now `stage` is always `full`.
- [x] `practice.load(item)` keeps them until the session is saved. A built-in passage has the kind `builtin` and its level. A pasted text that is not in the library has no `textId`.
- [x] A session posted without the new fields is still accepted.
- [x] A test posts a session with every field and reads it back. Unknown JSON fields are ignored without an error, so a field missing from the Go struct would be lost in silence.

#### E1.2 Save the local date `frontend`
- [x] A session finished at 22:10 on 24 December in São Paulo is saved as `2026-12-24T22:10:00-03:00`. Today it becomes `2026-12-25T01:10:00.000Z`, and `/api/stats` puts it on the 25th.
- [x] Sessions saved before this change still load and sort correctly.

#### E1.3 Compare like with like `backend` `frontend`
- [x] Averages, best WPM, trend, chart and weak lists use counted sessions only (see section 1).
- [x] Progress has a level filter, sent as `GET /api/stats?level=`. It opens on the level of the latest counted session. Sessions without a level appear only under "All levels".
- [x] The filter also has "Code", for every code session, generated or pasted. The levels and "All levels" cover prose only, because code is typed at another speed.
- [x] The 7-day trend compares sessions of one level, or of code. It is hidden under "All levels".
- [x] The number of sessions, the time typing and the table still cover every session. The table gains a Stage column.

#### E1.4 Weekly check `frontend`
- [x] `passages.js` has one new text per level with the kind `check`. `pickPassage` never returns it.
- [x] The Levels & Topics panel has a "Weekly check" button for the selected level. After a check it is off until the same weekday of the next week, and a note says which day that is. A finished check has no Restart button.
- [x] Progress lists the checks, newest first, with level, WPM and accuracy.

**Touches:** `internal/store/store.go`, `internal/stats/stats.go`, `internal/server/stats.go`, `web/js/engine.js` (`sessionResult`), `web/js/practice.js`, `web/js/texts.js`, `web/js/passages.js`, `web/js/logic.js` (`KINDS`), `web/js/progress.js`, `web/js/progress-panel.js`, `web/index.html`. Expect changes in `web/test/engine.test.mjs`, `e2e/practice_test.go` and `e2e/progress_test.go`.

**SPEC:** 1.3, 2.5, 2.6, 4.5.

**Not in this epic:** filling in old sessions, a page for each text.

**It worked if:** four weekly checks can be read side by side.

---

### E2. Fair key statistics

**Objective:** Find the keys that are really weak or slow, so practice time goes to the right place.

**Description:** Weak keys are a raw count of errors. Frequent letters lead even when they are typed well, one mistake can count several times, and a key that is slow but correct never shows up. This epic counts each mistake once, saves attempts and time per key, and ranks by rate.

#### E2.1 Count each mistake once `frontend`
- [x] Only the first wrong key at a position adds to `errors`, `keys` and `words` (ADR-3).
- [x] Skipping one letter and typing eight more characters counts one error. Today it counts eight.
- [x] The live counter, the live accuracy and the saved session follow the same rule.

#### E2.2 Save attempts and time per key `backend` `frontend`
- [x] Sessions gain `keyStats`. For each expected character it holds `typed` (times it came up), `missed` (times the first key was wrong), `ms` and `timed` (total time of the timed strokes, and how many).
- [x] A stroke is timed only if it and the one before it were right at the first try, it is not the first letter of a word, and it took 2 seconds or less. First letters are slower for a reason that has nothing to do with the key (section 8).
- [x] `keys` and `words` keep their type (ADR-1).

#### E2.3 Rank by rate `backend`
- [x] `/api/stats` ranks weak keys with the formula of ADR-4 over the last 20 counted sessions, and returns `typed` and `missed` for each.
- [x] It also returns the five slowest keys by average time, among keys with 20 timed strokes or more that are slower than the user's average, and that average.
- [x] Sessions without `keyStats` are left out.
- [x] The LLM drill uses the same ranking. `DrillPrompt` receives percentages instead of counts.

#### E2.4 Show it `frontend`
- [x] Progress takes weak keys from `/api/stats`, so there is one ranking, in Go. `progress.js` no longer adds up keys.
- [x] A weak key reads "p: missed 9% (12 of 134)". A slow key reads "q: 540 ms, your average is 310 ms".
- [x] The note on Progress and the note under the drill button name the same 20 sessions. Today one says 30 and the other 20.

**Touches:** `web/js/engine.js` (`typeChar`, `sessionResult`), `web/js/progress.js` (`totals`), `web/js/progress-panel.js`, `web/js/weak-list.js`, `internal/store/store.go`, `internal/stats/stats.go`, `internal/server/generate.go` (`drillPrompt`), `internal/llm/prompts.go`. Expect changes in `web/test/engine.test.mjs` ("every wrong key counts"), the `run` helper of `e2e/practice_test.go` and the weak lists of `e2e/progress_test.go`.

**SPEC:** 2.5, 2.6, 3.2, 3.3, 4.5.

**Not in this epic:** pairs of letters, which wrong key was pressed, any change to weak words beyond E2.1 and the 20 sessions they come from.

**It worked if:** the list stops being led by the most common letters unless they are really missed more often.

---

### E3. Recall stages

**Objective:** Make the user remember the answer instead of copying it.

**Description:** The text is always visible, so an answer can be typed ten times without being remembered once. This epic adds two stages that hide part of it: Gaps and First letters. The cursor works as today and waits for the right character. Both stages work with any text, including pasted ones.

#### E3.1 Choose what to hide `frontend`
- [x] A pure module, `web/js/hide.js`, returns the hidden positions of a text.
- [x] Gaps hides about one word in five: only words of four letters or more, never two in a row, and a different set each time. All nine built-in passages have enough such words (checked).
- [x] First letters hides every letter and digit after the first of each word. Spaces and punctuation stay visible.

#### E3.2 Type hidden text `frontend`
- [x] A hidden character shows `_` until it is typed.
- [x] After two wrong keys in a hidden word, the word is shown and counts as not recalled. The user still types it.
- [x] The score is the number of hidden words typed without being shown, out of all hidden words.

#### E3.3 Give nothing away `frontend`
- [x] While the next character is hidden, the virtual keyboard, the hands and the dead-key hint do not point at it. Today `showNextKey()` in `practice.js` highlights it.
- [x] Hidden letters are not in the page. Screen readers get the text through `aria-describedby`, so hiding it with CSS is not enough.

#### E3.4 Choose the stage and see the result `frontend`
- [x] The practice toolbar has a "Text" selector: Full text, Gaps, First letters. Changing it restarts the text.
- [x] In a recall stage the metrics and the result show "18 of 22 words recalled" instead of WPM and accuracy, and the result lists the words that had to be shown.
- [x] The instructor comment is offered only after full-text sessions, because it reads typing metrics.

#### E3.5 Save recall sessions `backend` `frontend`
- [x] Sessions gain the optional numbers `asked` and `recalled`. `stage` is `gaps` or `letters`.
- [x] `words` holds the words that were shown. `keys` and `keyStats` stay empty, because a forgotten word is not a weak key.
- [x] Recall sessions change no average, trend, chart or weak list.

#### E3.6 Repeat what was missed `frontend`
- [x] If words were shown, the result has a button that starts only the sentences that contain them, with those words hidden. That session has no `textId`, so E4 never takes it for a review of the whole text.
- [x] Code has both stages too. Its line breaks and indentation stay visible, and this step repeats lines instead of sentences.

**Touches:** `web/js/engine.js`, `web/js/practice.js`, `web/js/keyboard.js`, `web/index.html`, `web/css/style.css`, `internal/store/store.go`, `internal/stats/stats.go`.

**SPEC:** 1.1, 1.2, 2.6, 3.2, 3.3, 4.5, 4.6.

**Not in this epic:** accepting synonyms, splitting a text into blocks, dates.

**It worked if:** the share of words recalled in the first session of a day rises from one review to the next.

---

### E4. Interview plan

**Objective:** Bring each answer back on the right day, so it is still there on the day of the interview.

**Description:** Library texts come back only when the user picks them. This epic adds an interview date and a plan. Each planned text climbs one stage at a time (ADR-6), and the app says every day what is due.

#### E4.1 Interview date `backend` `frontend`
- [x] The Interview panel has a date field, saved as `interviewDate` (`YYYY-MM-DD`) with `PUT /api/interview`. An empty value removes it.
- [x] Once the date has passed, nothing is due and the panel asks for a new date.
- [x] With less than seven days left, the panel says that reviews will be close together, and suggests one or two sessions of 15 minutes a day.
- [x] After the date, the user can mark the questions that came up in the interview.

#### E4.2 Put a text in the plan `backend` `frontend`
- [x] Each library text has a button that adds it to the plan or removes it (`PUT /api/texts/{id}/plan`).
- [x] `store.Text` gains `plan`: `on`, `passed` (stages passed), `last` (date of the last review) and `retry` (the last review failed). It is a plain struct with `omitzero`, so `Text` can still be compared with `==`.
- [x] The library shows the stage and the next date of a planned text.
- [x] Editing a text keeps its place in the plan.

#### E4.3 The rule `backend`
- [x] A new package, `internal/plan`, holds the rule of ADR-6 as pure functions. The current date is a parameter, as in `stats.Options`.
- [x] Table-driven tests cover the rows of ADR-6, a failed review, a late review, a changed date, a past date and no date.
- [x] Saving the session and moving the plan is one write.
- [x] A session moves the plan only if the text is due and the stage is the one the plan asks for. Extra or early practice is saved, but does not move it.
- [x] A late review counts from the day it was done.

#### E4.4 Today `backend` `frontend`
- [x] `GET /api/today` returns the texts that are due, with stage and days late. The rule is not written again in JavaScript.
- [x] The Texts screen opens with a Today panel: days until the interview, and what is due, late ones first. With nothing due, it names the date of the next review.
- [x] Start opens a text in its stage. After saving, the result offers the next one.
- [x] The weekly check appears in Today when seven days have passed, for the levels checked before.

**Touches:** `internal/plan` (new), `internal/store/store.go`, `internal/server/server.go`, `web/js/api.js`, `web/js/texts.js`, `web/js/practice.js`, `web/js/app.js`, `web/index.html`.

**SPEC:** 1.1, 1.5, 2.3, 2.5, 2.6, 4.5.

**Not in this epic:** notifications, calendar export, more than one interview.

**It worked if:** planned texts are recalled better at the first try than texts practised outside the plan.

---

### E5. In your own words

**Objective:** Go from the exact text to the points the user wants to make, typed freely and then said aloud.

**Description:** An interview answer should not sound recited. Two last stages drop the exact text. Key points shows the question and three to five points. Question only shows just the question. The user types freely, compares the result with the saved answer and ticks the points that were covered.

#### E5.1 Key points `backend` `frontend`
- [x] Review has a field "Key points, one per line". It is saved in the text as `points`, one string with line breaks (ADR-1), and counts as an edit in `isDirty` and `savePlan`.
- [x] With an LLM, "Suggest key points" fills the field with three to five lines for the user to edit. It is a new kind, `points`, cleaned like `questions`. Nothing is saved until the user saves.
- [x] The prompt allows only what the text says, and treats the text as data (SPEC 2.8).
- [x] If the answer tells a story, the points follow situation, task, action and result.
- [x] The screen and the privacy section of README say that this sends the answer to the LLM provider.

#### E5.2 Type freely `frontend`
- [x] Both stages use a plain text field with a timer: no locked cursor, no virtual keyboard, no pasting.
- [x] "Done" shows what was typed, the saved answer and the points side by side. The user ticks the points covered.
- [x] The session saves the points as `asked` and `recalled`. What was typed is not saved, sent or logged.

#### E5.3 Two more stages in the plan `backend`
- [x] A text with key points has five stages, and one without has three. Today suggests adding key points to a text that has passed three.
- [x] The five-stage rows of ADR-6 pass as tests.

#### E5.4 Say it aloud `frontend`
- [x] After a pass, the result offers a timer: "Now say it out loud", with 60 to 120 seconds as a guide. The time is saved as `spoken`.
- [x] Afterwards the user can rate how natural it sounded, from 1 to 5.
- [x] No microphone and no recording.

**Touches:** `internal/llm/prompts.go`, `internal/server/generate.go`, `internal/server/server.go` (`putText`), `internal/store/store.go` (`UpdateText`), `internal/plan`, `web/js/review.js`, `web/js/review-panel.js`, `web/js/practice.js`, `web/index.html`, `README.md`.

**SPEC:** 1.2, 1.5, 2.5, 2.6, 2.8, 4.5.

**Not in this epic:** checking the points automatically, speech recognition, several versions of an answer.

**It worked if:** by the day before the interview, every planned answer has been said aloud at least once from the question alone.

---

### E6. Drill without an LLM

**Objective:** Train the weakest keys offline, and show whether it worked.

**Description:** The drill needs an LLM, names no target, and nothing checks later whether the key improved. This epic builds the drill on the page from real words and the user's own sentences, then compares each key before and after.

#### E6.1 Words `frontend`
- [x] `web/js/words.js` holds common English words, at least 15 for each letter. It is written for this project, so there is no licence to clear.
- [x] A test checks the count per letter. The built-in passages are not enough on their own: of about 560 different words, 1 has a z, 4 a q, 5 a j and 8 an x.

#### E6.2 Build the drill `frontend`
- [x] The targets are the two most missed keys and the slowest one, from `/api/stats`. The screen names them.
- [x] The drill has about 20 words that contain the targets, in mixed order, then the two sentences that use them most, from the library or the built-in passages.
- [x] Digits and punctuation are trained in sentences only.
- [x] It works with no LLM and an empty library, and never uses a weekly check text.
- [x] The LLM drill stays as an option.

#### E6.3 Before and after `backend` `frontend`
- [x] Drill sessions, local or from the LLM, save their `targets`, separated by spaces.
- [x] Progress shows each drilled key over the five counted sessions before its last drill and the five after: "p: 9% before, 4% after". Until there are five, it says how many are missing.

#### E6.4 Drill in Today `backend` `frontend`
- [x] Today offers one drill a day, after the reviews, while there is a key above the user's average.

**Touches:** `web/js/words.js` (new), `web/js/drill.js` (new), `web/js/texts.js`, `web/js/progress-panel.js`, `internal/stats/stats.go`, `internal/store/store.go`, `web/index.html`.

**SPEC:** 1.3, 2.5, 2.6, 4.5.

**Not in this epic:** made-up words, pairs of letters.

**It worked if:** most drilled keys are missed less after the drill. If not after ten drills, reopen ADR-2.

---

### E7. Goals and predictions

**Objective:** Give each session one clear target, and show users how well they judge their own memory.

**Description:** A session starts without a target, and easy practice can feel like learning. This epic sets one goal before a full-text session, and asks for a prediction before a recall session.

#### E7.1 One goal per session `frontend` `backend`
- [x] The goal comes from the last five counted sessions of the same level. Below 96% accuracy, it is one more point of accuracy. Otherwise it is two more WPM while keeping 96%.
- [x] There is no goal until that level has three sessions, nor in drills and weekly checks.
- [x] The result says whether the goal was reached, and by how much. The session saves `goalWpm` or `goalAccuracy`.

#### E7.2 Predict, then compare `frontend` `backend`
- [x] Before a recall session the app asks: "How many of the 22 hidden words will you remember?" It can be skipped.
- [x] The result shows the prediction next to the score. The session saves it as `predicted`.
- [x] Progress shows the average difference over the last ten: "You expect 18% more than you remember."

**Touches:** `web/js/practice.js`, `web/js/engine.js`, `web/js/progress-panel.js`, `internal/store/store.go`, `web/index.html`.

**SPEC:** 2.6, 4.5.

**Not in this epic:** daily targets, streaks, points.

**It worked if:** between half and four fifths of the goals are reached, and the difference in E7.2 shrinks. Outside that range, change the step.

### E8. Progress of one text

**Objective:** Show how the user got better at one answer.

**Description:** Progress compares levels, so one answer is lost among the other texts. This epic lets the user look at a single text of the library.

#### E8.1 Choose a text `frontend`
- [x] **Show** in Progress lists the library texts that have sessions, the last practised first. Sessions of older versions match by title.
- [x] With a text chosen, the averages, the chart and the table are of its sessions only. Weak keys, predictions, drills and weekly checks are hidden.
- [x] A line for each stage compares its first session with the latest, and one does the same for saying the answer aloud.

**SPEC:** 4.5.

E9 and E10 get their criteria when they start.

---

### E11. Listen to the text

**Objective:** Hear how a text is pronounced before or after typing it.

**Description:** The app trains typing and memory, but an interview answer is spoken, and the user is learning English. This epic adds one button that reads the text aloud once, with the browser's voice (ADR-8).

#### E11.1 Listen `frontend`
- [x] Practice has a **Listen** button that reads the whole text once, in English. While it reads, the button says **Stop** and stops it.
- [x] The first key typed, Restart, a change of stage and another text all stop the reading.
- [x] Reading changes no metric: the clock still starts at the first key.

#### E11.2 When it is offered `frontend`
- [x] Full text: before typing and in the result.
- [x] A recall stage and the weekly check: only in the result, so that the text is not given away and the check stays comparable. The repeated part follows its stage.
- [x] Code: never.

#### E11.3 Browser, voice and privacy `frontend`
- [x] The browser is checked first. In any browser but Google Chrome the button stays visible but disabled, with "Listen is only available in Google Chrome."
- [x] The voice is Google US English, else another US English voice, else any English voice. Voices that load after the page are picked up.
- [x] In Chrome without an English voice the button is disabled and the reason is shown next to it.
- [x] When the voice is not local, a note next to the button says that the text is sent to the voice's provider to be read.

**Touches:** `web/js/listen.js` (new), `web/js/listen-panel.js` (new), `e2e/listen_test.go` (new), `web/js/practice.js`, `web/index.html`, `web/css/style.css`, `docs/MANUAL.md`.

**SPEC:** 2.2, 2.9, 4.5.

**Not in this epic:** saying each word as it is typed, a slower speed, choosing the voice, a local voice server, Firefox.

**It worked if:** the user keeps listening to new texts after two weeks. If the voice sounds wrong or stops working, reopen ADR-8 and add Kokoro.

---

## 5. Not doing

| Idea | Why not |
|---|---|
| Moving on after an error, without a locked cursor | No study was found that compares the two for learning. The weekly check already gives a stable measure. |
| A full scheduler such as FSRS | ADR-6 |
| Grading answers with the LLM | ADR-5 |
| Speech recognition, video or posture feedback | Heavy for a local app, and Yoodli and Big Interview already do it |
| Made-up words, as in keybr | The goal is real English and the user's own answers |
| Pronunciation in IPA for difficult words | Needs a dictionary inside the binary |
| Saying each word aloud as it is typed | ADR-8: the sound would have to be ready before the word ends, and a word alone can be ambiguous |
| Accounts, rankings, cloud sync | SPEC 1.2 |

## 6. Later

| Idea | Pick it up when |
|---|---|
| Totals per pair of letters | E6.3 shows that drills do not help |
| Which wrong key was pressed | The same |
| When a key or an answer counts as mastered, and how often it slips back | E6 is in use |
| Progress of one kind of text (one text is E8) | E1 has some weeks of data |
| Other versions of an answer, written by the LLM | Answers still sound recited after E5 |
| Export answers as Anki cloze cards | Someone asks for it |
| A local voice (Kokoro) for Listen | Chrome's voice goes away, or the user moves to Firefox (ADR-8) |
| PDF résumé import, native window | From SPEC 5.4 |

## 7. Open questions

- **Pass mark and gaps (ADR-6):** after three weeks of use, check how often each stage is passed at the first try. Raise the 80% if almost every review passes, and lower it if texts get stuck in First letters.
- **Licence:** the repository has no LICENSE file. Without one, nobody else has permission to use or change the code.
- **Weekly check (E1.4):** a fixed text slowly becomes familiar. Decide after about ten checks whether to replace it.

## 8. Evidence

What the design leans on, and how far it carries. No study was found that tests recall by typing, or its effect on a spoken interview.

| Finding | Used in | How well it applies | Source |
|---|---|---|---|
| A week later, readers who tested themselves recalled 61% of a text, against 40% for those who only reread it | E3, E5 | Strong for remembering text | [Roediger and Karpicke, 2006](https://source.washu.edu/2006/03/repeated-testtaking-better-for-retention-than-repeated-studying/) |
| Recalling foreign words teaches more than repeating them after a model | E3 | Good, but tested on single words | [Kang, Gollan and Pashler, 2013](https://link.springer.com/article/10.3758/s13423-013-0450-z) |
| The best gap before a review grows with the time until the test | ADR-6 | Strong for one review. A ladder of several is our own design | [Cepeda and others, 2008](https://pubmed.ncbi.nlm.nih.gov/19076480/) |
| One hour a day taught typing more efficiently than two 2-hour sessions a day | ADR-6 | Good: postmen learning a keyboard, though they typed codes | [Baddeley and Longman, 1978](https://doi.org/10.1080/00140137808931764) |
| Key sequences practised in mixed order look worse during practice and last better | E6.2 | Good for simple sequences, [mixed for complex tasks](https://www.ncbi.nlm.nih.gov/pmc/articles/PMC4069194/) | [Simon and Bjork, 2002](https://bjorklab.psych.ucla.edu/wp-content/uploads/sites/13/2016/07/Simon_RBjork_2002.pdf) |
| The first letter of a word is typed more slowly | E2.2 | Good: about 350 typists copying English text | [Keystroke timing study, OSF](https://osf.io/bdnqr) |
| Doing well during practice can be mistaken for learning | E1.4, E7.2 | Good, general finding | [Bjork and Bjork, UCLA](https://lifesciences.ucla.edu/2021/07/psychology-professors-robert-and-elizabeth-bjork-pioneers-in-memory-and-learning-research) |
| Everyday typists who aim to type fast perform better | E7.1 | Moderate: a correlation, based on interviews | [Keith and Ericsson, 2007](https://www.semanticscholar.org/paper/A-deliberate-practice-account-of-typing-proficiency-Keith-Ericsson/ebf17ff0fbdfd9dbf5f3e88db9ca82266525da51) |
