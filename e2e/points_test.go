//go:build e2e

package e2e_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The stages typed freely: key points, question only and saying it aloud (E5).
func TestKeyPoints(t *testing.T) {
	b := newPracticeBrowser(t)
	xdg := t.TempDir()
	date := func(days int) string { return time.Now().AddDate(0, 0, days).Format("2006-01-02") }
	const answer = "I led a small team and we shipped on time."
	const typed = "zebra words that only the page sees"
	dir := filepath.Join(xdg, "dont-panic-type")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	raw := fmt.Sprintf(`{"cv":"RESUME-ONLY","texts":[{"id":"t1","title":"Answer: Team","kind":"answer","level":"beginner",
		"input":"Tell me about a team.","body":%q,"plan":{"on":true,"passed":3,"last":%q}}]}`, answer, date(-10))
	if err := os.WriteFile(filepath.Join(dir, "data.json"), []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	f := newClaude(t)
	a := openEnv(t, b, xdg, f.signedIn())
	saved := func(want string) {
		t.Helper()
		if got := a.do(t, "GET", "/api/data", "", 200); !strings.Contains(got, want) {
			t.Errorf("data lacks %s:\n%s", want, got)
		}
	}
	row := func(list, title string) {
		t.Helper()
		b.wait(fmt.Sprintf(`[...document.querySelectorAll('#%s li')].some((li) =>
			li.querySelector('h3').textContent + ' [' + li.querySelector('.details').textContent + ']' === %q)`, list, title))
	}

	// A text that passed three stages asks for key points.
	row("today-due", "Answer: Team [First letters · 6 days late]")
	row("today-points", "Answer: Team [Passed three stages. Key points lead to two more.]")
	b.click(`#today-points button[aria-label="Add key points to Answer: Team"]`)
	b.wait(`document.activeElement.id === 'text-points'`)
	b.wait(`!document.getElementById('points-suggest').disabled`)
	b.has("points-note", "Suggesting sends the text to")
	f.mu.Lock()
	f.next = text("- Led a small team\n\n2. Shipped on time\n- Learned to delegate")
	f.mu.Unlock()
	b.click("#points-suggest")
	b.status("points-status", "Edit the key points, then save.")
	const points = "Led a small team\nShipped on time\nLearned to delegate"
	if got := b.value(`document.getElementById('text-points').value`); got != points {
		t.Errorf("suggested = %q", got)
	}
	if r := f.last(t); !strings.Contains(r.user(), answer) || strings.Contains(r.user()+r.system(), "RESUME-ONLY") {
		t.Errorf("request = %q %q", r.system(), r.user())
	}
	if got := a.do(t, "GET", "/api/data", "", 200); strings.Contains(got, "delegate") {
		t.Error("the suggestion was saved before the user saved it")
	}
	b.checkWidth("Review with key points")
	b.click("#text-form button[type=submit]")
	b.status("text-status", "Changes saved.")
	saved(`"points":"Led a small team\nShipped on time\nLearned to delegate"`)

	// Today moves on to the key points.
	row("today-due", "Answer: Team [Key points · 6 days late]")
	b.wait(`document.querySelectorAll('#today-points li').length === 0`)
	b.click(`#today-due button[aria-label="Start Answer: Team"]`)
	b.wait(`!document.getElementById('free').hidden`)
	b.has("predict-label", "How many of the 3 key points will you cover?")
	b.predict("3")
	b.question("Question: Tell me about a team.")
	shown := func(ids string, want bool) {
		t.Helper()
		for _, id := range strings.Fields(ids) {
			b.check(fmt.Sprintf(`document.getElementById(%q).checkVisibility({ visibilityProperty: true }) === %v`, id, want),
				fmt.Sprintf("%s visible = %v", id, want))
		}
	}
	shown("free free-points metric-time stage", true)
	shown("typing-area keyboard restart layout hands-toggle metric-wpm metric-progress metric-errors metric-recall compare result", false)
	b.check(`document.getElementById('stage').value === 'points'`, "the stage of the plan")
	b.check(`document.querySelectorAll('#free-points li').length === 3`, "three points")
	for _, kind := range []string{"paste", "drop"} {
		b.check(fmt.Sprintf(`!document.getElementById('free-input').dispatchEvent(new Event(%q, { cancelable: true }))`, kind), kind+" is blocked")
	}
	b.click("#free-done")
	b.status("free-status", "Error: Type your answer first.")

	// The clock starts with the typing.
	b.clock()
	advance := func(seconds int) { b.eval(fmt.Sprintf(`window.fakeNow += %d`, seconds*1000), nil) }
	advance(100) // reading the points is not counted
	b.typeText(typed[:1])
	advance(42)
	b.wait(`document.getElementById('metric-time').textContent === '0:42'`)
	b.typeText(typed[1:])
	b.checkWidth("Free typing")

	// Done: what was typed, the answer and the points side by side.
	b.click("#free-done")
	b.wait(`!document.getElementById('compare').hidden`)
	if got := b.text("#compare-typed"); got != typed {
		t.Errorf("typed = %q", got)
	}
	if got := b.text("#compare-answer"); got != answer {
		t.Errorf("answer = %q", got)
	}
	b.checkWidth("Compare")
	b.click("#compare-points label:nth-child(1) input")
	b.click("#compare-points label:nth-child(2) input")
	b.click("#compare-save")
	b.saved()
	b.check(`document.getElementById('compare-typed').textContent === '' && document.getElementById('free-input').value === ''`, "what was typed is gone")
	b.has("result-recall-label", "Points covered")
	b.has("result-recall", "2 of 3")
	b.has("result-missed", "Learned to delegate")
	b.status("result-plan", "Not passed: a review needs 80% of the key points. It returns on "+
		time.Now().AddDate(0, 0, 1).Format("Jan 2")+".")
	shown("repeat feedback-generate speak-hear speak-repeat", false)
	shown("speak-say", true) // a fail offers the steps too; not Chrome, so step 1 only
	b.has("result-time", "0:42")
	saved(`"seconds":42,`)
	saved(`"stage":"points","asked":3,"recalled":2,"predicted":3`)
	b.has("result-predicted", "3 of 3")
	if got := a.do(t, "GET", "/api/data", "", 200); strings.Contains(got, "zebra") {
		t.Error("what was typed was saved")
	}

	// The question alone, then out loud.
	b.choose("stage", "question")
	b.wait(`!document.getElementById('free').hidden`)
	shown("free-points result", false)
	b.eval(`(document.getElementById('free-input').focus(), true)`, nil)
	b.typeText(typed)
	b.click("#free-done")
	for i := 1; i <= 3; i++ {
		b.click(fmt.Sprintf("#compare-points label:nth-child(%d) input", i))
	}
	b.click("#compare-save")
	b.saved()
	b.wait(`!document.getElementById('speak').hidden`)
	shown("speak-say", true)
	shown("speak-rating compare result-recall-lists speak-hear speak-repeat", false) // not Chrome: step 1 only
	b.has("speak-guide", "Aim for 60 to 120 seconds.")
	b.click("#speak-start")
	b.has("speak-start", "Stop")
	advance(75)
	b.wait(`document.getElementById('speak-clock').textContent === '1:15'`)
	b.has("speak-guide", "A good length.")
	b.click("#speak-start")
	b.status("speak-status", "Speaking time saved.")
	shown("speak-rating", true)
	shown("result-recall-lists", false) // hidden until the user asks
	b.click("#speak-show")
	shown("result-recall-lists", true)
	b.click(`#speak-rating input[value="4"]`)
	b.status("speak-status", "Rating saved.")
	saved(`"spoken":75,"natural":4`)
	b.checkWidth("Saying it aloud")

	// A typed stage comes back as before, and Progress tells what happened.
	b.choose("stage", "full")
	b.wait(`!document.getElementById('typing-area').hidden`)
	shown("typing-area keyboard restart metric-wpm", true)
	shown("free compare result metric-time speak", false)
	b.click(`a[data-page="progress"]`)
	b.wait(`document.getElementById('page-progress').textContent.includes('Question only: 3 of 3 points · said aloud 1:15, natural 4/5')`)
	b.noErrors()
	a.stop()
}
