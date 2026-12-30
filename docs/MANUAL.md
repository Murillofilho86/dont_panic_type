# Don't panic type!: User manual

Practise typing in English with texts that matter to you: interview answers written from your résumé, topics you choose, blocks of code, or anything you paste.

The people, texts and numbers in the pictures are invented.

1. [Start the app](#1-start-the-app)
2. [Connect an LLM (optional)](#2-connect-an-llm-optional)
3. [Choose or generate a text](#3-choose-or-generate-a-text)
4. [Find a text again: the library](#4-find-a-text-again-the-library)
5. [Practise](#5-practise)
6. [Prepare for your interview](#6-prepare-for-your-interview)
7. [Follow your progress](#7-follow-your-progress)
8. [Your data](#8-your-data)
9. [When something goes wrong](#9-when-something-goes-wrong)

## 1. Start the app

In the project directory:

```sh
make run
```

This builds the app, starts it and opens your browser. Use Google Chrome if you want to hear texts read aloud: **Listen** works only there. The address is also printed in the terminal, usually `http://127.0.0.1:7777`. If that port is busy, the app picks another one.

Press Ctrl+C in the terminal to stop the app. Everything you saved is there the next time.

**The quickest first try:** on the Texts screen, choose a level, click **Practice built-in passage** and start typing. It needs no account and no internet.

## 2. Connect an LLM (optional)

The buttons with a purple outline ask a language model (LLM) to write something. They need a key from a provider, such as Claude or OpenRouter. Everything else works without one.

1. Create a key on the site of the provider.
2. Create a file named `.env` in the project directory, with your key:

   ```sh
   LLM_API_KEY=your-key
   ```

3. Make the file private with `chmod 600 .env`, then stop the app and run `make run` again.

The app recognises the provider by the format of the key. To choose the model, or to use another provider, see [Choosing the LLM](../README.md#choosing-the-llm).

## 3. Choose or generate a text

The **Texts** screen has a panel for each kind of practice. Whatever you generate is saved to the library and opens in **Review**.

![The Texts screen, with an interview answer open in Review](images/texts.png)

### Levels & Topics

Choose a **Level** first. It sets the length and the difficulty of every text of this panel.

| Button | What you get |
|---|---|
| Practice built-in passage | A passage that comes with the app. It opens in Practice at once. |
| Weekly check | The same text every time, one for each level. It measures your progress, so it can be typed once a week. A note says when the next one is. |
| Generate free passage | A new passage on any subject |
| Generate topic passage | A passage about the **Topic** you type |
| Practice drill | Common words and sentences with the two keys you miss most and the slowest one. It is built in the app, with no LLM, and opens in Practice at once. |
| Generate drill | A passage full of the keys and words you miss most, written by the LLM |

Both drills need a few sessions with errors first. The title of a practice drill names its keys, such as "Drill: p x b". The words are chosen again each time, and the sentences come from your library or from the built-in passages.

**Context** is optional. It says what the practice is for, such as "a client meeting", and guides the subject and the vocabulary.

### Code

1. Type a **Language**, or pick one from the list. Any language works.
2. If you like, add a **Context**: a problem, such as "LeetCode: two sum", or a situation, such as "Live coding interview".
3. Choose the **Code level**: about 8, 15 or 30 lines.
4. Click **Generate code**.

You get the solution and a line or two that use it, without the rest of the program: no imports and no `Main`.

To type a solution you wrote, for LeetCode or NeetCode for example, see [Type your own code](#type-your-own-code).

### Interview

1. Paste your résumé, or load a `.txt` or `.md` file, and click **Save résumé**. Take out your phone number, address and ID numbers first: the résumé is sent to the provider named in the panel.
2. Add a **Context**, such as "Technical interview" or "HR interview". You can also paste the requirements of the job: **Suggest questions** then asks about the main ones, and includes one that your résumé does not show. With "HR interview", "Behavioral" or "Culture fit" as the context, the suggestions ask about you and not about technology: a challenge, a mistake, a conflict, leadership, a weakness. Each one is about a job or project of your résumé.
3. Type a **Question**. Or fill in the **Target role**, click **Suggest questions** and click the one you want.
4. Choose the **Answer level** and click **Generate answer**. The level is how long you will speak: about 30 seconds, 1 minute or 1.5 minutes.

The answer is written in the first person, from your résumé, to be said aloud: short sentences and common words. It keeps to what your résumé shows:

- If the résumé shows the experience, the answer says so plainly.
- If it shows something similar, the answer says that it is similar and names the difference.
- If it shows nothing related, the answer says so in one sentence, relates your closest experience and says how you would learn the rest.

For a question about your past, such as "Tell me about a conflict", the answer starts with one sentence that says what the story is about, then gives the situation, what you did and the result. The situation and the result are short and most of the words go to what you did. If your résumé lacks a part of the story, the answer leaves it out and does not make it up: add that part to the résumé, or to the answer in Review. "Tell me about yourself" goes in time order, and a weakness is a real one that your résumé supports.

It says "I" for what you did, and "we" or "the team" for what your résumé gives to a team. Check it in Review before you learn it: a language model can get facts wrong, and a fact that your résumé lacks belongs in the résumé, not in the answer.

### Review: edit, or bring your own text

- Change the title or the text, then click **Save** to update the library, or **Practice** to type it.
- To use your own text, click **New text**, paste it and give it a title. Click **Save** if you want to keep it.
- If a text is generated while Review has unsaved changes, your changes stay. The new text waits behind **Open it in Review**.

Your own texts are typed as one paragraph, without line breaks, unless you mark them as code.

**Key points** are the three to five things you want to say, one per line. They open the last two stages of [learning a text](#say-it-in-your-own-words). Write them yourself, or click **Suggest key points**, which sends the text to your LLM provider. Edit what comes back, then click **Save**.

#### Type your own code

1. In Review, click **New text** and paste your solution.
2. Tick **Code: keep the lines and the indentation**.
3. Give it a title, such as "NeetCode: contains duplicate", and click **Save** to keep it, or **Practice** to type it at once.

![Review, with a pasted solution marked as code](images/own-code.png)

A solution that you saved before without the mark still has its lines: open it with **Review**, tick **Code** and save. No LLM is needed, and your code never leaves your computer.

## 4. Find a text again: the library

The library is at the bottom of the Texts screen, with a tab for each kind of text. The number on a tab says how many texts it holds, and a kind without texts has no tab. When you save or generate a text, its tab opens.

![The library, with a tab for each kind of text and the page controls](images/library.png)

The newest texts come first, each with its level, context and date. Texts saved by older versions of the app have no date.

A text you have not practiced yet has a border in the highlight color (blue in the default theme) and says **Not practiced yet**. The mark goes away once you finish a session with it, in any stage.

A tab with more than 10 texts is shown in pages. Use **Previous** and **Next** to move, and **Texts per page** to see 10, 25 or 50 at a time. The app remembers your choice.

**Practice** opens a text for typing, **Review** opens it for editing, **Delete** removes it after asking you, and **Add to plan** puts it in the [interview plan](#6-prepare-for-your-interview). Practising a saved text again needs no LLM.

## 5. Practise

Start typing: the clock starts with your first key.

![The Practice screen, with the question above the text and the space bar lit](images/practice.png)

- **The cursor waits for the right key.** After a mistake, type the correct character. There is no need for Backspace.
- **Colors:** green is correct, yellow is a character you missed first and then corrected, and red is the current mistake.
- **The keyboard** lights the next key, and the hands show which finger to use. Turn the hands off with **Hands**.
- **Keyboard** (under the text) chooses how much help you get. **Always** shows the keyboard all the time. **After a mistake** hides it until you type a wrong key, then shows the right key and hides it again at the next right one. **Off** has no keyboard and no hands. Help that is always there can hold your score up without teaching you, so try less of it when you are ready. Changing it while you type starts the text again.
- **Goals and Progress compare like with like.** A goal comes from your sessions with the same keyboard help, and Progress averages, charts and trends only the sessions typed with the help you have chosen now. When you change it, a note on Progress says how many sessions were left out, and the trend starts again. Weak keys cover all your sessions: a key is weak whatever was on screen.
- **A text you practised before** opens at the stage of its last session. A text in your plan keeps the stage the plan asks for.
- **Layout** is detected from your system. If it is wrong, choose US, US International or ABNT2.
- **Dead keys:** on a layout with accents, characters such as `'` may need the key and then Space. A hint appears when that is so.
- **Caps Lock:** a notice appears below the text while it is on.
- **Warm-up:** before a full text, **Warm up: 5 words** can appear above it. They are the hardest words of that text for you: the ones you missed in earlier sessions of it, then your weak words that it has, then words with the keys that the drill trains. Click **Start** and type them twice, the second time in the opposite order, or click **Skip**, which lasts until you open another text. You can also just start the text. A warm-up is never counted: it saves no speed or goal. It is offered only in Full text, for prose, and not in the weekly check or in a drill. Once three sessions with a warm-up and three without are saved, **Progress** of that text says how often the warmed words were missed with it and without it.
- **Restart** goes back to the beginning.
- **Listen** reads the whole text aloud once, so that you hear how it is pronounced. Click it again to stop; your first key stops it too, and the clock still starts with that key. In a recall stage and in the weekly check it waits for the result, so that it does not give the text away. Code is never read.
- If the text goes dim and a warning appears, click on it to go on typing.

| Number | Meaning |
|---|---|
| WPM | Words per minute, where a word is 5 correct characters. A pause counts as 5 seconds at most. |
| Accuracy | Correct keys, out of all the keys you typed |
| Progress | How much of the text is done |
| Errors | Mistakes. If you skip a letter and type on, all the wrong keys count as one. |

### One goal at a time

Before a full text, a goal may appear below it, such as **Goal: 95.4% accuracy**. It comes from your last five sessions of the same level, or of code. While your accuracy is under 96%, the goal is one point higher. After that, it is two WPM faster while keeping 96%. The result says whether you reached it, and by how much.

There is no goal until a level has three sessions, nor in a drill, a weekly check or prose you wrote yourself, which has no level.

### Typing code

![Code practice, with the cursor asking for Enter at the end of a line](images/code.png)

Press **Enter** at the end of each line, when the cursor shows it. The indentation of the next line is filled in for you, as in an editor, and does not count in your speed.

### Learn a text by heart

Typing a text ten times does not mean you remember it. Once you know what it says, choose a stage in **Text**, above the text. Changing it starts the text again.

| Text | What you see |
|---|---|
| Full text | Everything. A text always opens like this. |
| Gaps | About one word in five is hidden, and others each time |
| First letters | Only the first letter of each word, with the punctuation |

![First letters, with the words still to remember as underscores](images/recall.png)

Each `_` is a hidden letter. The keyboard and the hands rest while the next letter is hidden, so they do not give it away. After two wrong keys in a hidden word, the word appears: type it and go on.

Before you start, the app asks how many of the hidden words you will remember. Type a number and press **Enter**, or press **Esc** to skip.

At the end you see how many words you recalled, next to your guess, instead of your speed, and the ones that had to be shown. **Repeat the sentences with these words** starts only those sentences, or those lines of code, with only those words hidden. **Restart** goes back to the whole text.

These sessions appear in the table of **Progress**, but they do not change your averages: remembering takes time, and that says nothing about your typing. The weekly check is always the full text.

### Say it in your own words

An interview answer should not sound recited. A text with [key points](#review-edit-or-bring-your-own-text) has two more stages:

| Text | What you see |
|---|---|
| Key points | The question and your points |
| Question only | The question |

First you say how many of the points you will cover, or skip the question. You type freely, with a clock and no keyboard on screen, and click **Done**. Then you see what you typed beside the saved answer: tick the points you covered and click **Save result**. You pass with 80% of them.

![The comparison, with the points to tick](images/compare.png)

What you type here is not saved or sent anywhere.

### Say it out loud

After any recall stage (Gaps, First letters, Key points or Question only), the result offers **Say it out loud**, in three steps. The text stays hidden until you click **Show the text**.

1. **Say it from memory.** Click **Start speaking**, say the text or the answer, and click **Stop**. Aim for 60 to 120 seconds. Then rate how natural it sounded, from 1 (recited) to 5. Nothing is recorded: only the time and the rating are saved, and **Progress** shows them.
2. **Listen to it.** Plays the whole text once.
3. **Repeat it a sentence at a time.** **Start** plays the first sentence and waits. Say it, then click **Next sentence**, or **Play again** to hear the same one.

If you did not pass, the steps start at 2, so that you hear the right version first, and step 1 comes last. Steps 2 and 3 work only in Google Chrome, like **Listen**, and save nothing. Tick **Slower** to hear them at a lower speed, which the app remembers; if you hear no difference, your voice ignores the setting. The block is not offered in Full text, in the weekly check or in code.

### The result

At the end of a full text you see your speed, accuracy and time, with the keys and words you missed. The session is saved by itself.

![The result of a session, with a comment from the instructor](images/result.png)

**Instructor comment** asks the LLM for advice. Only the numbers and the keys and words you missed are sent, never the text or your résumé.

## 6. Prepare for your interview

If you have an interview date, the app can bring each answer back on the right day, so you still remember it when it counts.

1. In the **Interview** panel, set the **Interview date** and click **Save date**.
2. In the library, click **Add to plan** on each answer you want to learn.
3. Open the app each day and look at **Today**, at the top of the Texts screen.

![The Today panel, with the days left and the answers to review](images/today.png)

**Start** opens a text in the stage it has reached, and the result says when it comes back and offers the next one.

| Stage | You pass it with | Then it comes back |
|---|---|---|
| Full text | typing it to the end | after 1 day |
| Gaps | 80% of the hidden words | after 2 days |
| First letters | 80% of the hidden words | after 4 days |
| Key points | 80% of the points | after 7 days |
| Question only | 80% of the points | after 14 days |

The last two need [key points](#say-it-in-your-own-words). Without them a text stays at First letters, and **Today** suggests adding them.

- Only a text that is due, in the stage **Today** asks for, moves forward. You can practise anything else as often as you like.
- If you do not pass, the same stage comes back the next day.
- When the interview is close, the reviews come closer together, and the last one falls on the day before. With less than a week, one or two sessions of 15 minutes a day work well.
- **Today** also reminds you of your weekly check.
- After the reviews, **Today** offers one drill a day while some key is above your average.
- After the date, **Today** asks which questions came up. The library marks them, for next time.

Removing a text from the plan keeps the stages it passed. Without a date, the plan works too, with the days in the table.

## 7. Follow your progress

The **Progress** screen shows your averages, how the last 7 days compare with the 7 days before, a chart of your last 30 sessions, your weak spots, your weekly checks, and every session. Point at the chart to read one session, or click it and use the left and right arrow keys.

The list of sessions shows the newest first. With more than 10, it is split into pages: choose 10, 25 or 50 in **Sessions per page**, and use **Previous** and **Next**.

**Show** chooses what is compared. It opens on the level you practised last.

| Show | What it compares |
|---|---|
| Beginner, Intermediate, Advanced | Texts of that level, without code |
| Code | All code, generated or your own |
| All levels | All texts without code, including your own, which have no level. There is no 7-day comparison, because texts of different levels do not compare. |

Drills are never compared: they are made of your most difficult keys. **All sessions**, **Total time** and the two tables always cover everything.

To see how one answer went, choose it under **One text**, at the end of the same list. The averages, the chart and the table then cover only its sessions, and a line for each stage compares the first one with the latest, such as "Full text (3 sessions): from 41 WPM at 92.4% to 57 WPM at 99%".

The **weekly checks** are the best sign of progress, because you always type the same text. Sessions from older versions of the app have no level, so they appear only under **All levels**.

![The Progress screen, with the averages, the chart, the weak keys and the list of sessions](images/progress.png)

The three lists come from the last 20 sessions of what is shown:

| List | What it means |
|---|---|
| Weak keys | How often your first try was wrong, such as "p: missed 9% (12 of 134)". The order goes by the percentage, but a key you typed only a few times does not jump to the top. |
| Slow keys | Keys that take you longer than your average, even when you get them right. The first letter of a word and long pauses are left out. A key needs 20 good strokes to appear. |
| Weak words | The words with most errors |

Sessions from older versions of the app did not save how often each key came up, so both key lists start with your next session.

To work on the weak keys and words, follow **practice a drill**, below the lists. A drill uses your last 20 sessions of **All levels**.

If you answer the question before a recall, **Progress** also says how well you judge your memory, such as "You expect 18% more than you remember". It averages your last ten guesses, and always covers all levels.

**Drilled keys** tells you whether drilling worked: "p: 9% before, 4% after" is how often you missed the key in the five sessions before its last drill, and in the five after. Until you have typed five, it says how many are missing. It always covers all levels, and drills themselves do not count.

## 8. Your data

Your résumé, library, interview date and sessions are in one file on your computer: `~/.local/share/dont-panic-type/data.json`, or under `$XDG_DATA_HOME` if you set it. Only your user can read it.

- **Back up:** stop the app and copy the file.
- **Start over:** stop the app and move the file somewhere else.
- **Go back to an older version of the app:** copy the file first. A new version opens old files, but an old version drops what it does not know, such as the level of each session, the interview plan or the key points.

Text leaves your computer only when you click a button with a purple outline, or **Listen**, which sends the practice text to Google to read it aloud. [Generated text and privacy](../README.md#generated-text-and-privacy) lists what each one sends.

## 9. When something goes wrong

| What you see | What to do |
|---|---|
| The purple buttons are off, with a message below them | The provider could not be reached, or it rejected the key or the model. Check your connection, `LLM_API_KEY` and `LLM_MODEL`, then restart the app. |
| "too many requests" (429) | The provider limits how often you can ask, above all with free models. Wait and try again. |
| "the account has no credits" (402) | Add credits on the site of the provider, or choose a free model with `LLM_MODEL`. |
| "timed out" | The model took more than 3 minutes. Try again, or choose a faster model. |
| "No supported layout detected" | Choose your keyboard in **Layout**. |
| "Listen is only available in Google Chrome" | Open the app in Google Chrome. Other browsers on Linux have no English voice that reads well. |
| "Chrome has no English voice" or "The text could not be read" | Chrome's voice is online: check your connection and reload the page. |
| The session was not saved | Check that the app is still running in the terminal, then click **Retry saving**. |
| The app stops and says that the data file is corrupt | The file was left as it was. Restore your backup, or move the file away to start over. |
