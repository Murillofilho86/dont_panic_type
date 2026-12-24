//go:build e2e

package e2e_test

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// secret checks that nothing on the screen tells the next character.
func (b *browser) secret(want bool) {
	b.t.Helper()
	if got := b.value(nextKeys) + b.value(activeFingers); (got == "") != want {
		b.t.Errorf("the keyboard and hands show %q, want them to rest: %v", got, want)
	}
	if got := b.text("#dead-hint"); want && got != "" {
		b.t.Errorf("dead-key hint = %q", got)
	}
}

func TestRecall(t *testing.T) {
	b := newPracticeBrowser(t)
	xdg := t.TempDir()
	const body = "The brown fox jumps. It is quick, isn't it? A lazy dog sleeps."
	seedTexts(t, xdg, `{"id":"t1","title":"Answer: Foxes","kind":"answer","body":"`+body+`","level":"beginner","input":"Foxes?"}`)
	a := open(t, b, xdg)
	b.libraryCount(1)
	b.click(`#library button[aria-label^="Practice"]`)
	b.practising("")
	b.chooseLayout("us-intl") // the apostrophe is a dead key
	b.check(`document.getElementById('stage').value === 'full' && !document.getElementById('metric-recall').checkVisibility()`, "opens in Full text")
	b.typeText("The")

	// First letters: changing the stage starts again, and hides what is not typed yet.
	b.choose("stage", "letters")
	const hidden = "T__ b____ f__ j____. I_ i_ q____, i__'_ i_? A l___ d__ s_____."
	view := func(want string) {
		t.Helper()
		if got := b.text("#practice-text"); got != want {
			t.Errorf("text = %q, want %q", got, want)
		}
	}
	view(hidden)
	b.check(`!/brown|jumps|quick|sleeps/.test(document.getElementById('page-practice').outerHTML)`, "hidden words are not in the page")
	b.check(`!document.getElementById('metric-wpm').checkVisibility() && !document.getElementById('metric-accuracy').checkVisibility()`, "no speed")
	recalled := func(want string) {
		t.Helper()
		if got := b.text("#metric-recall"); got != want {
			t.Errorf("recalled = %q, want %q", got, want)
		}
	}
	recalled("0 of 12")
	b.checkWidth("First letters")
	b.eval(`(document.getElementById('typing-input').focus(), true)`, nil)
	b.secret(false) // the T is visible
	b.typeText("T")
	b.secret(true)
	b.typeText("he")
	b.secret(false) // the space
	recalled("1 of 12")
	b.typeText(" bx")
	b.check(`document.querySelector('#practice-text .cursor').textContent === '_'`, "one slip shows nothing")
	b.secret(true)
	b.typeText("x")
	view("The brown f__ j____. I_ i_ q____, i__'_ i_? A l___ d__ s_____.")
	b.secret(false) // shown, so the keyboard helps again
	b.typeText("rown fox jumps. It is quick, isn")
	b.secret(false) // the apostrophe is visible
	b.check(`document.getElementById('dead-hint').textContent !== ''`, "the hint is back for a visible dead key")
	b.typeText("'")
	b.secret(true)
	b.typeText("t it? A lazy dog zzsleeps.")
	b.saved()

	b.check(`['result-wpm','result-accuracy','result-keys','feedback-generate'].every((id) => !document.getElementById(id).checkVisibility())`,
		"the result has no speed, weak keys or instructor")
	if got := b.text("#result-recall"); got != "11 of 12" { // both z were typed at the visible s
		t.Errorf("result = %q", got)
	}
	missed := func(want ...string) {
		t.Helper()
		if got := b.list(`[...document.querySelectorAll('#result-missed li')].map((li) => li.textContent)`); !slices.Equal(got, want) {
			t.Errorf("shown words = %q, want %q", got, want)
		}
	}
	missed("brown")
	b.checkWidth("Result of First letters")
	got := sessions(t, xdg)
	if s := got[0]; s.TextID != "t1" || s.Stage != "letters" || s.Asked != 12 || s.Recalled != 11 || len(s.Keys)+len(s.KeyStats) != 0 ||
		!reflect.DeepEqual(s.Words, map[string]int{"brown": 1}) {
		t.Errorf("session = %+v", s)
	}

	// Only the sentence with the missed word, with that word hidden.
	b.has("repeat", "Repeat the sentences with these words")
	b.click("#repeat")
	view("The b____ fox jumps.")
	b.has("predict-label", "Will you remember the hidden word? Type 1 or 0.")
	b.predict("") // ready to type
	b.typeText("The brown fox jumps.")
	b.saved()
	missed("None")
	b.check(`!document.getElementById('repeat').checkVisibility()`, "nothing to repeat")
	got = sessions(t, xdg)
	if s := got[1]; s.TextID != "" || s.Title != "Answer: Foxes (part)" || s.Stage != "letters" || s.Asked != 1 || s.Recalled != 1 {
		t.Errorf("session of the part = %+v", s)
	}

	// Restart brings the whole text back. Gaps: 13 words, so 3 of the long ones.
	b.click("#restart")
	view(hidden)
	b.choose("stage", "gaps")
	recalled("0 of 3")
	gaps := b.text("#practice-text")
	b.check(`document.querySelectorAll('#practice-text .secret').length >= 12`, "three long words are hidden")
	for i := range len(body) {
		if gaps[i] != body[i] && gaps[i] != '_' {
			t.Fatalf("text = %q", gaps)
		}
	}
	b.eval(`(document.getElementById('typing-input').focus(), true)`, nil)
	b.typeText(body)
	b.saved()
	if s := sessions(t, xdg)[2]; s.Stage != "gaps" || s.Asked != 3 || s.Recalled != 3 || s.TextID != "t1" {
		t.Errorf("session = %+v", s)
	}

	// None of it is compared with typing.
	if stats := a.do(t, "GET", "/api/stats?level=beginner", "", 200); !strings.Contains(stats, `"sessions":3`) || !strings.Contains(stats, `"counted":0`) ||
		!strings.Contains(stats, `"weakWords":[]`) {
		t.Errorf("stats = %s", stats)
	}
	b.progressPage()
	b.wait(`document.querySelectorAll('#session-rows tr').length === 3`)
	rows := b.list(rowCells)
	for i, want := range []string{"|Answer: Foxes|Gaps: 3 of 3 words|US International|-|-|", "|Answer: Foxes (part)|First letters: 1 of 1 words|",
		"|Answer: Foxes|First letters: 11 of 12 words|"} {
		if !strings.Contains(rows[i], want) {
			t.Errorf("row %d = %q, want %q", i, rows[i], want)
		}
	}
	b.check(`document.getElementById('progress-none').checkVisibility()`, "nothing to compare")
	b.checkWidth("Progress with recall sessions")

	// The next text starts in Full text again, and short words cannot be hidden by Gaps.
	b.ownText("Short", "It is so.")
	b.practising("Short")
	b.check(`document.getElementById('stage').value === 'full' && document.getElementById('metric-wpm').checkVisibility()`, "Full text again")
	b.check(`document.querySelector('#stage option[value="gaps"]').disabled && !document.querySelector('#stage option[value="letters"]').disabled`,
		"a stage without words is off")
	b.noErrors()
	a.stop()
}

func TestRecallCode(t *testing.T) {
	b := newPracticeBrowser(t)
	xdg := t.TempDir()
	seedTexts(t, xdg, `{"id":"c1","title":"Code: Python","kind":"code","body":"def two_sum(nums):\n    seen = {}\n    return seen"}`)
	a := open(t, b, xdg)
	b.libraryCount(1)
	b.click(`#library button[aria-label^="Practice"]`)
	b.practising("Code: Python")
	b.choose("stage", "letters")
	b.eval(`(document.getElementById('typing-input').focus(), true)`, nil)
	view := func(want string) {
		t.Helper()
		if got := b.text("#practice-text"); got != want {
			t.Errorf("text = %q, want %q", got, want)
		}
	}
	view("d__ t___s__(n___):\n    s___ = {}\n    r_____ s___")
	b.check(`document.querySelectorAll('#practice-text .secret').length === 20`, "20 hidden letters: the underscore of the code looks different")
	enter := func() { b.press("Enter", "\r", 13, 0) }
	b.typeText("def two_sum(nums):")
	b.secret(false) // Enter
	enter()
	b.typeText("sxxeen = {}")
	enter()
	b.typeText("return szzeen")
	b.saved()
	b.has("repeat", "Repeat the lines with these words")
	b.click("#repeat")
	view("    s___ = {}\n    return s___")
	b.predict("")
	b.typeText("seen = {}")
	enter()
	b.typeText("return seen")
	b.saved()
	got := sessions(t, xdg)
	if len(got) != 2 || got[0].Asked != 7 || got[0].Recalled != 5 || !reflect.DeepEqual(got[0].Words, map[string]int{"seen": 2}) ||
		got[1].Asked != 2 || got[1].Recalled != 2 || got[1].Kind != "code" || got[1].TextID != "" {
		t.Errorf("sessions = %s", fmt.Sprintf("%+v", got))
	}
	b.noErrors()
	a.stop()
}
