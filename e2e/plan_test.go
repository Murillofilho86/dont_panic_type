//go:build e2e

package e2e_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

type storedText struct {
	ID     string `json:"id"`
	Body   string `json:"body"`
	CameUp bool   `json:"cameUp"`
	Plan   struct {
		On     bool   `json:"on"`
		Passed int    `json:"passed"`
		Last   string `json:"last"`
		Retry  bool   `json:"retry"`
	} `json:"plan"`
}

func TestPlan(t *testing.T) {
	b := newPracticeBrowser(t)
	xdg := t.TempDir()
	date := func(days int) string { return time.Now().AddDate(0, 0, days).Format("2006-01-02") }
	named := func(days int) string { return time.Now().AddDate(0, 0, days).Format("Jan 2") }
	const strengths, weakness = "Honest people learn quickly.", "Patient teams deliver results."
	seedPlan := fmt.Sprintf(`{"texts":[
		{"id":"t1","title":"Answer: Strengths","kind":"answer","body":%q,"level":"beginner","input":"Strengths?"},
		{"id":"t2","title":"Answer: Weakness","kind":"answer","body":%q,"level":"beginner","input":"Weakness?",
		 "plan":{"on":true,"passed":1,"last":%q}},
		{"id":"t3","title":"Notes","kind":"own","body":"some notes"}],
		"sessions":[{"date":%q,"title":"Beginner: Weekly check","kind":"check","level":"beginner","stage":"full",
		 "layout":"us","wpm":40,"accuracy":95,"seconds":60}]}`,
		strengths, weakness, date(-3), time.Now().AddDate(0, 0, -8).Format(time.RFC3339))
	dir := filepath.Join(xdg, "dont-panic-type")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "data.json"), []byte(seedPlan), 0o600); err != nil {
		t.Fatal(err)
	}
	a := open(t, b, xdg)
	texts := func() map[string]storedText {
		t.Helper()
		var d struct{ Texts []storedText }
		if err := json.Unmarshal([]byte(a.do(t, "GET", "/api/data", "", 200)), &d); err != nil {
			t.Fatal(err)
		}
		out := map[string]storedText{}
		for _, text := range d.Texts {
			out[text.ID] = text
		}
		return out
	}
	today := func(summary string, rows ...string) {
		t.Helper()
		b.wait(fmt.Sprintf(`document.getElementById('today').checkVisibility() &&
			document.getElementById('today-summary').textContent === %q &&
			document.querySelectorAll('#today-due li').length === %d`, summary, len(rows)))
		got := b.list(`[...document.querySelectorAll('#today-due li')].map((li) =>
			li.querySelector('h3').textContent + ' [' + li.querySelector('.details').textContent + ']')`)
		if !slices.Equal(got, rows) {
			t.Errorf("today = %q, want %q", got, rows)
		}
	}
	planned := func(title, want string) {
		t.Helper()
		b.wait(fmt.Sprintf(`[...document.querySelectorAll('#library li')].find((li) => li.querySelector('h3').textContent === %q)
			?.querySelector('.plan').textContent === %q`, title, want))
	}
	const check = "Beginner: Weekly check [Once a week]"
	const late = "Answer: Weakness [Gaps · 2 days late]"

	today("", late, check)
	planned("Answer: Weakness", "Plan: Gaps, due today")
	planned("Answer: Strengths", "")
	b.check(`[...document.querySelectorAll('#library li')].every((li) => {
		const [about, plan] = li.querySelectorAll('.details');
		return plan.textContent === '' || plan.getBoundingClientRect().top >= about.getBoundingClientRect().bottom - 1;
	})`, "the plan has a line of its own")
	b.checkWidth("Today")

	setDate := func(value, status string) {
		t.Helper()
		b.fill("interview-date", value)
		b.click("#interview-form button")
		b.status("interview-date-status", status)
	}
	setDate(date(20), "Interview date saved.")
	today("20 days until the interview.", late, check)
	b.status("interview-note", "")
	setDate(date(3), "Interview date saved.")
	today("3 days until the interview.", late, check)
	b.has("interview-note", "Less than a week left")

	// A text joins the plan, and is due the same day.
	b.click(`#library button[aria-label="Add to plan Answer: Strengths"]`)
	today("3 days until the interview.", late, "Answer: Strengths [Full text]", check)
	planned("Answer: Strengths", "Plan: Full text, due today")
	b.wait(`document.activeElement.getAttribute('aria-label') === 'Remove from plan Answer: Strengths'`)
	b.checkWidth("Today with a date")

	// Start, type, and be offered the next one.
	b.click(`#today-due button[aria-label="Start Answer: Strengths"]`)
	b.practising("")
	b.check(`document.getElementById('stage').value === 'full'`, "a new text is typed in full")
	b.eval(`(document.getElementById('typing-input').focus(), true)`, nil)
	b.typeText(strengths)
	b.saved()
	b.status("result-plan", "Review passed. It is due again today.") // two days for two more stages
	b.has("result-next", "Next review: Answer: Weakness")
	b.checkWidth("Result of a review")

	// The next one opens in its stage, and is failed: two wrong keys show the word.
	b.click("#result-next")
	b.practising("") // the text is read first
	b.question("Question: Weakness?")
	b.check(`document.getElementById('stage').value === 'gaps'`, "the stage of the plan")
	gap := strings.IndexByte(b.text("#practice-text"), '_')
	b.eval(`(document.getElementById('typing-input').focus(), true)`, nil)
	b.typeText(weakness[:gap] + "##" + weakness[gap:])
	b.saved()
	b.status("result-plan", "Not passed: a review needs 80% of the hidden words. It returns on "+named(1)+".")
	b.has("result-next", "Next review: Answer: Strengths")
	b.click("#result-next")
	b.practising("") // the text is read first
	b.question("Question: Strengths?")
	b.check(`document.getElementById('stage').value === 'gaps'`, "the second stage")
	b.eval(`(document.getElementById('typing-input').focus(), true)`, nil)
	b.typeText(strengths)
	b.saved()
	b.status("result-plan", "Review passed. It returns on "+named(1)+".")
	b.check(`!document.getElementById('result-next').checkVisibility()`, "nothing else is due")
	got := texts()
	if p := got["t1"].Plan; !p.On || p.Passed != 2 || p.Retry || p.Last != date(0) {
		t.Errorf("strengths = %+v", p)
	}
	if p := got["t2"].Plan; p.Passed != 1 || !p.Retry || p.Last != date(0) {
		t.Errorf("weakness = %+v", p)
	}

	// With nothing due, the next date; the weekly check is still there.
	b.click(`a[data-page="texts"]`)
	today("3 days until the interview. Nothing is due. The next review is on "+named(1)+".", check)
	planned("Answer: Strengths", "Plan: First letters, on "+named(1))
	b.click(`#today-due button[aria-label="Start Beginner: Weekly check"]`)
	b.practising("Beginner: Weekly check")
	b.clock()
	r := newRun(b.text("#practice-text"))
	b.finish(r, 200)
	b.saved()
	b.check(`document.getElementById('result-plan').textContent === '' && !document.getElementById('result-next').checkVisibility()`,
		"a check is not a review")

	// Editing a text keeps its place in the plan.
	b.click(`a[data-page="texts"]`)
	b.click(`#library button[aria-label="Review Answer: Strengths"]`)
	b.fill("text-body", "Honest people learn very quickly.")
	b.click("#text-form button[type=submit]")
	b.status("text-status", "Changes saved.")
	if s := texts()["t1"]; s.Body != "Honest people learn very quickly." || s.Plan.Passed != 2 {
		t.Errorf("edited = %+v", s)
	}
	planned("Answer: Strengths", "Plan: First letters, on "+named(1))

	// After the interview nothing is due, and the questions can be marked.
	b.check(`!document.getElementById('came-up').checkVisibility()`, "not before the date")
	setDate(date(-1), "Interview date saved.")
	today("The interview date has passed. Set the date of the next one in the Interview panel.")
	b.has("interview-note", "That date has passed")
	b.wait(`document.querySelectorAll('#came-up-list input').length === 2`) // answers, not the notes
	b.click(`#came-up-list input`)
	planned("Answer: Strengths", "In the plan · Came up in an interview")
	if got := texts(); !got["t1"].CameUp || got["t2"].CameUp {
		t.Errorf("came up = %+v", got)
	}
	b.checkWidth("After the interview")

	// Without a date and without planned texts there is nothing to say.
	setDate("", "Interview date removed.")
	b.wait(`!document.getElementById('came-up').checkVisibility()`)
	for _, title := range []string{"Answer: Strengths", "Answer: Weakness"} {
		b.click(`#library button[aria-label="Remove from plan ` + title + `"]`)
		b.wait(fmt.Sprintf(`document.querySelector('#library button[aria-label=%q]') !== null`, "Add to plan "+title))
	}
	b.wait(`!document.getElementById('today').checkVisibility()`)
	planned("Answer: Strengths", "Came up in an interview")
	b.noErrors()
	a.stop()
}
