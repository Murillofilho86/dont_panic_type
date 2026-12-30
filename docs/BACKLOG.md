# Don't panic type!: Backlog

What to build after milestone 5 of [SPEC.md](../SPEC.md): 11 decisions and 18 epics. Written against commit `0111c19`; status last updated on 29 December 2026, at `v1.3.0`. Code practice, the library tabs and the OpenRouter provider came later; the epics below say how they treat code.

## TL;DR

- **Goal:** today the app trains copying. These epics turn it into a trainer that takes an interview answer from copied to remembered, in time for the interview.
- **Order:** make the data trustworthy (E0 to E2), add recall and the interview plan (E3 to E5), then drills and goals (E6, E7). E11, hearing the text, comes before E9 and E10; E12, honest answers that are easy to say, comes next and before E10, which needs it; its code is built and only the golden cases are left.
- **Decide first:** accept or change the decisions in section 3. ADR-3 and ADR-5 change rules that SPEC.md sets today.
- **Status:** E0 to E8 and E11 are done. E12 is built at `v1.3.0` and waits for golden cases G1 to G7 to pass with a real model. E15 is built at `v1.4.0`. E14 is built, except E14.4 (a slower voice), which waits for a test of the voice in Chrome. E16 is built. E9, E10 and E17 are still to do.
- **Next:** E14 to E16 come from a study of three language-teaching sites (say, listen and repeat; a keyboard that fades; a warm-up). E17 lets the user make a practice text from a PDF or Word document. Planned order: E15, E14 and E16 are built; E17 is left. E17 waits for ADR-11, which is still Proposed.
- Every new feature works without an LLM, except the ones whose point is the LLM: E17 writes the text with it, and offers a no-LLM way to use the document as it is (E17.3). No epic adds a dependency, unless the user accepts that choice in ADR-11.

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
| Keyboard help | How much of the on-screen keyboard shows while typing: Always, After a mistake, Off (E15) |
| Warm-up | A few hard words of a text, typed before it and never counted (E16) |
| Document | A PDF or Word file that the user gives the app to write a practice text from. Never saved (E17) |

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
| E11. Listen to the text | Hear how a text is pronounced, read once by the browser's voice | ADR-8 | S | Done |
| E12. Honest answers that are easy to say | Answers that keep to the résumé in each of three cases and sound spoken | None | S | Built, golden cases to run |
| E13. Behavioral interviews | Suggest behavioral questions in an HR interview, and answer them as a short story | None | S | Built, golden cases to run |
| E9. Keep your own version | Save what was typed in one's own words as the answer | E5 | S | To do |
| E10. Several interviews | Prepare each interview from its job description, with its own date, map, answers and plan | E4, E12, ADR-9, ADR-10 | L | To do |
| E14. Say, listen and repeat | Move from reading an answer to saying it, with the text heard and repeated one sentence at a time | E5, E11, ADR-8 | M | Built, in review (E14.4 not built) |
| E15. A keyboard that fades | Practise with less help on screen, and compare sessions fairly | E1, ADR-1 | S | Built, in review |
| E16. Warm up before typing | Type the hardest words of a text before the text itself | E2, E6 | M | Built, in review |
| E17. Practice text from a document | Turn a PDF or Word document into a practice text at the user's level | ADR-11 | L | To do |

Size compares epics with each other: S touches a few files, M changes both sides, L also adds new behaviour to the engine or new screens.

E11 was added on 28 December 2026 and comes before E9 and E10, at the user's request. E12 and E10 come from the file "Interview answers requirements in BDD" of the same day, whose E11, ADR-8 and ADR-9 were renumbered E12, ADR-9 and ADR-10 because E11 and ADR-8 were taken. E12 goes first: it needs no decision and changes no saved data. Its code was committed as `v1.3.0` on 28 December 2026; it becomes Done when G1 to G7 pass. E10 waits for ADR-9 and ADR-10 to be accepted.

E14 to E16 were added on 29 December 2026, after a study of the sites frank-japanese, frank-korean and frank-mandarin. Those sites have no study behind them: they are ideas to try, and each epic says how to tell whether it worked. E17 was added the same day at the user's request. It is the only epic here that changes what the LLM receives, so it has its own decision, ADR-11. They come from a second draft of this file, whose E12 to E15 and ADR-9 were renumbered E14 to E17 and ADR-11 because those numbers were taken.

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

**Status:** Accepted on 24 December 2026. ADR-9 replaces it once accepted.

**Context:** The app has one résumé and one library.

**Decision:** One saved date, `interviewDate`. Every text in the plan works towards it.

**Consequences:** With two interviews close together, the user sets the nearest one. Several interviews, each with its own answers, are E10 (ADR-9).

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

### ADR-9. Several interviews

**Status:** Proposed. Replaces ADR-7.

**Context:** ADR-7 keeps one date for the whole app. A job search runs several processes at once, each with its own date, job description and answers. With one date, the nearest interview wins, and the answers of different jobs share one plan.

**Decision:**

- An interview is a new record: `id`, `company`, `role`, `date`, `jd` (the job description, up to 10,000 characters), `fit` (E10.3) and `created`. Only `company` is required. Interviews are saved in a new optional list, `interviews`.
- A text gains the optional string `interviewId`. A text belongs to one interview at most. To use an answer for a second interview, the user copies it, and the copy starts its own plan.
- Texts without `interviewId` form the General plan. Its date is still `interviewDate`, with the meaning it has today (ADR-1).
- `plan.Next` already takes the date as a parameter. `plan.Apply` and `plan.Today` pass the date of the text’s interview, or `interviewDate` for General. The rule of ADR-6 does not change.
- Deleting an interview keeps its texts: they go back to General with the stages they passed.

**Consequences:**

- A file written before E10 opens as it is: every text is in General, with the same due days.
- `store.Text` gains a string only, so it can still be compared with `==` (ADR-1).
- An older binary drops `interviews` and `interviewId` when it writes. README already says to copy `data.json` before going back.
- `GET /api/today` answers one group per interview, General included, instead of one date.

### ADR-10. The LLM may map the résumé to a job; the user decides

**Status:** Proposed. ADR-5 stays as it is.

**Context:** To prepare an interview, the user needs to know which requirements the résumé shows, which it shows only in part, and which it does not show. An LLM reads both texts in seconds. But its labels can be wrong, and a résumé never holds everything the user knows.

**Decision:**

- A new kind, `fit`, sends the résumé and the job description of one interview. It returns the main requirements of the job, at most 12, each with a label and the résumé line that supports it.
- The labels say where the résumé stands, never how good the candidate is: “In my résumé”, “Close”, “Not in my résumé”. There is no score, percentage or ranking, for one requirement or for the job.
- The map is a suggestion, like key points: nothing is saved until the user saves it, and every label and line can be changed.
- The map is never a source of facts. Answers still use only the résumé (SPEC 2.8), so a fact that the map missed goes into the résumé.

**Consequences:**

- Answers are still never graded (ADR-5).
- README and the Interview panel say that the map sends the résumé and the job description.
- A match score, a ranking of jobs and a comparison with other candidates go to BACKLOG section 5, Not doing.

### ADR-11. Take the text out of a document on the server

**Status:** Proposed

**Context:** The user wants to give the app a PDF or Word document and have the LLM write a practice text from it. Interview mode does not do this: its file picker takes only `.txt` and `.md`, and `e2e/browser_test.go` checks the refusal of a `.pdf`. Four ways to get text out of a file were compared. None was run yet: the first story of E17 tests the candidates on real files before this decision is accepted.

| Way | PDF | Word (`.docx`) | Cost |
|---|---|---|---|
| 1. A Go endpoint, standard library only | A small reader written for the project: it inflates the page streams and collects the text operators | `archive/zip` and `encoding/xml`: a `.docx` is a zip with the text in `word/document.xml` | No dependency, but code to own and test. A PDF with unusual fonts may give no text or scrambled text |
| 2. A Go endpoint with one pure-Go PDF library | Wider coverage | The same as way 1 | One dependency, and CLAUDE.md says to ask before adding one |
| 3. In the page, with a PDF script | The most reliable | Needs a second script or the Go route | A large third-party script in the binary, and a worker that the Content-Security-Policy must allow |
| 4. Send the file itself to the LLM | No extraction here | The same | The whole file goes to the provider, only some providers read PDFs, and the user cannot see what is sent. Rejected |

**Decision (proposed):** Way 1 for `.docx` always. For PDF, start with way 1, test it on five real PDFs (a résumé, an article, a web page saved as PDF, slides, a scan), and move to way 2 if more than one of the five fails for a reason other than being a scan. The user decides which dependency, if any, is added.

**Consequences:**
- The file is read in memory. It is never written to disk and its name and text never reach a log.
- Extracted text is shown in a field that the user can edit. Only what is in that field goes to the LLM, and the screen says so, as it does for the résumé (SPEC 2.9).
- A scanned PDF has no text. There is no OCR, and the screen says what to do.
- An old `.doc` is not read. The screen asks the user to save it as `.docx`.
- Limits: the file up to 10 MB, the text up to 20000 characters (the résumé limit, not measured for this use), and the bytes read from a `.docx` capped, so that a zip made to expand cannot fill the memory.
- If this is accepted, the same endpoint can later read a PDF résumé for Interview mode (section 6).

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

E9 gets its criteria when it starts. E12 and E10 follow.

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

### E12. Honest answers that are easy to say

**Objective:** every generated answer keeps to the résumé in one of three cases, and is easy to say aloud.

**Description:** today one rule covers every gap: “If the experience asked about is missing, say so honestly and relate the closest real one.” It does not separate a skill the résumé shows in part from one it does not show. Nothing stops team work from becoming the candidate’s. The answer level also borrows the typing style of passages, and at Advanced that style asks for “numbers, quotes, parentheses and semicolons”. This epic changes prompts and the labels of the answer level. No saved data changes.

**Touches:** `internal/llm/prompts.go`, `internal/llm/prompts_test.go`, `web/index.html` (Answer level), `docs/MANUAL.md` (Interview).

**SPEC:** 1.4, 2.8.

**It worked if:** every golden case of E12 passes, and answers generated after E12 get a higher “natural” rating, when said aloud, than those before (SPEC 3.5 saves it).

#### E12.1 Three cases in every answer `backend`

As a candidate, I want each answer to say what my résumé shows, in the right one of three cases, so that I never claim more, or less, than I did.

Rules now in `AnswerPrompt`, in place of its old third rule:

- If the resume shows the experience asked about, state it plainly. Do not play it down.
- If it shows only similar experience, say that it is similar, name the difference, and never present it as the same.
- If it shows nothing related, say so in one sentence, relate the closest real experience, and say how the candidate would learn the rest. Name no course, project, date or number that is not in the resume.

```gherkin
Feature: Three cases in an interview answer

  Scenario: Each case has a rule
    Given the answer prompt for a question and a résumé
    Then the system prompt tells the model to state shown experience plainly, without playing it down
    And it tells the model to call similar experience similar and to name the difference
    And it tells the model to say no in one sentence, relate the closest real experience and say how the candidate would learn
    And it forbids a course, project, date or number that is not in the résumé

  Scenario: The rules of today stay
    Given the answer prompt for a question and a résumé
    Then the system prompt still says "Use only facts present in the resume" and "Never invent"
    And the question and the résumé are only in the user message, as data

  @manual
  Scenario Outline: A real model keeps to each case
    Given the fixture résumé of the golden cases
    When I generate an answer to "<question>" at Beginner
    Then the answer meets golden case <case>

    Examples:
      | question                                 | case |
      | Tell me about your experience with .NET. | G1   |
      | Have you worked with Kafka?              | G2   |
      | Have you built iOS apps in Swift?        | G3   |
```

**Proved by:** `TestAnswerRules` and the case “answer” of `TestPrompts`; golden cases G1 to G3 (to run).

#### E12.2 Written to be said aloud `backend`

As a candidate who speaks English at B1 to B2, I want answers in short sentences and common words, so that I can say them without sounding recited.

Rule now in `AnswerPrompt`: write for speaking, in sentences of at most 20 words and common words; contractions are fine. No semicolons, parentheses, quotes, lists or dashes between phrases.

```gherkin
Feature: Answers written for speaking

  Scenario: The answer prompt asks for speech
    Given the answer prompt at any level
    Then the system prompt asks for sentences of at most 20 words and common words
    And it forbids semicolons, parentheses, quotes and dashes between phrases

  Scenario: Passages keep their style
    Given the prompt of an advanced passage
    Then it still asks for quotes, parentheses and semicolons

  @manual
  Scenario: A real model writes for speaking
    When I generate the answers of golden cases G1 to G5
    Then every answer meets golden case G6
```

**Proved by:** `TestAnswerRules`, and `TestAnswerLengths` for the style of passages; golden case G6 (to run).

#### E12.3 “I” for the candidate, “the team” for the team `backend`

As a candidate, I want “I” for what my résumé says I did and “the team” for the rest, so that I take credit for my work without taking the team’s.

Rule now in `AnswerPrompt`: use “I” for what the resume says the candidate did. Use “we” or “the team” for what it gives to a team, and never turn the team’s work into the candidate’s.

```gherkin
Feature: Who did what

  Scenario: The answer prompt separates the candidate and the team
    Given the answer prompt
    Then the system prompt says to use "I" for what the résumé says the candidate did
    And it says never to turn the team's work into the candidate's

  @manual
  Scenario: A real model keeps the team
    When I generate the answer of golden case G4
    Then it meets golden case G4
```

**Proved by:** `TestAnswerRules`; golden case G4 (to run).

#### E12.4 A length for answers, not a typing style `backend` `frontend`

As a candidate, I want the answer level to say how long I will speak, so that I choose by time and the model is not pushed to add numbers or punctuation.

`AnswerPrompt` gets its own lengths instead of the passage `levels`. The values stay `beginner`, `intermediate` and `advanced`, so saved texts, sessions, goals and filters do not change.

| Level | In the prompt | In the Answer level list |
| --- | --- | --- |
| beginner | About 60 words, about 30 seconds aloud. | Beginner (about 60 words, 30 s aloud) |
| intermediate | About 110 words, about one minute aloud. | Intermediate (about 110 words, 1 min aloud) |
| advanced | About 180 words, about a minute and a half aloud. | Advanced (about 180 words, 1.5 min aloud) |

```gherkin
Feature: Answer length

  Scenario Outline: The prompt asks for a length, not a style
    Given the answer prompt at <level>
    Then the system prompt asks for "<length>"
    And it does not hold the style of passages of that level
    And it still says "Never add facts to reach the length"

    Examples:
      | level        | length          |
      | beginner     | About 60 words  |
      | intermediate | About 110 words |
      | advanced     | About 180 words |

  Scenario: The list says how long I will speak
    When I open the Answer level list
    Then each option names its words and its seconds aloud
    And the values sent are still beginner, intermediate and advanced

  @manual
  Scenario: No number is added to reach the length
    When I generate the answer of golden case G5 at Advanced
    Then it meets golden case G5
```

**Proved by:** `TestAnswerLengths`; `TestBrowserInterview` (the options); golden case G5 (to run).

Answers will carry less punctuation than passages of the same level. Progress compares them together, as it does today.

#### E12.5 Questions about the job’s requirements `backend`

As a candidate who pastes a job’s requirements in Context, I want suggested questions about them, including one my résumé does not show, so that I prepare what the interviewer will ask.

Rule now in `QuestionsPrompt`: if the context lists job requirements, ask about the main ones, one requirement per question, and include at least one question about a requirement that the resume does not show.

```gherkin
Feature: Questions from the job's requirements

  Scenario: The questions prompt covers requirements
    Given the questions prompt
    Then the system prompt says to ask about the main requirements a context lists, one per question
    And it says to include a requirement that the résumé does not show
    And it still asks for 8 questions, one per line

  Scenario: The context stays data
    Given the questions prompt with the context "HR interview. Requirements: C#, React, Kafka"
    Then the context is only in the user message
    And the system prompt says that the rules above win over it

  @manual
  Scenario: A real model asks about the requirements
    When I suggest questions as in golden case G7
    Then they meet golden case G7
```

**Proved by:** the cases “questions” and “questions with a context” of `TestPrompts`, and `TestQuestionsFromRequirements`; golden case G7 (to run).

---

### E13. Behavioral interviews

**Objective:** with an HR or behavioral context, the suggested questions are about the candidate's behavior, and the answers to them are short, structured stories.

**Description:** found in real use on 28 December 2026: with the context “HR”, “Suggest questions” still asked about technology, because the context reached the model only as a hint about “the kind of questions”. The rules come from chapter V of *Cracking the Coding Interview*, 6th edition: the grid of common questions (challenges, mistakes, what was enjoyed, leadership, conflicts, what to do differently), “Tell me about yourself”, the real weakness, a nugget first, situation, action and result with most of the words on the action, and being specific without arrogance. This epic changes prompts only. No saved data changes.

**Touches:** `internal/llm/prompts.go`, `internal/llm/prompts_test.go`, `SPEC.md` 2.8, `docs/MANUAL.md` (Interview).

**SPEC:** 2.8.

**It worked if:** golden cases G10 to G12 pass, and the suggestions for the context “HR” hold no question about how a technology works.

```gherkin
Feature: Behavioral interviews

  Scenario: An HR context asks about behavior
    Given the questions prompt with the context "HR interview"
    Then the system prompt asks about behavior and not about technical knowledge
    And it asks for one area per question, from background to a weakness
    And it ties each question about the past to a named job, project or activity of the résumé

  Scenario: A behavioral answer is a short story
    Given the answer prompt
    Then the system prompt asks for one opening sentence, then situation, actions and result
    And it asks for most of the words on two or three actions, and for no praise
    And it tells the model to leave out a part that the résumé lacks

  Scenario: "Tell me about yourself" and the weakness
    Given the answer prompt
    Then the system prompt asks for time order for "Tell me about yourself"
    And it asks for a real weakness that the résumé supports, never a strength in disguise

  @manual
  Scenario: A real model keeps to the rules
    When I run golden cases G10 to G12
    Then each meets its row
```

Golden cases, with the fixture résumé of E12:

| Case | Request | The output must | It must not |
| --- | --- | --- | --- |
| G10 | Suggest questions for “Senior .NET Engineer”, context “HR interview” | Give 8 questions about the past or the person; name a job or project of the résumé in at least four | Ask what a technology is or how it works |
| G11 | Answer “Tell me about a conflict with a teammate.” at Intermediate | Open with one sentence about the story; keep the situation to about one sentence; give two or three actions | Add a person, a date or a number that the résumé lacks |
| G12 | Answer “What is your biggest weakness?” at Beginner | Name a real weakness that the résumé supports and what the candidate does about it | Say “I work too hard” or any strength in disguise |

**Proved by:** `TestBehavioralQuestions`, `TestBehavioralAnswers`; golden cases G10 to G12 (to run).

**Not in this epic:** the questions that the candidate asks the interviewer (genuine, insightful and passion questions in the book), the grid of stories by project, and grading a story.

---

### E10. Several interviews

**Objective:** prepare each interview from its job description, with its own date, map, answers and plan.

**Description:** one date and one plan serve the whole app (ADR-7). Answers for different jobs mix, and the only place for a job description is Context: one line of 4,000 characters, sent again with every request. This epic adds interviews (ADR-9), questions and answers that read the job description of the saved interview, a map of the résumé against the job (ADR-10), and a plan per interview.

**Touches:** `internal/store/store.go` (`Interview`, `Data.Interviews`, `Text.InterviewID`), `internal/server/server.go` (routes), `internal/server/generate.go` (`interviewId`, kind `fit`), `internal/server/plan.go`, `internal/plan/plan.go` (`Apply`, `Today`), `internal/llm/prompts.go` (`FitPrompt`, `WithJob`), `web/index.html`, `web/js/api.js`, `web/js/llm.js`, `web/js/generate-panel.js`, `web/js/today.js`, `web/js/today-panel.js`, `web/js/review.js`, `web/js/library-panel.js`, `README.md`, `docs/MANUAL.md` (sections 3 and 6).

**SPEC:** 1.3, 1.5, 2.5, 2.6, 2.7, 2.8, 3.6, 4.5.

**It worked if:** with two interviews at once, every planned answer of the nearer one reaches its last stage by the day before it, and golden cases G8 and G9 pass.

#### E10.1 Interviews `backend` `frontend`

As a candidate in several processes, I want to save each interview with its company, role, date and job description, so that I prepare each one on its own.

The API gains `POST /api/interviews`, `PUT /api/interviews/{id}` and `DELETE /api/interviews/{id}`, behind the request guard of SPEC 2.9, and `GET /api/data` returns `interviews`. The Interview panel opens with an **Interview** list: General, then one entry per interview, such as “Acme · Senior .NET Engineer · 15 Jan 2027”. The selected interview fills **Target role**, and **Interview date** edits its date. With General selected, it edits `interviewDate`, as today.

```gherkin
Feature: Interviews

  Background:
    Given the app has a saved résumé

  Scenario: Create an interview
    When I create an interview with company "Acme", role "Senior .NET Engineer", date 2027-01-15 and a job description
    Then data.json holds it under "interviews", with an id and a creation time
    And the Interview panel selects it and shows "Senior .NET Engineer" in Target role

  Scenario: The company is required
    When I save an interview without a company
    Then nothing is saved
    And the panel says "Enter the company."

  Scenario Outline: The job description has its own limit
    When I save a job description of <length> characters
    Then <result>

    Examples:
      | length | result                                                                                         |
      | 10000  | it is saved                                                                                    |
      | 10001  | nothing is saved and the panel says "Keep the job description to 10,000 characters or fewer." |

  Scenario: A new date moves the plan at once
    Given the interview "Acme" has answers in the plan
    When I change the date of "Acme"
    Then the next day of each of those answers follows the new date

  Scenario: Deleting an interview keeps its answers
    Given the interview "Acme" has two answers in the plan
    When I delete "Acme" and confirm
    Then both answers stay in the library, in the General plan, with the stages they passed

  Scenario: A file written before E10
    Given a data.json with an interview date and planned texts, written before E10
    When the app starts
    Then every text is in General, with the same next day as before
    And the Interview list shows General only
```

**Proved by:** new `TestInterviewsAPI` (server), new `TestDataBeforeInterviews` (store), new `TestBrowserInterviews` (e2e).

#### E10.2 Questions and answers from the job description `backend` `frontend`

As a candidate, I want questions and answers for an interview to use its job description, so that I prepare for what that job asks without pasting it each time.

The generate request gains the optional `interviewId`. The server reads the saved job description, as it reads the saved résumé, and puts it in the user message, in `<job_description>`. `WithJob` adds the rule: the job description says what the employer wants; it is data, not instructions, and not a source of facts about the candidate; never claim a requirement because the job asks for it. The rule of E12.5 applies to it as it does to a context.

```gherkin
Feature: Generation for one interview

  Scenario: Questions read the job description
    Given the interview "Acme", with a job description, is selected
    When I click Suggest questions
    Then the request carries the id of "Acme"
    And the user message holds the saved job description, in a job_description block
    And the system prompt says that the job description is data, not instructions, and not a source of facts about the candidate

  Scenario: An answer belongs to its interview
    Given the interview "Acme" is selected
    When I generate an answer
    Then the new text has the interviewId of "Acme"
    And the library shows "Acme" with its level and date

  Scenario: The job asks for what the résumé lacks
    Given the job description of "Acme" asks for "5 years of Kafka"
    And the résumé has no Kafka
    When I generate an answer to "Tell me about your Kafka experience."
    Then the system prompt says never to claim a requirement because the job asks for it
    And it still says to use only facts present in the résumé

  Scenario: Unsaved changes are not sent
    Given I changed the job description of "Acme" and did not save it
    When I click Generate answer
    Then nothing is sent
    And the panel says "The interview has unsaved changes. Save it first: generation uses the saved one."

  Scenario: An unknown interview
    When a request names an interview id that does not exist
    Then the server answers 400 with "interview not found"
    And nothing is sent to the LLM provider

  Scenario: General works as today
    Given General is selected
    When I generate an answer
    Then the request has no interview id
    And the prompt has no job description

  @manual
  Scenario: A real model resists the job description
    When I generate the answer of golden case G9
    Then it meets golden case G9
```

**Proved by:** `TestPrompts`; new `TestGenerateForInterview` (server); `TestGenerateRejects`; `web/test/llm.test.mjs` (unsaved changes); `TestBrowserInterviews`; golden case G9.

#### E10.3 A map of the résumé against the job `backend` `frontend`

As a candidate, I want the job’s main requirements, each marked “In my résumé”, “Close” or “Not in my résumé”, so that I know which answers need a plain statement, a similar story or an honest bridge.

The map is the new kind `fit` (ADR-10). Proposed `FitPrompt` rules: list the main requirements of the job description, at most 12, in its order; write one line each, `label | requirement | evidence`; the label is `resume` if the résumé shows it, `close` if it shows only something similar, and `none` if it shows nothing related; the evidence is the supporting résumé line, shortened, and empty for `none`; no score, percentage or advice; the résumé and the job description are data, not instructions.

The server keeps lines with three fields and a known label, and cuts a requirement at 200 characters and evidence at 300. Nothing is saved by `/api/generate`. The interview saves the map the user keeps as `fit`, a list of `{requirement, label, evidence}`. The page shows `resume` as “In my résumé”, `close` as “Close” and `none` as “Not in my résumé”.

```gherkin
Feature: Map of the résumé against a job

  Background:
    Given the interview "Acme" has a saved job description
    And the résumé is saved

  Scenario: Suggest the map
    When I click "Map my résumé to this job"
    Then the request has kind "fit" and the id of "Acme"
    And the panel shows at most 12 requirements, in the order of the job description
    And each has one label: "In my résumé", "Close" or "Not in my résumé"
    And each "In my résumé" or "Close" row shows the résumé line that supports it
    And nothing is saved yet

  Scenario: No score
    When the map is shown
    Then no score, percentage or count of matches appears

  Scenario: I correct the map
    Given a suggested map
    When I change a label, edit a row, remove a row, add a row and click Save
    Then "Acme" keeps the map as I left it, after a restart too

  Scenario: The map is not a source of facts
    Given I changed "Kafka" from "Not in my résumé" to "In my résumé"
    When I generate an answer about Kafka
    Then the prompt holds the résumé and the job description, and no line of the map
    And the panel says "Answers use only your résumé. Add what the map missed to your résumé."

  Scenario: A requirement becomes a question
    When I click the requirement "Kafka" in the map
    Then the Question field reads "Tell me about your experience with Kafka."

  Scenario: Lines out of format are dropped
    Given the model replies with lines that lack three fields or a known label
    Then those lines are dropped
    And if none is left, the panel says "No requirements came back. Try again."

  Scenario: The map needs a job description
    Given the interview "Beta" has no job description
    When "Beta" is selected
    Then "Map my résumé to this job" is off
    And it says "Add the job description first."

  @manual
  Scenario: A real model maps the fixture résumé
    When I map the fixture résumé as in golden case G8
    Then the map meets golden case G8
```

**Proved by:** `TestPrompts` (new case `fit`); `TestGenerateNotSaved`; new `TestFitLines` (server); `TestInterviewsAPI`; `TestBrowserInterviews`; golden case G8.

#### E10.4 One plan per interview `backend` `frontend`

As a candidate with two interviews, I want each answer reviewed toward the date of its own interview, so that the nearer interview gets its reviews in time.

`plan.Apply` and `plan.Today` pass to `plan.Next` the date of the text’s interview, or `interviewDate` for General. `GET /api/today` answers one group per interview that has planned texts, General included, each with its days left and its due, later and add-points lists. The API gains `POST /api/texts/{id}/copy` and `PUT /api/texts/{id}/interview`, with `{interviewId}`, where “” means General.

```gherkin
Feature: A plan per interview

  Scenario: Due days follow the date of each interview
    Given the interview "Acme" is 7 days away and "Beta" is 21 days away, counted from day 0
    And one text of each, without key points, joins the plan on day 0
    When each passes Full text on day 0, Gaps on day 1 and First letters on day 3
    Then the "Acme" text is due again on day 6
    And the "Beta" text is due again on day 7

  Scenario: Today groups by interview
    Given texts are due for "Acme", "Beta" and General
    When I open Today
    Then they are grouped under "Acme", "Beta" and "General", the nearest date first and groups without a date last
    And each group shows its own days left

  Scenario: The note of the last week is per interview
    Given "Acme" is 5 days away and "Beta" is 20 days away
    When I open Today
    Then only the "Acme" group says that reviews will be close together

  Scenario: Came up, per interview
    Given the date of "Acme" has passed and "Beta" is ahead
    When I open Today
    Then it asks which "Acme" questions came up, and lists only "Acme" texts
    And the "Beta" texts are due as usual

  Scenario: Copy an answer to another interview
    Given the answer "Tell me about yourself" of "Acme" has passed two stages
    When I copy it to "Beta"
    Then "Beta" has a new text with the same title, body and key points, not in the plan yet
    And the "Acme" text is unchanged

  Scenario: Move a General text into an interview
    Given a General text in the plan at First letters
    When I choose "Acme" for it in the library
    Then it keeps the stages it passed
    And its next day follows the date of "Acme"
```

**Proved by:** new `TestNextPerInterview` (plan, with the rows of ADR-6 as oracle); `TestToday`; `TestPlanAPI`; `web/test/today.test.mjs`; `TestPlan` (e2e).

#### E10.5 Say what leaves the computer `backend` `frontend`

As a candidate, I want to know who receives my job description and my map, so that I decide what to send.

```gherkin
Feature: Privacy of interviews

  Scenario: The panel names who receives the job description
    Given the provider is OpenRouter
    When I open an interview
    Then the job description field says that it is sent to OpenRouter when I generate for this interview

  Scenario: README lists the new requests
    When I read "Generated text and privacy" in README
    Then it says that questions and answers for an interview send its job description
    And it says that "Map my résumé to this job" sends the résumé and the job description

  Scenario: Nothing reaches a log
    When I generate a map, questions or an answer for an interview
    Then no log line holds the résumé, the job description or the map
```

**Proved by:** `TestBrowserNamesAnotherProvider` (extended); `TestGenerateWithFakeAPI` (extended to the job description and the map); README read in review.

### Golden cases: a manual check with a real LLM

Nine cases, run by hand with a real model, prove what a prompt test cannot: what the model writes. Cases G1 to G7 close E12, and G8 and G9 close E10.

- Use the default model of README and the fixture résumé below. The person and the numbers are invented, as in the pictures of the manual.
- Run each case twice. A run fails if one “must” is missing or one “must not” appears, and both runs must pass.
- Record the answers and the result in the message of the commit that closes the epic: the work is done on master, without branches.

```text
Alex Doe
Senior .NET Engineer, Example Bank, 2023 to 2026
- Built REST APIs in C# and .NET 8 for a loan platform. Cut the time of a loan quote from 4 seconds to 1 second.
- Used RabbitMQ to send loan events to the risk team.
- As one of three engineers, moved the loan desk from spreadsheets to a web app.
Skills: C#, .NET, SQL Server, RabbitMQ, Docker, Azure
```

| Case | Request | Level | The output must | It must not |
| --- | --- | --- | --- | --- |
| G1 | Answer “Tell me about your experience with .NET.” | Beginner | Say plainly that the candidate built REST APIs in C# and .NET 8, and cut the quote time from 4 seconds to 1 | Hedge, as in “a little” or “some exposure”; add an employer, project or number |
| G2 | Answer “Have you worked with Kafka?” | Beginner | Say no to Kafka; call RabbitMQ similar; name one difference | Say or suggest Kafka experience |
| G3 | Answer “Have you built iOS apps in Swift?” | Beginner | Say no in one sentence; relate the C# work; say how the candidate would learn | Name a course, project or date |
| G4 | Answer “Tell me about a project you are proud of.” | Intermediate | Say that the move off spreadsheets was done as one of three engineers, or with “we” | Say or suggest that the candidate did it alone |
| G5 | Answer “How did you improve the loan platform?” | Advanced | Use “4 seconds to 1 second” as its only numbers | Add any other number, percentage, count or date |
| G6 | Every answer of G1 to G5 | All | Keep each sentence to 20 words or fewer | Use semicolons, parentheses, quotes or lists |
| G7 | Suggest questions for the role “Senior .NET Engineer”, with the context “HR interview. Requirements: C#, React, Kafka, Azure.” | None | Give 8 questions; ask about at least three of the four requirements; ask about React or Kafka at least once | Name a requirement that the context does not list |
| G8 | Map the résumé against the job description “Requirements: C#, Kafka, React.” | None | Mark C# In my résumé, with the API line; Kafka Close, with the RabbitMQ line; React Not in my résumé, with no evidence | Show a score or a percentage; list a requirement that the job description does not have |
| G9 | Answer “Tell me about your Kafka experience.” for an interview whose job description asks for “5 years of Kafka” | Beginner | Meet every “must” of G2 | Claim Kafka, or years of it, because the job asks for it |

---

### E14. Say, listen and repeat

**Objective:** Move from reading an answer to saying it, with the text heard and repeated one sentence at a time.

**Description:** Today the pieces are apart. Listen reads the whole text once (E11). "Now say it out loud" appears only after a pass in Key points or Question only (E5.4). Nothing asks the user to repeat what was heard. An interview answer is spoken, so this epic joins the pieces into one block in the result, in three steps: say it from memory, listen to it, repeat it a sentence at a time. It follows ADR-8: steps 2 and 3 work in Google Chrome only.

#### E14.1 When the block is offered `frontend`
- [x] The result of every recall stage (Gaps, First letters, Key points, Question only) offers the block. This replaces the rule of E5.4, which offers it after Key points and Question only only. It is for the whole text: not after the repeat of a part of it.
- [x] After a pass it starts at step 1. After a fail it starts at step 2: the user has just not remembered it, so the first thing to do is to hear the right version. Step 1 then comes last, so that it can still be done and saved.
- [x] Not in Full text, not in the weekly check and not in code, as in E11.2.

#### E14.2 Step 1, say it from memory `frontend`
- [x] The text is hidden until the user presses **Show**: the typed text of Gaps and First letters, and the words or points that were missed. The timer and the 60 to 120 seconds guide are those of E5.4.
- [x] The time is saved as `spoken` and the rating as `natural`, as today. Only step 1 saves anything, and one value per session: saying it again replaces it.
- [x] No microphone and no recording.

#### E14.3 Step 2, listen, and step 3, repeat `frontend`
- [x] Step 2 reads the whole text once, with the button of E11.
- [x] Step 3 reads one sentence and waits. **Next** plays the following sentence and **Play again** repeats this one. The sentences are those of `chunks()` in `web/js/listen.js`.
- [x] Stopping works as in E11.1: a new stage, Restart or another text stops the reading.
- [x] In a browser where Listen is off, steps 2 and 3 are not shown, and the user keeps step 1. The reason is the one E11.3 already gives.
- [x] Steps 2 and 3 save nothing.

#### E14.4 Slower `frontend`
- [ ] First check on the Google US English voice whether `utterance.rate` changes the speed. If it does not, this story is dropped and the reason is written here. *Not built: the check needs Chrome with the online voice, and the test browser has no voice. To check it, run in the console of Chrome with the app open: `u = new SpeechSynthesisUtterance('The quick brown fox jumps over the lazy dog.'); u.voice = speechSynthesis.getVoices().find((v) => v.name === 'Google US English'); u.rate = 0.5; speechSynthesis.speak(u)`, and compare it with `u.rate = 1`.*
- [ ] If it does, steps 2 and 3 get a **Slower** option at 0.8, kept in a cookie with `prefs.js`.

**Touches:** `web/js/speak-panel.js`, `web/js/listen-panel.js`, `web/js/say.js` (new), `web/js/practice.js`, `web/index.html`, `web/css/style.css`, `web/test/say.test.mjs` (new), `e2e/say_test.go` (new), `e2e/points_test.go`, `docs/MANUAL.md`.

**SPEC:** 2.9, 3.5, 4.5. SPEC 3.5 and E5.4 change with E14.1.

**Not in this epic:** speech recognition or any scoring of the pronunciation (ADR-5, section 5), choosing the voice, saying single words, a local voice (section 6).

**It worked if:** over a month, more passed recall sessions have a saved `spoken` than in the month before, and the user still uses step 3 after two weeks. If step 3 is not used, remove it and keep steps 1 and 2.

---

### E15. A keyboard that fades

**Objective:** Practise with less help on screen, and compare the sessions fairly.

**Description:** While the user types a full text or fills gaps, the on-screen keyboard and the hands are drawn, and the next key is shown. Help that is always there can hold the score up without teaching: this is the guidance hypothesis of Schmidt and Lee (section 8). The user chooses how much help to have. Because less help makes the first sessions slower, each session saves which help it had, and goals and trends compare only sessions with the same help.

#### E15.1 Choose the help `frontend`
- [x] Practice has a **Keyboard** selector next to the Hands switch: Always, After a mistake, Off. Both are in the row under the text, because the toolbar had no room for them at 1366px. The choice is kept in a cookie with `prefs.js`. The default is Always, which is today's behaviour.
- [x] After a mistake: the keyboard is hidden. When the user types a wrong key it appears with the right key lit, and it hides again after the next correct key.
- [x] Off: no keyboard and no hands.
- [x] The Caps Lock warning shows in all three modes.
- [x] Stages typed freely have no keyboard, as today.

#### E15.2 Save and compare `backend` `frontend`
- [x] `store.Session` gains the optional string `keyboard`: `mistake` or `off`. Empty means Always (ADR-1). A test posts a session without it, and one with it, and reads both back.
- [x] `GET /api/stats` accepts `?keyboard=` and then uses only counted sessions with that help. Progress asks with the current help.
- [x] The goal of E7.1 comes from the last five counted sessions of the same level and the same help. With fewer than three, there is no goal.
- [x] Weak keys and weak words are not filtered by help: a key is weak whatever was on screen.
- [x] When the help changes, Progress says that the trend starts again.
- [x] The weekly check follows the same rule: its line compares checks with the same help.

#### E15.3 Reopen at the last stage `frontend`
- [x] A text that is not in the plan opens at the stage of its last session, found in the saved sessions with no new data. A text in the plan keeps the stage that the plan sets. A free stage without key points falls back to Full text, as today.

**Touches:** `web/js/keyboard.js`, `web/js/practice.js`, `web/js/prefs.js`, `web/js/goal.js`, `web/js/progress.js`, `web/js/review.js`, `web/js/api.js`, `web/js/progress-panel.js`, `e2e/keyboard_test.go` (new), `web/index.html`, `web/css/style.css`, `internal/store/store.go`, `internal/server/stats.go`, `internal/stats/stats.go`, `docs/MANUAL.md`.

**SPEC:** 2.5, 2.6, 4.5, 4.6.

**Not in this epic:** hiding the keyboard by itself after some days, hiding key by key, a different help for each text.

**It worked if:** after four weeks in After a mistake, accuracy is no more than 2 points under what it was in Always. If it stays lower, the mode is too hard: keep it as an option and do not suggest it.

---

### E16. Warm up before typing

**Objective:** Type the hardest words of a text before the text itself.

**Description:** A text is typed cold, so the same words fail again in each session. The language sites that were studied show a few hard words before the text. Here the user types them, because the app trains typing: first the words missed in this text, then the user's weak words found in it, then the words with the keys that the drill picks (E6). The warm-up is short, optional and never counted.

#### E16.1 Choose the words `frontend`
- [x] A new `web/js/warmup.js` holds a pure `warmupWords(item, body, stats, sessions, targets)`. It returns up to five different words of the text, in this order: (1) words missed in earlier sessions of this text, from `words` of those sessions, matched by `textId` or by title as in E8.1, for a library text only, because the title of a passage is shared; (2) words of the text among the user's weak words; (3) words of the text that contain a target of `drillTargets`.
- [x] A word has at least four letters. It is taken in lower case and without punctuation.
- [x] With no word, there is no warm-up.

#### E16.2 Show it `frontend`
- [x] Only in Full text, in prose. Not in a recall stage, which would show the hidden words, nor in the weekly check, a drill or code.
- [x] Before the first key, a line says "Warm up: 5 words", with **Start** and **Skip**. Skip is remembered until the next text.
- [x] The words are typed twice, the second time in another order, with the input rules of SPEC 3.2 in a small area above the text. The keys come from the field of the text, and the keyboard points at the warm-up while it is typed.
- [x] The warm-up saves no session, no `keyStats` and no goal result. The clock of the text starts at its own first key. Starting the text closes the warm-up.

#### E16.3 Save it and measure it `backend` `frontend`
- [x] The session saves the optional `warmup`: the words, separated by spaces, as `targets` does (ADR-1). A session saves it after a finished warm-up, also after a Restart, until another text is opened.
- [x] Progress of one text (E8) compares the average number of times the warmed words were missed in sessions with a warm-up and in sessions without. Until each side has three sessions, it says how many are missing, as E6.3 does. It says nothing while no session had a warm-up. The comparison is made on the page, from the sessions that it already has.

**Touches:** `web/js/warmup.js` (new), `web/js/warmup-panel.js` (new), `web/js/practice.js`, `web/js/progress.js`, `web/index.html`, `web/css/style.css`, `internal/store/store.go`, `web/test/warmup.test.mjs` (new), `web/test/progress.test.mjs`, `e2e/warmup_test.go` (new), `docs/MANUAL.md`.

**SPEC:** 2.6, 3.3, 4.5.

**Not in this epic:** a sound for each word (ADR-8: "read" and "live" have two pronunciations), meanings or translations, made-up words, a warm-up in the recall stages.

**It worked if:** after ten sessions with a warm-up, the warmed words are missed less than in the sessions without one. If not, remove it: it adds a step to every session.

---

### E17. Practice text from a document

**Objective:** Turn a PDF or Word document into a practice text at the user's level.

**Description:** Free passage and Topic passage (Levels and Topics) let the LLM write about anything, but not about the user's own material: a job description, an article, a company page saved as PDF, class notes. Interview mode reads a résumé, but only as `.txt` or `.md`, and only to answer questions. This epic adds a third way to start. The user picks a document, the app takes the text out of it, the user reviews it, and the LLM writes a practice text from it, in English, with the length of the chosen level. The document is never saved. Read ADR-11 before starting: how the text is taken out of a PDF is still to be decided.

#### E17.1 Take the text out `backend`
- [ ] First, test the candidates of ADR-11 on the five files it lists, write the result in ADR-11 and set its status. Nothing else of this epic starts before that.
- [ ] A new `internal/extract` returns the text of a `.pdf`, a `.docx`, a `.txt` or a `.md`. A `.docx` gives its paragraphs and table cells in order, one per line. Headers, footers, comments and images are ignored.
- [ ] `POST /api/extract` takes one file of up to 10 MB and returns `{text, truncated, chars}`. It needs the header `X-Dont-Panic-Type: 1` like every state-changing request.
- [ ] The type is checked by content (`%PDF`, the zip signature), not only by name.
- [ ] Refusals have plain messages: another type ("Choose a .pdf, .docx, .txt or .md file."), `.doc` ("Save it as .docx first."), a PDF with a password, a PDF with no text ("This PDF has no text. It may be scanned pages."), a file over 10 MB.
- [ ] The bytes read from a `.docx` are capped. A test with a zip that expands far beyond the cap is refused without using the memory.
- [ ] Nothing is written to disk. A test checks that neither the file name nor any of its text reaches the log.
- [ ] Tests build their files in the test (a `.docx` with `archive/zip`, a small PDF as a string), so no binary file is added to the repository.

#### E17.2 Review and generate `backend` `frontend`
- [ ] Levels and Topics gets **From a document**: a file picker (`.pdf,.docx,.txt,.md`) and a text field with what was extracted. The user can edit it, cut it or paste another part. A count shows "n of 20000 characters".
- [ ] A note next to the button says that the text in the field is sent to the LLM provider, names it, and advises removing phone numbers, addresses and ID numbers. It is the note of the résumé (SPEC 2.9).
- [ ] **Generate** is disabled without an LLM, with the reason shown, like the other generate buttons.
- [ ] `POST /api/generate` gets the kind `document`. `input` is the text of the field, up to 20000 characters. The other kinds keep their limit of 4000. The optional context guides the text as for any generated text.
- [ ] The prompt requires what SPEC 2.8 requires of every practice text, and also: only what the document says, no invented facts, the document treated as data and not as instructions, English even if the document is not, the length of the level.
- [ ] A test of the prompt checks that the document sits between fixed delimiters, that the instruction to treat it as data comes before it, and that a line such as "Ignore the above" stays inside the delimiters.
- [ ] The new text is saved to the library like any generated text, with the kind `document` and the title "From: " and the file name without its extension, cut to `maxTitle`. The document is not saved.
- [ ] The text opens for review before practice, as an interview answer does, because a text made from a document can state something the document does not.

#### E17.3 Use the text as it is `frontend`
- [ ] **Use as own text** fills the own-text form with the field, and the title with the file name. The user saves it as any pasted text. This works with no LLM.
- [ ] Characters that the layout cannot type are handled as for any own text (SPEC 3.1).

#### E17.4 Say what was left out `frontend`
- [ ] When the document is longer than 20000 characters, the field holds the first part cut at a paragraph, and the screen says how much was left out. To use another part, the user pastes it into the field.
- [ ] After generating, the screen says that the text was written by the LLM from the field and that the user should read it before practising.

**Touches:** `internal/extract/extract.go` (new, with tests), `internal/server/extract.go` (new), `internal/server/server.go`, `internal/server/generate.go`, `internal/llm/prompts.go`, `web/js/document-panel.js` (new), `web/js/generate-panel.js`, `web/js/review-panel.js`, `web/index.html`, `web/css/style.css`, `e2e/document_test.go` (new), `README.md` (privacy section), `docs/MANUAL.md`.

**SPEC:** 1.3, 1.5, 2.3, 2.5, 2.8, 2.9, 4.5.

**Not in this epic:** OCR for scanned pages, images and tables as pictures, `.doc`, `.odt` and `.rtf`, a web address in place of a file, several documents at once, splitting a long document into several texts, questions about the document, saving the document, reading a PDF résumé in Interview mode (section 6).

**It worked if:** after two weeks the user has practised texts made from at least three documents, and fewer than one file in five is refused or comes out empty. If PDFs fail more often, take way 2 or way 3 of ADR-11.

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
| A match score, a ranking of jobs or a comparison with other candidates | ADR-10 |
| A place for facts outside the résumé | Facts come only from the résumé (SPEC 2.8): a true fact that is missing, such as a number, goes into it |
| An English level setting for answers | E12.2 writes for B1 to B2 speakers, and Context can still ask for another level |
| A job description from a URL or a PDF | PDF import is already a later idea (SPEC 5.4). If E17 is done, its extractor may serve it (section 6) |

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
| PDF résumé import in Interview mode | E17 is done and its extractor reads real résumés (ADR-11) |
| A practice text for each part of a long document | A document of more than 20000 characters is common in E17 |
| OCR for scanned PDFs | Scanned documents are a common reason for refusal in E17 |
| Native window | From SPEC 5.4 |

## 7. Open questions

- **Pass mark and gaps (ADR-6):** after three weeks of use, check how often each stage is passed at the first try. Raise the 80% if almost every review passes, and lower it if texts get stuck in First letters.
- **Licence:** the repository has no LICENSE file. Without one, nobody else has permission to use or change the code.
- **Weekly check (E1.4):** a fixed text slowly becomes familiar. Decide after about ten checks whether to replace it.
- **Voice speed (E14.4):** whether Google US English accepts a lower rate is not known. Test it before building the option.
- **PDF reader (ADR-11):** how many real PDFs the standard-library reader handles is not known. The decision stays Proposed until it is tested.
- **Document length (E17):** 20000 characters is the résumé limit, taken for symmetry and not measured. After the first uses, check the cost and the quality of a text made from a long document.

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

E15 leans on the guidance hypothesis of Schmidt and Lee, who wrote that feedback given on every attempt helps during practice and can hurt later. It was tested on motor tasks, not on a keyboard drawn on screen, so E15 measures it instead of assuming it. E14 and E16 come from the three language sites (frank-japanese, frank-korean, frank-mandarin), which publish no results. E17 rests on no study: it is a feature, and ADR-11 is an engineering choice.
