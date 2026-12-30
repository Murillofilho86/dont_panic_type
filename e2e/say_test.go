//go:build e2e

package e2e_test

import (
	"fmt"
	"strings"
	"testing"
)

// TestSaySteps follows the three steps of saying a text aloud (SPEC 3.5) after a
// recall stage: after a pass and after a fail, in Chrome with an English voice.
func TestSaySteps(t *testing.T) {
	b := newPracticeBrowser(t)
	b.brands("Not)A;Brand", "Chromium", "Google Chrome")
	b.fakeVoice()
	xdg := t.TempDir()
	seedTexts(t, xdg, `{"id":"t1","title":"Answer: Hello","kind":"answer","body":"Hello there. Bye now!","level":"beginner"}`)
	a := open(t, b, xdg)
	b.libraryCount(1)
	b.click(`#library button[aria-label^="Practice"]`)
	b.practising("")
	shown := func(ids string, want bool) {
		t.Helper()
		for _, id := range strings.Fields(ids) {
			b.check(fmt.Sprintf(`document.getElementById(%q).checkVisibility({ visibilityProperty: true }) === %v`, id, want),
				fmt.Sprintf("%s visible = %v", id, want))
		}
	}
	above := func(first, second string) {
		t.Helper()
		b.check(fmt.Sprintf(`document.getElementById(%q).getBoundingClientRect().top < document.getElementById(%q).getBoundingClientRect().top`, first, second),
			first+" comes before "+second)
	}
	spoken := func(want string) {
		t.Helper()
		b.check(fmt.Sprintf(`JSON.stringify(window.spoken.map((u) => u.text)) === %q`, want), "read "+want)
	}
	typeAll := func(text string) {
		t.Helper()
		b.eval(`(document.getElementById('typing-input').focus(), true)`, nil)
		b.typeText(text)
		b.saved()
	}

	// Full text has no steps, not even in the result.
	typeAll("Hello there. Bye now!")
	shown("speak", false)
	b.choose("stage", "letters")
	shown("speak", false)

	// A pass: say it from memory, listen, repeat. The text is hidden until Show.
	typeAll("Hello there. Bye now!")
	b.wait(`!document.getElementById('speak').hidden`)
	shown("speak-say speak-hear speak-repeat", true)
	above("speak-say", "speak-hear")
	above("speak-hear", "speak-repeat")
	shown("typing-area result-recall-lists", false)
	b.checkWidth("The steps after a pass")

	// Step 2: the whole text, as Listen reads it.
	b.has("speak-listen", "Listen to the whole text")
	if got := b.text("#speak-hear-note"); got != "Online voice: Chrome sends the text to Google." {
		t.Errorf("note = %q", got)
	}
	b.eval(`window.spoken = []`, nil)
	b.click("#speak-listen")
	b.has("speak-listen", "Stop")
	spoken(`["Hello there.","Bye now!"]`)
	b.click("#speak-listen")
	b.has("speak-listen", "Listen to the whole text")
	b.check(`window.reading.length === 0`, "Stop ends the reading")

	// Step 3: one sentence, then it waits.
	b.eval(`window.spoken = []`, nil)
	b.has("speak-count", "2 sentences")
	b.check(`document.getElementById('speak-again').disabled`, "nothing to play again yet")
	b.click("#speak-next")
	b.has("speak-count", "Sentence 1 of 2")
	b.has("speak-next", "Next sentence")
	spoken(`["Hello there."]`)
	b.click("#speak-again")
	spoken(`["Hello there.","Hello there."]`)
	b.click("#speak-next")
	b.has("speak-count", "Sentence 2 of 2")
	spoken(`["Hello there.","Hello there.","Bye now!"]`)
	b.check(`document.getElementById('speak-next').disabled && !document.getElementById('speak-again').disabled`, "the last sentence")
	b.check(`window.rates.every((rate) => rate === 1)`, "the normal speed")

	// Slower is for steps 2 and 3, and it is kept in a cookie.
	b.click("#speak-slower")
	b.check(`document.cookie.includes('dpt-slower=on')`, "Slower is kept")
	b.click("#speak-again")
	b.check(`window.rates.at(-1) === 0.8`, "step 3 is slower")
	b.click("#speak-listen") // it stops the sentence
	b.click("#speak-listen")
	b.check(`window.rates.at(-1) === 0.8 && window.spoken.at(-1).text === 'Bye now!'`, "step 2 is slower")
	b.click("#speak-slower")
	b.check(`document.cookie.includes('dpt-slower=off')`, "back to the normal speed")
	b.click("#speak-listen")
	b.click("#speak-listen")
	b.check(`window.rates.at(-1) === 1`, "the normal speed again")
	b.eval(`window.endReading()`, nil)
	b.check(`!/Stop/.test(document.getElementById('speak-listen').textContent)`, "the reading ended")

	// Step 1 is the only one that saves. Show brings the text back.
	b.click("#speak-start")
	b.click("#speak-start")
	b.status("speak-status", "Speaking time saved.")
	if got := sessions(t, xdg); got[1].Spoken != 1 || got[0].Spoken != 0 {
		t.Errorf("spoken = %d and %d, want 0 and 1", got[0].Spoken, got[1].Spoken)
	}
	shown("typing-area result-recall-lists", false)
	b.click("#speak-show")
	shown("typing-area", true)
	b.has("speak-show", "Hide the text")
	b.click("#speak-show")
	shown("typing-area", false)

	// A new run takes the steps away, and shows the text.
	b.click("#restart")
	shown("speak", false)
	shown("typing-area", true)
	b.check(`window.reading.length === 0`, "nothing is read")

	// A fail: the right version comes first, and saying it comes last.
	typeAll("Hxxello txxhere. Bye now!")
	b.has("result-recall", "2 of 4")
	b.wait(`!document.getElementById('speak').hidden`)
	above("speak-hear", "speak-repeat")
	above("speak-repeat", "speak-say")
	shown("typing-area", false)
	b.checkWidth("The steps after a fail")
	b.noErrors()
	a.stop()
}
