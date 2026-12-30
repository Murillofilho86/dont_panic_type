//go:build e2e

package e2e_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestWarmup types the hard words of a text before the text itself (E16).
func TestWarmup(t *testing.T) {
	b := newPracticeBrowser(t)
	xdg := t.TempDir()
	const body = "We plan the work and serve the user well."
	seedTexts(t, xdg, "") // creates the folder
	earlier := func(day int) string {
		return fmt.Sprintf(`{"date":"2026-02-%02dT10:00:00Z","title":"Answer: Plans","textId":"t1","kind":"answer","level":"beginner",`+
			`"stage":"full","layout":"us","wpm":40,"accuracy":95,"seconds":60,"keys":{},"words":{"plan":2,"serve":1}}`, day)
	}
	data := `{"texts":[{"id":"t1","title":"Answer: Plans","kind":"answer","body":"` + body + `","level":"beginner","created":"2026-01-01T10:00:00Z"}],` +
		`"sessions":[` + earlier(1) + `,` + earlier(2) + `]}`
	if err := os.WriteFile(filepath.Join(xdg, "dont-panic-type", "data.json"), []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	a := open(t, b, xdg)
	b.libraryCount(1)
	shown := func(ids string, want bool) {
		t.Helper()
		for _, id := range strings.Fields(ids) {
			b.check(fmt.Sprintf(`document.getElementById(%q).checkVisibility() === %v`, id, want), fmt.Sprintf("%s visible = %v", id, want))
		}
	}
	practise := func() {
		t.Helper()
		b.click(`a[data-page="texts"]`)
		b.click(`#library button[aria-label^="Practice"]`)
		b.practising("")
	}

	// The words missed before are offered, and the text can still be typed without them.
	practise()
	b.wait(`!document.getElementById('warmup').hidden`)
	b.has("warmup-line", "Warm up: 2 words")
	shown("warmup-start warmup-skip", true)
	shown("warmup-text", false)
	b.checkWidth("Warm-up offered")

	// Start: the words twice, the second time in the opposite order, with the keys of the text.
	b.click("#warmup-start")
	b.has("warmup-text", "plan serve serve plan")
	b.check(`document.activeElement.id === 'typing-input'`, "the keys go on to the same field")
	b.typeText("plx") // a wrong key counts for nothing
	b.check(`document.querySelector('#warmup-text .wrong') !== null`, "the wrong key shows")
	b.check(`document.getElementById('metric-errors').textContent === '0' && document.getElementById('metric-progress').textContent === '0%'`,
		"the text is not touched")
	b.typeText("an serve serve plan")
	b.has("warmup-line", "Warm-up done. Now type the text.")
	b.check(`document.getElementById('metric-progress').textContent === '0%'`, "the clock and the text wait for their own key")
	b.typeText(body)
	shown("warmup", false)
	b.saved()
	got := sessions(t, xdg)
	if len(got) != 3 || got[2].Warmup != "plan serve" || len(got[2].Keys) != 0 {
		t.Errorf("session = %+v", got[len(got)-1])
	}

	// Restart does not offer it again.
	b.click("#restart")
	shown("warmup", false)

	// Another time, Skip. It lasts until another text is opened.
	practise()
	b.wait(`!document.getElementById('warmup').hidden`)
	b.click("#warmup-skip")
	shown("warmup", false)
	b.eval(`(document.getElementById('typing-input').focus(), true)`, nil)
	b.typeText(body)
	b.saved()
	if got = sessions(t, xdg); len(got) != 4 || got[3].Warmup != "" {
		t.Errorf("the session after Skip = %+v", got[len(got)-1])
	}
	b.click("#restart")
	shown("warmup", false)

	// Not in a recall stage, which would show the words that are hidden.
	practise()
	b.wait(`!document.getElementById('warmup').hidden`)
	b.choose("stage", "gaps")
	shown("warmup", false)

	// Progress of the text says what is still needed to compare.
	b.progressPage()
	b.choose("progress-level", "text:t1")
	b.wait(`[...document.querySelectorAll('#text-progress li')].some((li) => li.textContent === 'Warm-up: 2 more sessions with a warm-up to compare.')`)
	b.noErrors()
	a.stop()
}
