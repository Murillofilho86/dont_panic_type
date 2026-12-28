//go:build e2e

package e2e_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const llmButtons = `['free-generate','topic-generate','drill-generate','code-generate','questions-generate','answer-generate']`

// openEnv starts the app with env and loads it once the LLM status is known.
func openEnv(t *testing.T, b *browser, xdg string, env []string) *app {
	t.Helper()
	a := startEnv(t, xdg, env)
	b.call("Page.navigate", map[string]any{"url": a.url}, nil)
	b.loaded()
	b.wait(`!document.getElementById('level-reason').textContent.startsWith('Checking')`)
	return a
}

func (b *browser) disabled(want bool) {
	b.t.Helper()
	b.check(fmt.Sprintf(`%s.every((id) => document.getElementById(id).disabled === %v)`, llmButtons, want),
		fmt.Sprintf("LLM buttons disabled = %v", want))
}

func (b *browser) has(id, want string) {
	b.t.Helper()
	q, _ := json.Marshal(want)
	b.wait(fmt.Sprintf(`document.getElementById(%q).textContent.includes(%s)`, id, q))
}

func (b *browser) libraryCount(n int) {
	b.t.Helper()
	b.wait(fmt.Sprintf(`[...document.querySelectorAll('#library-tabs button')]
		.reduce((sum, tab) => sum + Number(tab.textContent.match(/\((\d+)\)$/)[1]), 0) === %d`, n))
}

// expected drops the console entries of the responses a test provokes.
func (b *browser) expected(statuses ...int) {
	b.t.Helper()
	b.errors = slices.DeleteFunc(b.errors, func(e string) bool {
		return slices.ContainsFunc(statuses, func(s int) bool {
			return strings.HasPrefix(e, "network: ") && strings.Contains(e, fmt.Sprintf("status of %d ", s)) &&
				strings.Contains(e, "/api/generate")
		})
	})
	b.noErrors()
}

func TestBrowserWithoutClaude(t *testing.T) {
	b := newPracticeBrowser(t)
	xdg := t.TempDir()
	f := newClaude(t)
	a := openEnv(t, b, xdg, []string{"ANTHROPIC_BASE_URL=" + f.url})

	b.disabled(true)
	for _, id := range []string{"level-reason", "code-reason", "interview-reason"} {
		b.has(id, f.host()+" is not available with the model "+defaultModel)
		b.check(`document.getElementById('`+id+`').checkVisibility()`, "the reason is shown")
	}
	b.checkWidth("Texts without Claude")

	// Enter in the forms does not get past the disabled buttons.
	b.fill("topic", "Bees")
	b.eval(`(document.getElementById('topic-form').requestSubmit(), true)`, nil)
	b.fill("role", "SRE")
	b.eval(`(document.getElementById('questions-form').requestSubmit(), true)`, nil)

	// Built-in text works.
	b.click("#builtin-practice")
	b.practising("")
	b.typeText(b.text("#practice-text"))
	b.saved()
	b.check(`document.getElementById('feedback-generate').disabled`, "no instructor without Claude")
	b.has("feedback-reason", f.host()+" is not available")
	b.checkWidth("Result without Claude")

	// Own text works.
	b.ownText("Mine", "own words")
	b.practising("Mine")
	b.typeText("own words")
	b.saved()
	b.click(`a[data-page="texts"]`)
	b.click("#text-form button[type=submit]")
	b.status("text-status", "Saved to the library.")
	b.libraryCount(1)
	b.disabled(true)

	if n := len(sessions(t, xdg)); n != 2 {
		t.Errorf("sessions = %d, want 2", n)
	}
	if n := len(f.requests()); n != 0 {
		t.Errorf("%d requests to the API without credentials", n)
	}
	b.noErrors()
	a.private(t)
}

func TestBrowserNamesAnotherProvider(t *testing.T) {
	b := newPracticeBrowser(t)
	// There is no key, so nothing is sent.
	openEnv(t, b, t.TempDir(), []string{"LLM_PROVIDER=opencode"})
	b.has("cv-note", "is sent to OpenCode during generation")
	b.has("interview-reason", "OpenCode is not available")
	openEnv(t, b, t.TempDir(), []string{"LLM_PROVIDER=openrouter"})
	b.has("cv-note", "is sent to OpenRouter during generation")
	b.has("interview-reason", "OpenRouter is not available with the model openrouter/free")
	openEnv(t, b, t.TempDir(), []string{"LLM_PROVIDER=openai", "LLM_MODEL=m",
		"LLM_BASE_URL=http://a-long-host-name-that-does-not-fit-in-one-line.of-the-interview-panel.example/v1"})
	b.has("cv-note", "is sent to a-long-host-name-that-does-not-fit-in-one-line.of-the-interview-panel.example during")
	b.checkWidth("Texts with a long provider address")
	b.noErrors()
}

func TestBrowserContext(t *testing.T) {
	b := newPracticeBrowser(t)
	f := newClaude(t)
	a := openEnv(t, b, t.TempDir(), f.signedIn())
	b.fill("cv", cvMarker+" Go developer.")
	b.click("#cv-form button[type=submit]")
	b.status("cv-status", "Résumé saved.")
	b.check(`['Technical interview', 'HR interview'].every((v) =>
		[...document.getElementById('interview-context').list.options].some((o) => o.value === v))`, "contexts are suggested")

	// sent checks the context of the last request: data for the model, never an instruction.
	sent := func(context string) {
		t.Helper()
		r := f.last(t)
		if context == "" {
			if strings.Contains(r.user(), "<context>") {
				t.Errorf("a context was sent:\n%s", r.user())
			}
			return
		}
		if !strings.Contains(r.user(), "<context>\n"+context+"\n</context>") || strings.Contains(r.system(), context) {
			t.Errorf("context %q is not where it should be:\n%s\n%s", context, r.system(), r.user())
		}
	}

	// Questions and answers use the context of the interview.
	b.fill("interview-context", " HR interview ")
	b.fill("role", "SRE")
	f.answer(text("Why us?"))
	b.click("#questions-generate")
	b.status("interview-status", "Pick a question below.")
	sent("HR interview")
	b.click("#suggestions li button")
	f.answer(text(answerMarker + " I like your team."))
	b.click("#answer-generate")
	b.status("interview-status", "Saved to the library and opened in Review.")
	sent("HR interview")
	b.has("review-state", "Interview answer · Intermediate · HR interview. Saved in the library.")
	b.check(`document.querySelector('#library .details').textContent.startsWith('Intermediate · HR interview · ')`,
		"the library tells the interviews apart")
	if got := a.do(t, "GET", "/api/data", "", 200); !strings.Contains(got, `"context":"HR interview"`) {
		t.Errorf("the context is not saved: %s", got)
	}

	// The other panel has its own, and none is sent when it is empty.
	f.answer(text("A passage."))
	b.click("#free-generate")
	b.libraryCount(2)
	sent("")
	long := "<b>" + strings.Repeat("M", 300)
	b.fill("level-context", long)
	b.wait(`!document.getElementById('topic-generate').disabled`)
	b.fill("topic", "Bees")
	b.click("#topic-generate")
	b.libraryCount(3)
	sent(long)
	b.check(`!document.querySelector('#library b')`, "the context is inert")
	b.checkWidth("Texts with a long context")
	b.noErrors()
	a.private(t)
}

func TestBrowserCode(t *testing.T) {
	b := newPracticeBrowser(t)
	xdg := t.TempDir()
	f := newClaude(t)
	a := openEnv(t, b, xdg, f.signedIn())

	// A language is required, a résumé is not.
	b.click("#code-generate")
	b.has("code-status", "Error: Enter a programming language.")
	b.fill("code-language", "Go")
	b.fill("code-context", "LeetCode: two sum")
	source := "// <b>Sum</b> of *all* values\nfunc sum(v []int) int {\n\ttotal := 0\n\n\tfor _, n := range v {\n\t\ttotal += n\n\t}\n\treturn total\n}"
	f.answer(text("```go\n" + source + "\n```"))
	b.click("#code-generate")
	b.status("code-status", "Saved to the library and opened in Review.")
	b.has("review-state", "Code · Beginner · LeetCode: two sum. Saved in the library.")
	if got := a.texts(t); len(got) != 1 || got[0].Title != "Code: Go, LeetCode: two sum" || got[0].Kind != "code" ||
		got[0].Body != source || got[0].Input != "Go" {
		t.Errorf("library = %+v", got)
	}
	r := f.last(t)
	if !strings.Contains(r.user(), "<language>\nGo\n</language>") || strings.Contains(r.user(), "<resume>") {
		t.Errorf("user message = %s", r.user())
	}

	// Lines, symbols and indentation are shown as they are.
	b.click("#text-practice")
	b.practising("Code: Go, LeetCode: two sum")
	shown := strings.ReplaceAll(source, "\t", "    ")
	if got := b.text("#practice-text"); got != shown {
		t.Errorf("practice text = %q, want %q", got, shown)
	}
	b.check(`!document.querySelector('#practice-text b')`, "the code is inert")

	// Each line ends with a real Enter, and the indentation is passed.
	enter := func() { b.t.Helper(); b.press("Enter", "\r", 13, 0) }
	b.clock()
	b.eval(`window.fakeNow += 1000`, nil)
	lines := strings.Split(source, "\n")
	b.typeText(lines[0])
	const next = `[...document.querySelectorAll('#keys .next')].map((k) => k.dataset.code).join()`
	for layout, want := range map[string]string{"us": "Enter", "abnt2": "Enter,EnterLower"} {
		b.chooseLayout(layout)
		if got := b.value(next); got != want {
			t.Errorf("%s: next key = %q, want %q", layout, got, want)
		}
	}
	b.check(`getComputedStyle(document.querySelector('#practice-text .cursor'), '::before').content.includes('Enter')`,
		"the end of the line asks for Enter")
	b.eval(`document.getElementById('typing-input').focus()`, nil)
	b.typeText("x") // wrong: Enter is expected
	keys := len(lines[0]) + 1
	for _, line := range lines[1:] {
		line = strings.TrimSpace(line)
		if line == "" {
			continue // blank lines are passed too
		}
		b.eval(fmt.Sprintf(`window.fakeNow += %d`, 200*len(line)), nil)
		enter()
		b.check(`document.querySelector('#practice-text .cursor').textContent.trim() !== ''`, "the cursor is on code")
		b.typeText(line)
		keys += len(line)
	}
	b.saved()
	got := sessions(t, xdg)
	if len(got) != 1 || !reflect.DeepEqual(got[0].Keys, map[string]int{"\n": 1}) || len(got[0].Words) != 0 {
		t.Fatalf("sessions = %+v", got)
	}
	typed := keys - 1 + 7 // seven Enters, and none of the blanks after them
	if want := floor1(float64(typed) / float64(typed+1) * 100); got[0].Accuracy != want {
		t.Errorf("accuracy = %v, want %v", got[0].Accuracy, want)
	}
	b.has("result-keys", "Enter: 1 error")

	// In prose Enter still does nothing.
	b.click(`a[data-page="texts"]`)
	b.click("#text-new")
	b.ownText("Prose", "two\nlines")
	b.practising("Prose")
	enter()
	b.typeText("two")
	enter()
	b.check(`document.getElementById('metric-errors').textContent === '0'`, "Enter is ignored in prose")
	b.check(`document.getElementById('practice-text').textContent === 'two lines' &&
		!document.getElementById('practice-text').classList.contains('code')`, "prose looks as before")
	b.noErrors()
	a.private(t)
}

// A solution of the user is typed as code, without any LLM.
func TestBrowserOwnCode(t *testing.T) {
	b := newPracticeBrowser(t)
	xdg := t.TempDir()
	a := open(t, b, xdg)
	const (
		row    = `document.getElementById('text-code-row').checkVisibility()`
		ticked = `document.getElementById('text-code').checked`
	)
	stored := func(kind, title, body string) {
		t.Helper()
		got := a.texts(t)
		if len(got) != 1 || got[0].Kind != kind || got[0].Title != title || got[0].Body != body {
			t.Fatalf("library = %+v, want one %s %q with %q", got, kind, title, body)
		}
	}
	shows := func(want string) {
		t.Helper()
		if got := b.text("#practice-text"); got != want {
			t.Errorf("practice text = %q, want %q", got, want)
		}
	}

	// Pasted with the indentation of the method, as from the body of a class.
	const pasted = "\n    def climb(self, n):\n        a, b = 1, 1\n\n        for _ in range(n):\n            a, b = b, a + b\n        return a\n"
	const typed = "def climb(self, n):\n    a, b = 1, 1\n\n    for _ in range(n):\n        a, b = b, a + b\n    return a"
	b.check(row+` && !`+ticked, "a new text is prose")
	b.fill("text-body", pasted)
	b.click("#text-code")
	b.check(`getComputedStyle(document.getElementById('text-body')).whiteSpace === 'pre'`, "the lines are not wrapped")
	b.checkWidth("Review with code")

	// Practising does not save it.
	b.click("#text-practice")
	b.practising("Own code")
	shows(typed)
	b.eval(`document.getElementById('typing-input').focus()`, nil)
	for i, line := range strings.Split(typed, "\n") {
		if line = strings.TrimSpace(line); line == "" {
			continue
		}
		if i > 0 {
			b.press("Enter", "\r", 13, 0)
		}
		b.typeText(line)
	}
	b.saved()
	if got := sessions(t, xdg); len(got) != 1 || got[0].Title != "Own code" || got[0].Accuracy != 100 {
		t.Errorf("sessions = %+v", got)
	}
	if got := a.texts(t); len(got) != 0 {
		t.Errorf("practising saved %+v", got)
	}

	// Saved, it keeps its lines and goes to the Code group.
	b.click(`a[data-page="texts"]`)
	b.fill("text-title", "NeetCode: climbing stairs")
	b.click("#text-form button[type=submit]")
	b.status("text-status", "Saved to the library.")
	body := strings.TrimSuffix(strings.TrimPrefix(pasted, "\n"), "\n")
	stored("code", "NeetCode: climbing stairs", body)
	b.has("review-state", "Code. Saved in the library.")
	b.reload()
	b.wait(`document.querySelectorAll('#library li').length === 1`)
	b.check(`document.getElementById('library-tabs').textContent === 'Code (1)'`, "grouped as code")
	b.click(`#library button[aria-label="Practice NeetCode: climbing stairs"]`)
	b.practising("NeetCode: climbing stairs")
	shows(typed)

	// The box alone is a change, and it works both ways: also for a solution that
	// was saved as prose before the box existed.
	b.click(`a[data-page="texts"]`)
	b.click(`#library button[aria-label="Review NeetCode: climbing stairs"]`)
	b.check(ticked, "code opens ticked")
	b.click("#text-code")
	b.has("review-state", "Unsaved changes")
	b.click("#text-form button[type=submit]")
	b.status("text-status", "Changes saved.")
	stored("own", "NeetCode: climbing stairs", strings.TrimSpace(body))
	b.click("#text-code")
	b.click("#text-practice")
	b.practising("NeetCode: climbing stairs")
	b.check(`document.getElementById('practice-text').classList.contains('code')`, "typed as code")
	stored("code", "NeetCode: climbing stairs", strings.TrimSpace(body))
	b.click(`a[data-page="texts"]`)
	b.click("#text-new")
	b.check(row+` && !`+ticked, "the next text is prose again")
	b.noErrors()
	a.stop()

	// The kind of a generated text is known, so there is nothing to choose.
	f := newClaude(t)
	g := openEnv(t, b, t.TempDir(), f.signedIn())
	b.click("#text-code") // an empty text gives way to the generated one
	b.click("#free-generate")
	b.status("level-status", "Saved to the library and opened in Review.")
	b.check(`!`+row, "no box for a generated text")
	b.check(`!document.getElementById('text-body').classList.contains('code')`, "prose is wrapped")
	b.click("#text-new")
	b.check(row, "the box is back for a new text")
	b.noErrors()
	g.stop()
}

func TestBrowserDrill(t *testing.T) {
	b := newPracticeBrowser(t)
	f := newClaude(t)

	// Without errors there is nothing to train, and nothing is sent.
	openEnv(t, b, t.TempDir(), f.signedIn())
	b.click("#drill-generate")
	b.has("level-status", "Error: no typing errors are saved yet")
	b.expected(400)
	if n := len(f.generations()); n != 0 {
		t.Fatalf("%d generations without errors to train", n)
	}

	xdg := t.TempDir()
	seed(t, xdg, []session{{Date: "2026-01-01T12:00:00Z", Title: "Secret title", Layout: "us", WPM: 40, Accuracy: 95,
		Seconds: 60, Keys: map[string]int{"p": 5, "q": 2}, Words: map[string]int{"people": 3},
		KeyStats: map[string]keyStat{"p": {Typed: 10, Missed: 5}, "q": {Typed: 10, Missed: 2}, "e": {Typed: 50}}}})
	a := openEnv(t, b, xdg, f.signedIn())

	// From the weak keys on the Progress screen to the drill.
	b.progressPage()
	b.click(".weak-note a")
	b.wait(`!document.getElementById('page-texts').hidden`)
	b.fill("level", "beginner")
	drill := answerMarker + " Quick people pick purple plums."
	f.answer(text(drill))
	b.click("#drill-generate")
	b.status("level-status", "Saved to the library and opened in Review.")
	b.has("review-state", "Drill · Beginner. Saved in the library.")
	if got := a.texts(t); len(got) != 1 || got[0].Title != "Drill: p q" || got[0].Kind != "drill" ||
		got[0].Level != "beginner" || got[0].Body != drill {
		t.Errorf("library = %+v", got)
	}
	r := f.last(t)
	for _, want := range []string{`"p": 23`, `"q": 13`, `"people": 3`} {
		if !strings.Contains(r.user(), want) {
			t.Errorf("user message lacks %s:\n%s", want, r.user())
		}
	}
	if strings.Contains(r.system()+r.user(), "Secret title") {
		t.Error("the title of a session was sent")
	}
	b.click("#text-practice")
	b.practising("Drill: p q")
	b.checkWidth("Drill")
	b.noErrors()
	a.private(t)
}

func TestBrowserInterview(t *testing.T) {
	b := newPracticeBrowser(t)
	xdg := t.TempDir()
	f := newClaude(t)
	a := openEnv(t, b, xdg, f.signedIn())
	b.disabled(false)
	b.has("cv-note", "is sent to "+f.host()+" during generation")

	// The level of an answer is a length to speak, and the values stay those of the levels.
	var options []string
	b.eval(`[...document.getElementById('answer-level').options].map((o) => o.value + ': ' + o.textContent)`, &options)
	if want := []string{
		"beginner: Beginner (about 60 words, 30 s aloud)",
		"intermediate: Intermediate (about 110 words, 1 min aloud)",
		"advanced: Advanced (about 180 words, 1.5 min aloud)",
	}; !reflect.DeepEqual(options, want) {
		t.Errorf("answer levels = %q, want %q", options, want)
	}
	b.check(`document.getElementById('answer-level').value === 'intermediate'`, "Intermediate stays the default")

	// Nothing is sent until the résumé is saved.
	b.click("#answer-generate")
	b.has("interview-status", "Error: Type a question or pick a suggested one.")
	b.fill("question", "Why Go?")
	b.click("#answer-generate")
	b.has("interview-status", "Error: Add your résumé and save it first.")
	cv := cvMarker + " Go developer since 2019."
	b.fill("cv", cv)
	b.click("#answer-generate")
	b.has("interview-status", "unsaved changes")
	b.fill("role", "SRE")
	b.click("#questions-generate")
	b.has("interview-status", "unsaved changes")
	b.click("#cv-form button[type=submit]")
	b.status("cv-status", "Résumé saved.")
	b.fill("cv", cv+" and more")
	b.click("#answer-generate")
	b.has("interview-status", "unsaved changes")
	b.fill("cv", cv)
	if n := len(f.generations()); n != 0 {
		t.Fatalf("%d generations before the résumé was saved", n)
	}

	// Suggested questions: inert, clickable, not saved.
	b.fill("role", "")
	b.click("#questions-generate")
	b.has("interview-status", "Error: Enter the target role.")
	b.fill("role", "SRE")
	long := "Why " + strings.Repeat("Q", 300) + "?"
	f.answer(text("1. <img src=x onerror=alert(1)> Why Go?\n2. " + long))
	b.click("#questions-generate")
	b.status("interview-status", "Pick a question below.")
	b.check(`document.querySelectorAll('#suggestions button').length === 2 && !document.querySelector('#suggestions img')`,
		"two inert suggestions")
	b.libraryCount(0)
	b.click("#suggestions li button")
	if got := b.value(`document.getElementById("question").value`); got != "<img src=x onerror=alert(1)> Why Go?" {
		t.Errorf("question = %q", got)
	}
	b.check(`document.activeElement.id === 'question'`, "the question gets the focus")

	// Answer: saved at once and opened in Review.
	answer := answerMarker + " I write “Go” — <b>daily</b>."
	f.answer(text(answer))
	b.fill("question", "Why Go?")
	b.click("#answer-generate")
	b.status("interview-status", "Saved to the library and opened in Review.")
	b.libraryCount(1)
	if title, body := b.value(`document.getElementById("text-title").value`), b.value(`document.getElementById("text-body").value`); title != "Answer: Why Go?" || body != answer {
		t.Errorf("review = %q %q", title, body)
	}
	b.has("review-state", "Interview answer · Intermediate. Saved in the library.")
	if got := a.texts(t); len(got) != 1 || got[0].Body != answer || got[0].Kind != "answer" ||
		got[0].Level != "intermediate" || got[0].Input != "Why Go?" {
		t.Errorf("library = %+v", got)
	}
	id := a.texts(t)[0].ID

	// Review: saving updates the same entry.
	edited := answerMarker + " I write Go every day."
	b.fill("text-body", edited)
	b.has("review-state", "Unsaved changes: saving updates this library entry.")
	b.click("#text-form button[type=submit]")
	b.status("text-status", "Changes saved.")
	b.libraryCount(1)
	if got := a.texts(t); len(got) != 1 || got[0].ID != id || got[0].Body != edited || got[0].Kind != "answer" ||
		got[0].Input != "Why Go?" {
		t.Errorf("library after the edit = %+v", got)
	}
	b.click("#text-form button[type=submit]")
	b.status("text-status", "No changes to save.")

	// Practice saves a pending edit in the same entry, then the session.
	edited += " Truly."
	b.fill("text-body", edited)
	b.click("#text-practice")
	b.practising("Answer: Why Go?")
	b.question("Question: Why Go?")
	// A fixed clock: automated keys are faster than the 1,000 WPM the server accepts.
	b.clock()
	r := newRun(edited)
	for r.pos < strings.Index(edited, "write") {
		b.timed(r, edited[r.pos], 200)
	}
	b.timed(r, 'x', 200)
	b.finish(r, 200)
	b.saved()
	if got := a.texts(t); len(got) != 1 || got[0].ID != id || got[0].Body != edited {
		t.Errorf("library after practising = %+v", got)
	}
	if n := len(sessions(t, xdg)); n != 1 {
		t.Errorf("sessions = %d", n)
	}

	// Instructor comment: the metrics only.
	comment := "Slow down on <i>r</i>. " + strings.Repeat("Z", 300)
	f.answer(text(comment))
	f.holdBack()
	b.click("#feedback-generate")
	b.has("feedback-status", "The instructor is writing...")
	b.check(`document.getElementById('feedback-generate').disabled`, "one comment at a time")
	b.check(`document.getElementById('feedback-clock').textContent !== ''`, "the clock runs")
	f.release()
	b.wait(`document.getElementById('feedback-comment').textContent.startsWith('Slow down')`)
	b.check(fmt.Sprintf(`document.getElementById('feedback-comment').textContent === %q`, comment), "the whole comment")
	b.check(`!document.querySelector('#feedback-comment i')`, "the comment is inert")
	b.check(`document.getElementById('feedback-clock').textContent === ''`, "the clock stops")
	b.check(`!document.getElementById('feedback-generate').disabled`, "another comment can be asked")
	b.checkWidth("Result with a long comment")
	request := f.last(t)
	sent := request.system() + request.user()
	for _, private := range []string{cvMarker, "Go developer", answerMarker, "every day", "Why Go"} {
		if strings.Contains(sent, private) {
			t.Errorf("the feedback request has %q:\n%s", private, sent)
		}
	}
	for _, want := range []string{"Words per minute:", "Accuracy:", "Active seconds:", `"w": 1`, `"write": 1`} {
		if !strings.Contains(request.user(), want) {
			t.Errorf("the feedback request lacks %q:\n%s", want, request.user())
		}
	}
	b.libraryCount(1)

	// A restart forgets the comment, also one still being written.
	f.holdBack()
	b.click("#feedback-generate")
	b.click("#restart")
	f.release()
	b.finish(newRun(edited), 200)
	b.saved()
	b.check(`document.getElementById('feedback-comment').textContent === '' &&
		document.getElementById('feedback-status').textContent === '' &&
		!document.getElementById('feedback-generate').disabled`, "a fresh comment panel")

	// Unsaved edits survive a generation that finishes.
	b.click(`a[data-page="texts"]`)
	f.answer(text("A free passage about rain."))
	f.holdBack()
	b.click("#free-generate")
	b.has("level-status", "Writing a passage... This can take up to 3 minutes.")
	b.disabled(true)
	b.has("interview-reason", "Wait for the running generation to finish.")
	b.check(`document.getElementById('level-clock').textContent !== ''`, "the clock runs")
	draft := "My unsaved draft"
	b.fill("text-body", draft)
	f.release()
	b.status("level-status", "Saved to the library. Review has unsaved changes, so it was not replaced.")
	b.disabled(false)
	b.libraryCount(2)
	if got := b.value(`document.getElementById("text-body").value`); got != draft {
		t.Errorf("review body = %q, want the draft", got)
	}
	b.check(`!document.getElementById('review-pending').hidden`, "the generated text waits")
	b.has("review-pending-title", "Free passage (beginner)")
	b.checkWidth("Texts with a waiting text")
	b.click("#review-open-pending") // the confirm dialog is accepted
	b.wait(`document.getElementById('text-body').value === 'A free passage about rain.'`)
	b.check(`document.getElementById('review-pending').hidden`, "nothing waits any more")

	// Topic passage, with an input long enough to stretch every line.
	topic := strings.Repeat("T", 300)
	f.answer(text("About " + strings.Repeat("W", 300) + "."))
	b.fill("topic", topic)
	b.click("#topic-generate")
	b.status("level-status", "Saved to the library and opened in Review.")
	b.libraryCount(3)
	b.checkWidth("Texts with long generated text")

	// A long title in the waiting text.
	b.fill("text-body", "draft")
	b.click("#topic-generate")
	b.status("level-status", "Saved to the library. Review has unsaved changes, so it was not replaced.")
	b.libraryCount(4)
	b.checkWidth("Texts with a long waiting title")

	// Deleting the open entry keeps the unsaved edits, without bringing it back.
	b.click(`button[aria-label^="Delete Topic:"]`)
	b.libraryCount(3)
	if got := b.value(`document.getElementById("text-body").value`); got != "draft" {
		t.Errorf("review body after deleting = %q", got)
	}
	b.noErrors()

	// Everything is practisable after a restart without credentials.
	before := a.texts(t)
	a.private(t)
	c := openEnv(t, b, xdg, []string{"ANTHROPIC_BASE_URL=" + f.url})
	b.disabled(true)
	b.libraryCount(3)
	calls := len(f.requests())
	for _, saved := range before {
		b.click(`a[data-page="texts"]`)
		b.tab(map[string]string{"answer": "Interview", "level": "Free", "topic": "Topic", "own": "Own"}[saved.Kind])
		b.click(fmt.Sprintf(`button[aria-label=%q]`, "Practice "+saved.Title))
		b.practising(saved.Title)
		if b.text("#practice-text") == "" {
			t.Errorf("%s: nothing to type", saved.Title)
		}
		b.checkWidth("Practice " + saved.Kind)
	}
	b.click(`a[data-page="texts"]`)
	b.tab("Interview")
	b.click(`button[aria-label="Practice Answer: Why Go?"]`)
	b.practising("Answer: Why Go?")
	b.question("Question: Why Go?")
	b.typeText(edited)
	b.saved()
	if n := len(f.requests()); n != calls {
		t.Errorf("%d requests to the API without credentials", n-calls)
	}
	b.noErrors()
	// The page keeps nothing of the résumé outside the field.
	b.check(`!(document.cookie + JSON.stringify(localStorage) + JSON.stringify(sessionStorage)).includes('`+cvMarker+`')`,
		"no résumé in browser storage")
	c.private(t)
}

func TestBrowserGenerationErrors(t *testing.T) {
	b := newPracticeBrowser(t)
	xdg := t.TempDir()
	f := newClaude(t)
	a := openEnv(t, b, xdg, f.signedIn())
	b.fill("cv", cvMarker)
	b.click("#cv-form button[type=submit]")
	b.status("cv-status", "Résumé saved.")
	b.fill("question", "Why?")
	b.fill("topic", "Bees")
	b.fill("role", "SRE")

	tests := []struct {
		name   string
		reply  reply
		status int
		has    string
	}{
		{"502", failure(500), 502, "the Anthropic API returned 500"},
		{"503", failure(401), 503, "ant auth login"},
		{"504", failure(504), 504, "timed out"},
		{"refusal", reply{stop: "refusal", text: "partial"}, 502, "the model refused to write this text"},
		{"max tokens", reply{stop: "max_tokens", text: "partial"}, 502, "the answer was cut off"},
	}
	for _, tt := range tests {
		f.answer(tt.reply)
		for button, column := range map[string]string{
			"#answer-generate": "interview", "#questions-generate": "interview",
			"#free-generate": "level", "#topic-generate": "level",
		} {
			b.click(button)
			b.has(column+"-status", tt.has)
			b.check(`document.getElementById('`+column+`-status').textContent.startsWith('Error: ')`, tt.name)
			b.check(`document.getElementById('`+column+`-clock').textContent === ''`, "the clock stops")
			b.disabled(false)
		}
		b.checkWidth("Texts with error " + tt.name)
		b.expected(tt.status)
	}
	b.libraryCount(0)
	if got := a.texts(t); len(got) != 0 {
		t.Errorf("saved %+v", got)
	}

	// 400: the résumé was erased behind the page's back.
	a.do(t, "PUT", "/api/cv", `{"cv":""}`, 204)
	b.click("#answer-generate")
	b.status("interview-status", "Error: save your résumé first")
	b.expected(400)

	// The instructor comment shows the error and can be asked again.
	b.ownText("Mine", "ab")
	b.practising("Mine")
	b.clock()
	b.finish(newRun("ab"), 200)
	b.saved()
	for _, tt := range tests {
		f.answer(tt.reply)
		b.click("#feedback-generate")
		b.has("feedback-status", tt.has)
		b.check(`document.getElementById('feedback-comment').textContent === ''`, "no comment")
		b.check(`!document.getElementById('feedback-generate').disabled`, "can retry")
		b.checkWidth("Result with error " + tt.name)
		b.expected(tt.status)
	}
	f.answer(text("Good."))
	b.click("#feedback-generate")
	b.status("feedback-comment", "Good.")
	b.status("feedback-status", "")
	b.noErrors()
	a.private(t)
}
