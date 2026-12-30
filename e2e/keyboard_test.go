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

const (
	boardShown = `(() => { const s = getComputedStyle(document.getElementById('keyboard'));
		return s.display !== 'none' && s.visibility === 'visible'; })()`
	boardGone = `getComputedStyle(document.getElementById('keyboard')).display === 'none'`
)

// shown checks whether the keyboard is on screen, and whether it lights a key.
func (b *browser) keyboardShown(want bool, what string) {
	b.t.Helper()
	b.check(fmt.Sprintf(`%s === %v`, boardShown, want), what+": keyboard shown")
	if got := b.value(nextKeys) != ""; want && !got {
		b.t.Errorf("%s: no key is lit", what)
	}
}

// The keyboard fades (E15): less help on screen, kept apart in the data.
func TestKeyboardHelp(t *testing.T) {
	b := newPracticeBrowser(t)
	xdg := t.TempDir()
	var past []session
	for i := 0; i < 3; i++ { // typed with the keyboard always shown: a goal of 94%
		past = append(past, session{Date: time.Now().AddDate(0, 0, i-10).Format(time.RFC3339), Title: "T", Kind: "builtin",
			Level: "beginner", Stage: "full", WPM: 30, Accuracy: 93, Seconds: 60})
	}
	seed(t, xdg, past)
	a := open(t, b, xdg)
	b.click(`a[data-page="texts"]`)
	b.choose("level", "beginner")
	b.click("#builtin-practice")
	b.practising("")
	b.status("goal", "Goal: 94% accuracy")

	// Always is the default.
	b.check(`document.getElementById('keyboard-help').value === 'always'`, "default help")
	b.keyboardShown(true, "always")
	body := b.text("#practice-text")

	// After a mistake: hidden until a wrong key, then the right key is lit, then hidden again.
	b.choose("keyboard-help", "mistake")
	b.check(`document.cookie.includes('dpt-keyboard=mistake')`, "kept in a cookie")
	b.keyboardShown(false, "after a mistake, before typing")
	b.typeText(body[:1])
	b.keyboardShown(false, "after a right key")
	b.typeText("@") // no text of the app has it
	b.keyboardShown(true, "after a wrong key")
	b.typeText("@")
	b.keyboardShown(true, "still wrong")
	b.typeText(body[1:2])
	b.keyboardShown(false, "after the next right key")

	// Changing the help of a text that was started begins it again.
	b.choose("keyboard-help", "off")
	b.check(`document.getElementById('metric-progress').textContent === '0%'`, "the text began again")
	b.check(boardGone, "off: no keyboard")
	b.check(`document.getElementById('hands-toggle').disabled`, "off: no hands to turn off")
	b.status("goal", "") // nothing was typed with this help yet
	b.wait(`document.getElementById('goal').textContent === ''`)
	b.eval(`(document.getElementById('typing-input').focus(), true)`, nil)
	b.typeText("@")
	b.check(boardGone, "off: not even after a wrong key")

	// The Caps Lock notice shows whatever the help.
	b.keyWithCaps("CapsLock", false, true)
	b.check(`document.getElementById('caps-hint').textContent === 'Caps Lock is on'`, "caps notice with the keyboard off")
	b.keyWithCaps("CapsLock", true, true)

	// The session is saved with its help, and Progress compares like with like.
	b.clock()
	b.finish(newRun(b.text("#practice-text")), 200)
	b.saved()
	got := sessions(t, xdg)
	if len(got) != 4 || got[3].Keyboard != "off" || got[0].Keyboard != "" {
		t.Fatalf("sessions = %+v", got)
	}

	b.click(`a[data-page="progress"]`)
	b.wait(`!document.getElementById('progress-content').hidden && document.getElementById('progress-keyboard').textContent.startsWith('Keyboard: Off')`)
	// Only the one session typed with the keyboard off is averaged: the others were typed at 30 WPM.
	b.check(`Number(document.getElementById('stats-wpm').textContent) > 55`, "the average is that of the session typed with the same help")
	if note := b.text("#progress-keyboard"); !strings.HasPrefix(note, "Keyboard: Off. 3 counted sessions typed with other keyboard help are left out") {
		t.Errorf("note = %q", note)
	}
	b.check(`document.getElementById('stats-sessions').textContent === '4'`, "every session is still counted in the total")
	b.choose("keyboard-help", "always") // on the Practice screen: back to the usual help
	b.noErrors()
	a.stop()
}

// A text that is not in the plan reopens at the stage of its last session (E15.3).
func TestReopenAtLastStage(t *testing.T) {
	b := newPracticeBrowser(t)
	xdg := t.TempDir()
	const body = "The brown fox jumps. It is quick, isn't it? A lazy dog sleeps."
	dir := filepath.Join(xdg, "dont-panic-type")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	data := `{"texts":[
		{"id":"a","title":"Free answer","kind":"answer","body":"` + body + `","level":"beginner"},
		{"id":"b","title":"Planned answer","kind":"answer","body":"` + body + `","level":"beginner","plan":{"on":true,"last":"2026-12-01"}},
		{"id":"c","title":"Points answer","kind":"answer","body":"` + body + `","level":"beginner"},
		{"id":"d","title":"New answer","kind":"answer","body":"` + body + `","level":"beginner"}],
		"sessions":[
		{"date":"2026-12-02T10:00:00Z","title":"Free answer","textId":"a","kind":"answer","stage":"full","wpm":40,"accuracy":95,"seconds":30},
		{"date":"2026-12-03T10:00:00Z","title":"Free answer","textId":"a","kind":"answer","stage":"letters","asked":12,"recalled":9,"seconds":30},
		{"date":"2026-12-03T10:00:00Z","title":"Planned answer","textId":"b","kind":"answer","stage":"gaps","asked":4,"recalled":4,"seconds":30},
		{"date":"2026-12-03T10:00:00Z","title":"Points answer","textId":"c","kind":"answer","stage":"points","asked":3,"recalled":3,"seconds":30}]}`
	if err := os.WriteFile(filepath.Join(dir, "data.json"), []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	a := open(t, b, xdg)
	b.libraryCount(4)
	start := func(title, want, why string) {
		t.Helper()
		b.click("a[data-page=\"texts\"]")
		b.click(fmt.Sprintf(`#library button[aria-label="Practice %s"]`, title))
		b.wait(fmt.Sprintf(`!document.getElementById('page-practice').hidden && document.getElementById('practice-title').textContent === %q`, title))
		b.wait(fmt.Sprintf(`document.getElementById('stage').value === %q`, want))
		time.Sleep(300 * time.Millisecond) // a late move to another stage would show by now
		if got := b.value(`document.getElementById('stage').value`); got != want {
			t.Errorf("%s: opens in %q, want %q", why, got, want)
		}
	}
	start("Free answer", "letters", "the stage of its last session")
	b.check(`document.getElementById('predict').checkVisibility()`, "asks for a prediction, as in any recall")
	start("Planned answer", "full", "a text in the plan keeps the stage of the plan")
	start("Points answer", "full", "key points are not possible without them")
	start("New answer", "full", "a text with no session")
	b.noErrors()
	a.stop()
}
