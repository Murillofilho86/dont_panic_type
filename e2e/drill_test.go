//go:build e2e

package e2e_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"
)

// The drill built on the page, without an LLM, and what it changed (E6).
func TestDrill(t *testing.T) {
	b := newPracticeBrowser(t)
	xdg := t.TempDir()
	// x and z are missed most, q is slow, and Space does not count.
	stats := map[string]keyStat{
		"x": {Typed: 20, Missed: 8}, "z": {Typed: 20, Missed: 6}, " ": {Typed: 100, Missed: 60},
		"e": {Typed: 200, Missed: 1, MS: 200 * 150, Timed: 200}, "q": {Typed: 30, MS: 30 * 600, Timed: 30},
	}
	var before []session
	for i := range 5 {
		before = append(before, session{Date: time.Now().AddDate(0, 0, i-10).Format(time.RFC3339), Title: "T", Kind: "builtin",
			Level: "beginner", WPM: 40, Accuracy: 95, Seconds: 60, KeyStats: stats})
	}
	seed(t, xdg, before)
	a := open(t, b, xdg) // without an LLM

	offered := func() {
		t.Helper()
		b.wait(`document.getElementById('today').checkVisibility() && document.querySelectorAll('#today-drill li').length === 1`)
		if got := b.value(`document.querySelector('#today-drill h3').textContent`); got != "Drill: x z q" {
			t.Errorf("offered = %q", got)
		}
	}
	offered()
	b.check(`document.getElementById('drill-generate').disabled && !document.getElementById('drill-practice').disabled`,
		"only the drill built here works")
	b.checkWidth("Today with a drill")

	// From the panel, then from Today.
	b.click("#drill-practice")
	b.practising("Drill: x z q")
	b.click(`a[data-page="texts"]`)
	offered() // opening it is not doing it
	b.click(`#today-drill button[aria-label="Start Drill: x z q"]`)
	b.practising("Drill: x z q")
	text := b.text("#practice-text")
	for _, key := range []string{"x", "z", "q"} {
		if !strings.Contains(text, key) {
			t.Errorf("no %s in %q", key, text)
		}
	}
	if n := len(strings.Fields(text)); n < 25 {
		t.Errorf("%d words: %q", n, text)
	}
	b.clock()
	b.finish(newRun(text), 100)
	b.saved()
	all := sessions(t, xdg)
	if got := all[len(all)-1]; got.Kind != "drill" || got.Targets != "x z q" || got.TextID != "" {
		t.Errorf("session = %+v", got)
	}

	// One a day.
	b.click(`a[data-page="texts"]`)
	b.wait(`!document.getElementById('today').checkVisibility()`)

	// Progress says what is missing, and then what changed.
	effects := func(want ...string) {
		t.Helper()
		b.click(`a[data-page="progress"]`)
		quoted, _ := json.Marshal(want)
		b.wait(`document.getElementById('progress-drilled').checkVisibility() &&
			JSON.stringify([...document.querySelectorAll('#drilled-keys li')].map((li) => li.textContent)) === ` +
			"JSON.stringify(" + string(quoted) + ")")
	}
	effects("x: 40% before, 5 more sessions to compare", "z: 30% before, 5 more sessions to compare",
		"q: 0% before, 5 more sessions to compare")
	b.checkWidth("Progress with drilled keys")
	for i := range 5 {
		s := session{Date: time.Now().Add(time.Duration(i+1) * time.Minute).Format(time.RFC3339), Title: "T", Kind: "builtin",
			Level: "beginner", WPM: 40, Accuracy: 95, Seconds: 60, KeyStats: map[string]keyStat{"x": {Typed: 10, Missed: 1}}}
		body, err := json.Marshal(s)
		if err != nil {
			t.Fatal(err)
		}
		a.do(t, "POST", "/api/sessions", string(body), 201)
	}
	b.click(`a[data-page="texts"]`)
	effects("x: 40% before, 10% after", "z: 30% before, not typed after", "q: 0% before, not typed after")
	b.noErrors()
	a.stop()
	if got := sessions(t, xdg); !slices.ContainsFunc(got, func(s session) bool { return s.Targets == "x z q" }) {
		t.Error("the targets are gone")
	}
}
