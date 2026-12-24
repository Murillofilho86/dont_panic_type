//go:build e2e

package e2e_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A library text that was never practiced has its own border and says so, until a
// session of it is saved.
func TestNotPractisedYet(t *testing.T) {
	b := newPracticeBrowser(t)
	xdg := t.TempDir()
	text := func(id, title, created string) string {
		return fmt.Sprintf(`{"id":%q,"title":%q,"kind":"topic","body":"ab","created":%q}`, id, title, created)
	}
	// Done has a session. Old and Again have one of an older version, which knows only the
	// title; the one of Again is older than the text, so it was another text.
	session := func(title, more string) string {
		return fmt.Sprintf(`{"date":"2026-02-01T10:00:00Z","title":%q,"wpm":40,"accuracy":95,"seconds":9%s}`, title, more)
	}
	seedTexts(t, xdg, "") // creates the folder
	data := `{"texts":[` + strings.Join([]string{
		text("t1", "Done", "2026-01-02T10:00:00Z"), text("t2", "Old", "2026-01-02T10:00:00Z"),
		text("t3", "Again", "2026-03-02T10:00:00Z"), text("t4", "New", "2026-01-02T10:00:00Z"),
	}, ",") + `],"sessions":[` + strings.Join([]string{
		session("Renamed since", `,"textId":"t1","kind":"topic","stage":"full"`), session("Old", ""), session("Again", ""),
	}, ",") + `]}`
	if err := os.WriteFile(filepath.Join(xdg, "dont-panic-type", "data.json"), []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	a := open(t, b, xdg)
	b.libraryCount(4)
	marked := func(want ...string) {
		t.Helper()
		b.wait(fmt.Sprintf(`[...document.querySelectorAll('#library li')]
			.filter((li) => li.querySelector('.unpractised-mark')?.textContent === 'Not practiced yet' && li.matches('.unpractised'))
			.map((li) => li.querySelector('h3').textContent).sort().join() === %q`, strings.Join(want, ",")))
		b.check(`(() => { const color = (li) => getComputedStyle(li).borderLeftColor;
			const [fresh, done] = ['.unpractised', ':not(.unpractised)'].map((s) => document.querySelector('#library li' + s));
			return getComputedStyle(fresh).borderLeftStyle === 'solid' && color(fresh) !== color(done); })()`, "another border color")
	}
	marked("Again", "New")
	b.checkWidth("Library with new texts")

	b.click(`#library button[aria-label="Practice New"]`)
	b.practising("New")
	b.clock()
	b.finish(newRun("ab"), 200)
	b.saved()
	b.click(`a[data-page="texts"]`)
	marked("Again")
	b.noErrors()
	a.stop()
}
