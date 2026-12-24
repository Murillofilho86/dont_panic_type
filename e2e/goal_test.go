//go:build e2e

package e2e_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

// predict answers the question before a recall, or skips it if count is "", and
// waits for the typing to get the focus.
func (b *browser) predict(count string) {
	b.t.Helper()
	b.wait(`document.getElementById('predict').checkVisibility() && document.activeElement.id === 'predict-count'`)
	if count == "" {
		b.click("#predict-skip")
	} else {
		b.fill("predict-count", count)
		b.click(`#predict button[type="submit"]`)
	}
	b.wait(`!document.getElementById('predict').checkVisibility() &&
		['typing-input', 'free-input'].includes(document.activeElement.id)`)
}

// One goal per full text, and a prediction before a recall (E7).
func TestGoalsAndPredictions(t *testing.T) {
	b := newPracticeBrowser(t)
	xdg := t.TempDir()
	var past []session
	for i, s := range []struct {
		level         string
		wpm, accuracy float64
	}{{"beginner", 30, 93}, {"beginner", 30, 94}, {"beginner", 30, 95}, {"advanced", 400, 98}, {"advanced", 401, 98},
		{"advanced", 402, 98}, {"intermediate", 40, 99}, {"intermediate", 40, 99}} {
		past = append(past, session{Date: time.Now().AddDate(0, 0, i-10).Format(time.RFC3339), Title: "T", Kind: "builtin",
			Level: s.level, Stage: "full", WPM: s.wpm, Accuracy: s.accuracy, Seconds: 60})
	}
	seed(t, xdg, past)
	a := open(t, b, xdg)
	builtin := func(level string) {
		t.Helper()
		b.click(`a[data-page="texts"]`)
		b.choose("level", level)
		b.click("#builtin-practice")
		b.practising("")
	}
	last := func() map[string]any {
		t.Helper()
		var d struct{ Sessions []map[string]any }
		if err := json.Unmarshal([]byte(a.do(t, "GET", "/api/data", "", 200)), &d); err != nil {
			t.Fatal(err)
		}
		return d.Sessions[len(d.Sessions)-1]
	}
	typeAll := func() {
		t.Helper()
		b.clock()
		b.finish(newRun(b.text("#practice-text")), 200) // 60 WPM, without errors
		b.saved()
	}

	// Below 96%: one more point of accuracy.
	builtin("beginner")
	b.status("goal", "Goal: 95% accuracy")
	b.checkWidth("Practice with a goal")
	typeAll()
	b.status("result-goal", "Goal reached by 5 points: 100% accuracy, goal 95%.")
	if got := last(); got["goalAccuracy"] != 95.0 || got["goalWpm"] != nil || got["predicted"] != nil {
		t.Errorf("session = %v", got)
	}
	// The next goal counts that session too.
	b.click("#restart")
	b.status("goal", "Goal: 96.5% accuracy")

	// At 96% or more: two more WPM.
	builtin("advanced")
	b.status("goal", "Goal: 403 WPM, keeping 96% accuracy")
	typeAll()
	b.status("result-goal", "Goal missed by 343 WPM: 60 WPM, goal 403.")
	if got := last(); got["goalWpm"] != 403.0 {
		t.Errorf("session = %v", got)
	}

	// Two sessions are not enough, and a weekly check has no goal.
	builtin("intermediate")
	b.wait(`document.getElementById('goal').textContent === ''`)
	b.click(`a[data-page="texts"]`)
	b.choose("level", "beginner")
	b.click("#check-practice")
	b.practising("Beginner: Weekly check")
	typeAll()
	b.check(`document.getElementById('goal').textContent === '' && document.getElementById('result-goal').textContent === ''`,
		"no goal in a check")

	// Before a recall, the question takes the place of the numbers.
	builtin("beginner")
	body := b.text("#practice-text")
	recall := func(stage string) int {
		t.Helper()
		b.choose("stage", stage)
		b.wait(`document.getElementById('predict').checkVisibility() && !document.getElementById('metric-recall').checkVisibility()`)
		var asked int
		b.eval(`Number(document.getElementById('predict-count').max)`, &asked)
		b.has("predict-label", fmt.Sprintf("How many of the %d hidden words will you remember?", asked))
		b.check(`document.getElementById('goal').textContent === ''`, "a recall has no goal")
		b.eval(`(document.getElementById('predict-count').focus(), true)`, nil)
		return asked
	}
	typeRecall := func() {
		t.Helper()
		b.typeText(body)
		b.saved()
	}
	asked := recall("letters")
	b.checkWidth("The question")
	b.predict("2")
	b.check(`document.getElementById('metric-recall').checkVisibility()`, "the numbers are back")
	typeRecall()
	b.has("result-predicted", fmt.Sprintf("2 of %d", asked))
	if got := last(); got["predicted"] != 2.0 || got["asked"] != float64(asked) || got["goalAccuracy"] != nil {
		t.Errorf("session = %v", got)
	}

	// Zero is an answer; skipping is not.
	b.click("#restart")
	b.predict("0")
	typeRecall()
	if got := last(); got["predicted"] != 0.0 {
		t.Errorf("session = %v", got)
	}
	b.click("#restart")
	b.predict("")
	typeRecall()
	b.check(`!document.getElementById('result-predicted').checkVisibility()`, "no prediction to show")
	if got := last(); got["predicted"] != nil {
		t.Errorf("session = %v", got)
	}

	// Typing without answering skips it too.
	b.click("#restart")
	b.wait(`document.getElementById('predict').checkVisibility()`)
	b.eval(`(document.getElementById('typing-input').focus(), true)`, nil)
	b.typeText(body[:1])
	b.check(`!document.getElementById('predict').checkVisibility() && document.getElementById('metric-recall').checkVisibility()`,
		"skipped by typing")

	b.click(`a[data-page="progress"]`)
	b.wait(`document.getElementById('predictions').checkVisibility()`)
	if got := b.text("#predictions"); !strings.HasSuffix(got, "less than you remember, from your last 2 predictions.") {
		t.Errorf("predictions = %q", got)
	}
	b.checkWidth("Progress with predictions")
	b.noErrors()
	a.stop()
}
