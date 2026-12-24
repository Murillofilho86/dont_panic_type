//go:build e2e

package e2e_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// Progress of one text of the library (E8).
func TestTextProgress(t *testing.T) {
	b := newPracticeBrowser(t)
	xdg := t.TempDir()
	seedTexts(t, xdg, "") // creates the folder
	text := func(id, title string) string {
		return fmt.Sprintf(`{"id":%q,"title":%q,"kind":"answer","body":"ab","created":"2026-01-01T10:00:00Z"}`, id, title)
	}
	session := func(day int, title, more string) string {
		return fmt.Sprintf(`{"date":"2026-02-%02dT10:00:00Z","title":%q,"level":"beginner","seconds":60%s}`, day, title, more)
	}
	of := func(id, stage string, rest string) string {
		return fmt.Sprintf(`,"textId":%q,"kind":"answer","stage":%q%s`, id, stage, rest)
	}
	data := `{"texts":[` + text("t1", "Answer: Why here?") + `,` + text("t2", "Answer: Bees") + `,` + text("t3", "Never typed") + `],"sessions":[` +
		session(1, "Answer: Bees", of("t2", "full", `,"wpm":20,"accuracy":90`)) + `,` +
		session(2, "Answer: Why here?", of("t1", "full", `,"wpm":40,"accuracy":92`)) + `,` +
		session(3, "Answer: Why here?", of("t1", "gaps", `,"asked":15,"recalled":9,"predicted":12`)) + `,` +
		session(4, "Answer: Why here?", of("t1", "points", `,"asked":3,"recalled":2,"spoken":95,"natural":2`)) + `,` +
		session(5, "Answer: Why here?", of("t1", "gaps", `,"asked":15,"recalled":15`)) + `,` +
		session(6, "Answer: Why here?", of("t1", "full", `,"wpm":50,"accuracy":97`)) + `,` +
		session(7, "Beginner: Built in", `,"kind":"builtin","stage":"full","wpm":70,"accuracy":99`) + `,` +
		session(8, "Drill: p", `,"kind":"drill","stage":"full","targets":"p","wpm":30,"accuracy":90`) + `,` +
		session(9, "Beginner: Weekly check", `,"kind":"check","stage":"full","wpm":60,"accuracy":96`) + `]}`
	if err := os.WriteFile(filepath.Join(xdg, "dont-panic-type", "data.json"), []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	a := open(t, b, xdg)
	b.progressPage()
	b.wait(`document.querySelectorAll('#session-rows tr').length === 9`)
	if got, want := b.list(`[...document.querySelectorAll('#progress-level optgroup option')].map((o) => o.textContent)`),
		[]string{"Answer: Why here?", "Answer: Bees"}; !slices.Equal(got, want) {
		t.Errorf("texts = %q, want the last practised first: %q", got, want)
	}
	visible := func(id string) string { return fmt.Sprintf(`document.getElementById(%q).checkVisibility()`, id) }
	others := []string{"progress-weak", "progress-checks", "predictions", "progress-drilled"}
	for _, id := range others {
		b.check(visible(id), id+" is shown for a level")
	}
	b.check(`!`+visible("text-progress"), "no lines for a level")

	b.choose("progress-level", "text:t1")
	b.wait(`document.querySelectorAll('#session-rows tr').length === 5`)
	want := []string{
		"Full text (2 sessions): from 40 WPM at 92% to 50 WPM at 97%.",
		"Gaps (2 sessions): from 9 of 15 words to 15 of 15 words.",
		"Key points (1 session): 2 of 3 points.",
		"Said aloud (1 time): 1:35, natural 2/5.",
	}
	if got := b.list(`[...document.querySelectorAll('#text-progress li')].map((li) => li.textContent)`); !slices.Equal(got, want) {
		t.Errorf("lines = %q, want %q", got, want)
	}
	if got, want := b.summary(), []string{"45", "50", "94.5%", "5", "5 min", ""}; !slices.Equal(got, want) {
		t.Errorf("summary = %q, want %q", got, want)
	}
	b.dots(2)
	for _, id := range append(others, "progress-none", "progress-level-note", "stats-trend") {
		b.check(`!`+visible(id), id+" is hidden")
	}
	b.check(`document.getElementById('progress-level').value === 'text:t1'`, "the text stays chosen")
	b.has("sessions-caption", "Sessions of this text, newest first")
	b.has("stats-sessions-label", "Sessions")
	b.checkWidth("Progress of one text")

	// Back to a level.
	b.choose("progress-level", "beginner")
	b.wait(`document.querySelectorAll('#session-rows tr').length === 9`)
	b.check(visible("progress-weak")+` && !`+visible("text-progress"), "the level again")
	b.has("sessions-caption", "All sessions, newest first")
	b.has("stats-sessions-label", "All sessions")
	b.noErrors()
	a.stop()
}
