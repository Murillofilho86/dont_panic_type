//go:build e2e

package e2e_test

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

type session struct {
	Date     string         `json:"date"`
	Title    string         `json:"title"`
	Layout   string         `json:"layout"`
	WPM      float64        `json:"wpm"`
	Accuracy float64        `json:"accuracy"`
	Seconds  float64        `json:"seconds"`
	Keys     map[string]int `json:"keys"`
	Words    map[string]int `json:"words"`
}

func sessions(t *testing.T, xdg string) []session {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(xdg, "dont-panic-type", "data.json"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var d struct{ Sessions []session }
	if err := json.Unmarshal(raw, &d); err != nil {
		t.Fatal(err)
	}
	return d.Sessions
}

// press sends one trusted key event pair; text is what the key inserts, if anything.
func (b *browser) press(key, text string, keyCode, modifiers int, commands ...string) {
	b.t.Helper()
	down := map[string]any{"type": "keyDown", "key": key, "windowsVirtualKeyCode": keyCode, "modifiers": modifiers}
	if text != "" {
		down["text"] = text
	}
	if len(commands) > 0 {
		down["commands"] = commands
	}
	b.call("Input.dispatchKeyEvent", down, nil)
	b.call("Input.dispatchKeyEvent",
		map[string]any{"type": "keyUp", "key": key, "windowsVirtualKeyCode": keyCode, "modifiers": modifiers}, nil)
}

func (b *browser) typeText(text string) {
	b.t.Helper()
	for _, r := range text {
		b.press(string(r), string(r), 0, 0)
	}
}

// compose types a character the way a dead key does: a composition that shows
// the accent and then commits the final character.
func (b *browser) compose(accent, result string) {
	b.t.Helper()
	b.call("Input.imeSetComposition", map[string]any{"text": accent, "selectionStart": 1, "selectionEnd": 1}, nil)
	b.call("Input.insertText", map[string]any{"text": result}, nil)
}

func (b *browser) text(selector string) string {
	b.t.Helper()
	var s string
	b.eval(fmt.Sprintf(`document.querySelector(%q).textContent`, selector), &s)
	return s
}

func (b *browser) check(expression, what string) {
	b.t.Helper()
	var ok bool
	b.eval("Boolean("+expression+")", &ok)
	if !ok {
		b.t.Errorf("%s: %s is false", what, expression)
	}
}

// metrics returns the live WPM, accuracy, progress and errors.
func (b *browser) metrics() [4]string {
	b.t.Helper()
	var m [4]string
	b.eval(`['wpm','accuracy','progress','errors'].map((n) => document.getElementById('metric-' + n).textContent)`, &m)
	return m
}

func (b *browser) practising(title string) {
	b.t.Helper()
	b.wait(`!document.getElementById('page-practice').hidden && !document.getElementById('practice-session').hidden`)
	if got := b.text("#practice-title"); got != title && title != "" {
		b.t.Errorf("practice title = %q, want %q", got, title)
	}
	b.wait(`document.activeElement.id === 'typing-input'`)
}

// run is the expected session, computed from SPEC 3.3 independently of the UI.
type run struct {
	text          string
	pos, correct  int
	errors        int
	ms            float64
	started       bool
	keys, words   map[string]int
	missedAtStart map[int]bool
}

func newRun(text string) *run {
	return &run{text: text, keys: map[string]int{}, words: map[string]int{}, missedAtStart: map[int]bool{}}
}

func word(text string, pos int) string {
	if text[pos] == ' ' {
		pos--
	}
	start := strings.LastIndexByte(text[:pos+1], ' ') + 1
	end := strings.IndexByte(text[pos:], ' ')
	if end < 0 {
		end = len(text) - pos
	}
	w := text[start : pos+end]
	if trimmed := strings.Trim(w, `"'()[]{}.,;:!?`); trimmed != "" {
		w = trimmed
	}
	return strings.ToLower(w)
}

// key records one key press that happens gap milliseconds after the previous one.
func (r *run) key(char byte, gap float64) {
	if r.started {
		r.ms += math.Min(gap, 5000)
	}
	r.started = true
	if char == r.text[r.pos] {
		r.pos++
		r.correct++
		return
	}
	r.errors++
	r.keys[string(r.text[r.pos])]++
	r.words[word(r.text, r.pos)]++
	r.missedAtStart[r.pos] = true
}

func (r *run) wpm() float64      { return (float64(r.correct) / 5) / (r.ms / 60000) }
func (r *run) accuracy() float64 { return float64(r.correct) / float64(r.correct+r.errors) * 100 }
func round1(x float64) float64   { return math.Round(x*10) / 10 }
func floor1(x float64) float64   { return math.Floor(x*10+1e-9) / 10 }
func num(x float64) string       { return strconv.FormatFloat(x, 'f', -1, 64) }

func (r *run) check(t *testing.T, got session, title, layout string) {
	t.Helper()
	want := session{
		Date: got.Date, Title: title, Layout: layout,
		WPM: round1(r.wpm()), Accuracy: floor1(r.accuracy()), Seconds: round1(r.ms / 1000),
		Keys: r.keys, Words: r.words,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("session = %+v\nwant %+v", got, want)
	}
	date, err := time.Parse(time.RFC3339, got.Date)
	if err != nil || time.Since(date).Abs() > time.Minute {
		t.Errorf("date = %q: %v", got.Date, err)
	}
}

// clock replaces performance.now in the page, so that timing is exact.
func (b *browser) clock() {
	b.t.Helper()
	b.eval(`(window.fakeNow = 1000, performance.now = () => window.fakeNow, true)`, nil)
}

// timed types one character gap milliseconds after the previous key.
func (b *browser) timed(r *run, char byte, gap int) {
	b.t.Helper()
	b.eval(fmt.Sprintf(`window.fakeNow += %d`, gap), nil)
	b.typeText(string(char))
	r.key(char, float64(gap))
}

// finish types the rest of the text, gap milliseconds per key.
func (b *browser) finish(r *run, gap int) {
	b.t.Helper()
	for r.pos < len(r.text) {
		b.timed(r, r.text[r.pos], gap)
	}
}

func (b *browser) saved() {
	b.t.Helper()
	b.wait(`!document.getElementById('result').hidden`)
	b.status("result-status", "Session saved.")
}

func (b *browser) ownText(title, body string) {
	b.t.Helper()
	b.click(`a[data-page="texts"]`)
	b.fill("text-title", title)
	b.fill("text-body", body)
	b.click("#text-practice")
}

// question checks the question above the text; "" means none is shown.
func (b *browser) question(want string) {
	b.t.Helper()
	if got := b.text("#practice-question"); got != want {
		b.t.Errorf("question = %q, want %q", got, want)
	}
	b.check(fmt.Sprintf(`document.getElementById('practice-question').checkVisibility() === %v`, want != ""),
		"question shown or hidden")
	b.check(fmt.Sprintf(`document.getElementById('practice-title').checkVisibility() === %v`, want == ""),
		"the title gives way to the question")
}

func TestLibraryGroups(t *testing.T) {
	b := newPracticeBrowser(t)
	xdg := t.TempDir()
	const created = "2026-03-04T12:00:00Z"
	dir := filepath.Join(xdg, "dont-panic-type")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	// Oldest first, as the server saves them. The first one is from before the dates.
	if err := os.WriteFile(filepath.Join(dir, "data.json"), []byte(`{"texts":[
		{"id":"1","title":"Old answer","kind":"answer","body":"b","level":"beginner"},
		{"id":"2","title":"Bees","kind":"topic","body":"b","level":"advanced","created":"`+created+`"},
		{"id":"3","title":"New answer","kind":"answer","body":"b","level":"beginner","context":"HR","created":"`+created+`"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	a := open(t, b, xdg)
	groups := func() []string {
		t.Helper()
		return b.list(`[...document.querySelectorAll('#library section')].map((s) => s.querySelector('h3').textContent + ': ' +
			[...s.querySelectorAll('li')].map((li) => li.querySelector('h4').textContent + ' [' + li.querySelector('.details').textContent + ']').join(', '))`)
	}
	b.wait(`document.querySelectorAll('#library li').length === 3`)
	date := b.value(`new Date('` + created + `').toLocaleString('en-US', { dateStyle: 'medium', timeStyle: 'short' })`)
	want := []string{
		"Interview answers (2): New answer [Beginner · HR · " + date + "], Old answer [Beginner]",
		"Topic passages (1): Bees [Advanced · " + date + "]",
	}
	if got := groups(); !reflect.DeepEqual(got, want) {
		t.Errorf("library = %q, want %q", got, want)
	}
	b.checkWidth("Library with groups")

	// The last text of a group takes the heading with it; a new one brings its own, with a date.
	b.click(`#library button[aria-label="Delete Bees"]`)
	b.status("library-status", "Text deleted.")
	b.fill("text-title", "Mine")
	b.fill("text-body", "own words")
	b.click("#text-form button[type=submit]")
	b.status("text-status", "Saved to the library.")
	got := groups()
	if len(got) != 2 || got[0] != want[0] || !strings.HasPrefix(got[1], "Own texts (1): Mine [") ||
		!strings.Contains(got[1], strconv.Itoa(time.Now().Year())) {
		t.Errorf("library = %q", got)
	}
	b.noErrors()
	a.stop()
}

func TestPracticeQuestion(t *testing.T) {
	b := newPracticeBrowser(t)
	xdg := t.TempDir()
	long := "<img src=x onerror=alert(1)> " + strings.Repeat("Why do you want this job? ", 60) + "End"
	raw, err := json.Marshal(map[string]any{"texts": []savedText{
		{"1", "Answer", "answer", strings.Repeat("several words of a long answer ", 30), "beginner", long},
		{"2", "Bees", "topic", "Bees fly.", "beginner", "Bees"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(xdg, "dont-panic-type")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "data.json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	a := open(t, b, xdg)
	fromLibrary := func(title string) {
		t.Helper()
		b.click(`a[data-page="texts"]`)
		b.click(`#library button[aria-label="Practice ` + title + `"]`)
		b.practising(title)
	}

	// From the library: the whole question, inert, and the keyboard still fits.
	b.wait(`document.querySelectorAll('#library li').length === 2`)
	fromLibrary("Answer")
	b.question("Question: " + long)
	b.check(`!document.querySelector('#practice-question img')`, "the question is inert")
	b.check(`document.getElementById('practice-question').getBoundingClientRect().bottom <=
		document.getElementById('typing-area').getBoundingClientRect().top`, "the question is above the text")
	for _, width := range []int{900, 1366} {
		b.call("Emulation.setDeviceMetricsOverride",
			map[string]any{"width": width, "height": 650, "deviceScaleFactor": 1, "mobile": false}, nil)
		b.eval(`(window.scrollTo(0, 0), true)`, nil)
		b.checkWidth(fmt.Sprintf("Practice with a long question at %dpx", width))
	}
	var bottom float64
	b.eval(`document.getElementById('keyboard').getBoundingClientRect().bottom`, &bottom)
	if bottom > 650 {
		t.Errorf("with a long question the keyboard ends at %.0fpx", bottom)
	}

	// Another kind of text has none, and the old one does not stay.
	fromLibrary("Bees")
	b.question("")

	// From Review, also with an edit that is saved first.
	b.click(`a[data-page="texts"]`)
	b.click(`#library button[aria-label="Review Answer"]`)
	b.fill("text-body", "A shorter answer.")
	b.click("#text-practice")
	b.practising("Answer")
	b.question("Question: " + long)
	b.click(`a[data-page="texts"]`)
	b.click("#text-new")
	b.ownText("Mine", "own words")
	b.practising("Mine")
	b.question("")
	b.noErrors()
	a.stop()
}

// keyWithCaps sends the events of a key, which inserts nothing, with Caps Lock on or
// off. The protocol of the browser has no Caps Lock, so they are not trusted ones.
func (b *browser) keyWithCaps(key string, down, up bool) {
	b.t.Helper()
	b.eval(fmt.Sprintf(`{ const f = document.getElementById('typing-input');
		f.dispatchEvent(new KeyboardEvent('keydown', { key: %q, bubbles: true, modifierCapsLock: %v }));
		f.dispatchEvent(new KeyboardEvent('keyup', { key: %q, bubbles: true, modifierCapsLock: %v })); }`,
		key, down, key, up), nil)
}

func TestCapsLock(t *testing.T) {
	b := newPracticeBrowser(t)
	a := open(t, b, t.TempDir())
	b.ownText("Caps", "~ab")
	b.practising("Caps")
	const colour = `getComputedStyle(document.querySelector('.key[data-code="CapsLock"]')).borderColor`
	unlit := b.value(colour)
	shown := func(on bool, when string) {
		t.Helper()
		b.check(fmt.Sprintf(`(document.getElementById('caps-hint').textContent === 'Caps Lock is on') === %v`, on), when+": notice")
		if lit := b.value(colour) != unlit; lit != on {
			t.Errorf("%s: Caps key lit = %v", when, lit)
		}
	}
	shown(false, "at first")
	b.keyWithCaps("CapsLock", false, true)
	shown(true, "turned on")
	b.chooseLayout("abnt2")
	shown(true, "another layout")
	b.call("Emulation.setDeviceMetricsOverride",
		map[string]any{"width": 1366, "height": 650, "deviceScaleFactor": 1, "mobile": false}, nil)
	b.check(`document.getElementById('keyboard').getBoundingClientRect().bottom <= innerHeight`, "the keyboard still fits")
	b.check(`document.getElementById('dead-hint').textContent !== ''`, "beside the dead key hint")
	b.checkWidth("Practice with Caps Lock")
	b.keyWithCaps("CapsLock", true, true)
	shown(false, "turned off")
	b.keyWithCaps("A", true, true)
	shown(true, "found on while typing")
	b.check(`document.getElementById('metric-errors').textContent === '0'`, "the notice counts no error")
	b.noErrors()
	a.stop()
}

func open(t *testing.T, b *browser, xdg string) *app {
	t.Helper()
	a := start(t, xdg)
	b.call("Page.navigate", map[string]any{"url": a.url}, nil)
	b.loaded()
	return a
}

func newPracticeBrowser(t *testing.T) *browser {
	t.Helper()
	b := newBrowser(t)
	b.call("Emulation.setDeviceMetricsOverride",
		map[string]any{"width": 900, "height": 700, "deviceScaleFactor": 1, "mobile": false}, nil)
	// Without this a headless page may not count as focused.
	b.call("Emulation.setFocusEmulationEnabled", map[string]any{"enabled": true}, nil)
	return b
}

func (b *browser) noErrors() {
	b.t.Helper()
	if len(b.errors) > 0 {
		b.t.Errorf("browser errors:\n%s", strings.Join(b.errors, "\n"))
		b.errors = nil
	}
}

func TestPractice(t *testing.T) {
	b := newPracticeBrowser(t)
	xdg := t.TempDir()
	a := open(t, b, xdg)

	// Unsaved own text, normalized, typed with the real clock.
	b.ownText("", "  “Hi” —\n it’s…  ")
	b.practising("Own text")
	const normalized = `"Hi" - it's...`
	if got := b.text("#practice-text"); got != normalized {
		t.Fatalf("practice text = %q, want %q", got, normalized)
	}
	if m := b.metrics(); m != [4]string{"-", "100%", "0%", "0"} {
		t.Errorf("metrics before the first key = %q", m)
	}
	began := time.Now()
	for _, r := range normalized {
		b.typeText(string(r))
		time.Sleep(100 * time.Millisecond)
	}
	wall := time.Since(began).Seconds()
	b.saved()
	own := sessions(t, xdg)
	if len(own) != 1 {
		t.Fatalf("sessions = %+v", own)
	}
	pauses := float64(len(normalized)-1) * 0.1
	if s := own[0]; s.Title != "Own text" || s.Accuracy != 100 || s.Seconds < pauses-0.1 || s.Seconds > wall+0.1 ||
		s.WPM < float64(len(normalized))/5/((s.Seconds+0.05)/60)-0.05 || // seconds and WPM are rounded
		s.WPM > float64(len(normalized))/5/((s.Seconds-0.05)/60)+0.05 || len(s.Keys)+len(s.Words) != 0 {
		t.Errorf("session = %+v, typed in %.2f to %.2f s", s, pauses, wall)
	}
	b.check(`document.getElementById('result-keys').textContent === 'None'`, "no weak keys")
	b.click(`a[data-page="texts"]`)
	b.check(`document.querySelectorAll('#library li').length === 0`, "practising does not save the text")

	// Built-in passage: mistakes, a long pause, auto-scroll, exact metrics.
	b.clock()
	b.eval(`document.getElementById('level').value = 'advanced'`, nil)
	b.click("#builtin-practice")
	b.practising("")
	title := b.text("#practice-title")
	if !strings.HasPrefix(title, "Advanced: ") {
		t.Errorf("title = %q", title)
	}
	r := newRun(b.text("#practice-text"))
	b.eval(`window.fakeNow += 60000`, nil) // waiting before the first key is free
	b.timed(r, '~', 0)
	b.check(`document.querySelector('#practice-text span').className === 'cursor wrong'`, "wrong key marks the position")
	b.timed(r, '~', 200)
	for r.pos < 20 {
		b.timed(r, r.text[r.pos], 200)
	}
	b.timed(r, r.text[r.pos], 60000) // counts as 5 s
	space := strings.IndexByte(r.text[r.pos:], ' ') + r.pos
	for r.pos < space {
		b.timed(r, r.text[r.pos], 200)
	}
	b.timed(r, '~', 200) // on a space: belongs to the word before it
	b.check(fmt.Sprintf(`document.querySelectorAll('#practice-text span')[%d].className === 'cursor wrong'`, space), "wrong space")
	m := b.metrics()
	want := [4]string{
		num(math.Round(r.wpm())), num(floor1(r.accuracy())) + "%",
		num(math.Floor(float64(r.pos)/float64(len(r.text))*100)) + "%", num(float64(r.errors)),
	}
	if m != want {
		t.Errorf("live metrics = %q, want %q", m, want)
	}
	for r.pos < len(r.text)/2 {
		b.timed(r, r.text[r.pos], 200)
	}
	const visible = `(() => { const c = document.querySelector('#practice-text .cursor').getBoundingClientRect();
		const v = document.getElementById('practice-text').getBoundingClientRect();
		return c.top >= v.top && c.bottom <= v.bottom; })()`
	b.check(`document.getElementById('practice-text').scrollTop > 0`, "the text scrolls")
	b.check(visible, "the cursor stays visible")
	b.checkWidth("Practice")
	b.finish(r, 200)
	b.saved()
	got := sessions(t, xdg)
	if len(got) != 2 {
		t.Fatalf("sessions = %+v", got)
	}
	r.check(t, got[1], title, "us")
	b.check(`document.querySelector('#practice-text span').className === 'corrected'`, "corrected error is marked")
	b.check(`document.activeElement.id === 'result-heading'`, "the result gets the focus")
	if got := b.text("#result-wpm"); got != num(math.Round(round1(r.wpm()))) {
		t.Errorf("result WPM = %q", got)
	}
	if got := b.text("#result-accuracy"); got != num(floor1(r.accuracy()))+"%" {
		t.Errorf("result accuracy = %q", got)
	}
	total := int(math.Round(round1(r.ms / 1000)))
	if got := b.text("#result-time"); got != fmt.Sprintf("%d:%02d", total/60, total%60) {
		t.Errorf("result time = %q, want %d s", got, total)
	}
	for id, counts := range map[string]map[string]int{"result-keys": r.keys, "result-words": r.words} {
		list := b.text("#" + id)
		for name, n := range counts {
			if name == " " {
				name = "Space"
			}
			unit := "errors"
			if n == 1 {
				unit = "error"
			}
			if item := fmt.Sprintf("%s: %d %s", name, n, unit); !strings.Contains(list, item) {
				t.Errorf("%s = %q, missing %q", id, list, item)
			}
		}
	}
	b.checkWidth("Result")
	b.typeText("zz")
	if n := len(sessions(t, xdg)); n != 2 {
		t.Errorf("keys after the end changed the sessions: %d", n)
	}

	// Library item: paste, undo and dead keys.
	b.click(`a[data-page="texts"]`)
	b.fill("text-title", "Quotes")
	b.fill("text-body", `it's "fine" ok`)
	b.click("#text-form button[type=submit]")
	b.status("text-status", "Saved to the library.")
	b.call("Browser.grantPermissions", map[string]any{"permissions": []string{"clipboardReadWrite"}}, nil)
	// Put the whole text on the clipboard, and prove that paste works elsewhere.
	b.fill("text-body", `it's "fine" ok`)
	b.eval(`(document.getElementById('text-body').focus(), document.getElementById('text-body').select(), true)`, nil)
	b.press("c", "", 'C', 2, "copy")
	b.fill("text-body", "")
	b.press("v", "", 'V', 2, "paste")
	b.check(`document.getElementById('text-body').value === 'it\'s "fine" ok'`, "control: paste works on the Texts screen")
	b.fill("text-title", "")
	b.fill("text-body", "")
	b.click(`button[aria-label="Practice Quotes"]`)
	b.practising("Quotes")
	q := newRun(b.text("#practice-text"))
	b.press("v", "", 'V', 2, "paste")
	b.press("Insert", "", 45, 8, "paste")
	if m := b.metrics(); m != [4]string{"-", "100%", "0%", "0"} {
		t.Errorf("metrics after pasting = %q", m)
	}
	b.timed(q, 'i', 0)
	b.timed(q, 'x', 500)
	b.press("z", "", 'Z', 2, "undo")
	b.press("Backspace", "", 8, 0)
	b.press("Enter", "\r", 13, 0)
	if m := b.metrics(); m[3] != "1" {
		t.Errorf("errors after undo, Backspace and Enter = %s, want 1", m[3])
	}
	b.timed(q, 't', 500)
	b.eval(`(window.compositions = 0, document.getElementById('typing-input')
		.addEventListener('compositionend', () => window.compositions++), true)`, nil)
	for _, c := range []struct{ accent, result string }{{"´", "'"}, {"´", "s"}, {" ", " "}, {"¨", `"`}} {
		b.eval(`window.fakeNow += 500`, nil)
		if c.accent == " " {
			b.typeText(c.result)
		} else {
			b.compose(c.accent, c.result)
		}
		q.key(c.result[0], 500)
	}
	b.check(`window.compositions === 3`, "real compositions were fired")
	if m := b.metrics(); m[3] != "1" || m[2] != num(math.Floor(float64(q.pos)/float64(len(q.text))*100))+"%" {
		t.Errorf("metrics after composed input = %q, position %d", m, q.pos)
	}
	b.eval(`window.fakeNow += 500`, nil)
	b.compose("´", "é") // an accented letter is one wrong key
	q.key('#', 500)
	if m := b.metrics(); m[3] != "2" {
		t.Errorf("errors after a composed wrong key = %s, want 2", m[3])
	}
	b.finish(q, 500)
	b.saved()
	got = sessions(t, xdg)
	if len(got) != 3 {
		t.Fatalf("sessions = %+v", got)
	}
	q.check(t, got[2], "Quotes", "us")

	// Tab leaves the typing area, and keys typed elsewhere do not count.
	b.ownText("Abandoned", "alpha beta gamma")
	b.practising("Abandoned")
	b.typeText("alx")
	b.press("Tab", "", 9, 0)
	b.check(`document.activeElement.id === 'restart'`, "Tab moves on")
	b.check(`document.getElementById('typing-area').classList.contains('blurred')`, "the lost focus is shown")
	b.press("Tab", "", 9, 8)
	b.check(`document.activeElement.id === 'typing-input'`, "Shift+Tab comes back")
	b.press("Tab", "", 9, 8)
	b.check(`document.activeElement.id !== 'typing-input'`, "Shift+Tab moves back")
	b.eval(`(document.getElementById('typing-input').focus(), true)`, nil)
	b.eval(`(location.hash = 'progress', true)`, nil) // like the browser back button: no click, no focus change
	b.wait(`document.getElementById('page-practice').hidden && document.activeElement.id !== 'typing-input'`)
	b.typeText("phazz")
	b.click(`a[data-page="practice"]`)
	b.wait(`!document.getElementById('page-practice').hidden`)
	if m := b.metrics(); m[3] != "1" {
		t.Errorf("errors after typing on another screen = %s, want 1", m[3])
	}

	// Restart resets everything; abandoned sessions are not saved.
	b.click("#restart")
	b.check(`document.activeElement.id === 'typing-input'`, "Restart focuses the typing area")
	if m := b.metrics(); m != [4]string{"-", "100%", "0%", "0"} {
		t.Errorf("metrics after Restart = %q", m)
	}
	b.check(`[...document.querySelectorAll('#practice-text span')].map((s) => s.className).join('|') === 'cursor' + '|'.repeat(15)`,
		"Restart clears the marks")
	b.typeText("alpha beta gamm")
	b.ownText("Other", "another text")
	b.practising("Other")
	b.typeText("anot")
	b.reload()
	b.click(`a[data-page="practice"]`)
	b.check(`!document.getElementById('practice-empty').hidden`, "a reload forgets the text")
	if n := len(sessions(t, xdg)); n != 3 {
		t.Errorf("sessions = %d, want 3: an abandoned session was saved", n)
	}
	b.noErrors()

	// A failed save can be retried, and saves once.
	data := filepath.Join(xdg, "dont-panic-type", "data.json")
	good, err := os.ReadFile(data)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(data, []byte("broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	b.click(`a[data-page="texts"]`)
	b.ownText("Retry", "ab")
	b.practising("Retry")
	b.typeText("ab")
	const failed = `document.getElementById('result-status').textContent.startsWith('Error: the session was not saved.')
		&& !document.getElementById('result-retry').hidden`
	b.wait(failed)
	b.click("#result-retry")
	b.wait(failed)
	if err := os.WriteFile(data, good, 0o600); err != nil {
		t.Fatal(err)
	}
	b.click("#result-retry")
	b.saved()
	b.check(`document.getElementById('result-retry').hidden`, "Retry disappears")
	got = sessions(t, xdg)
	if len(got) != 4 || got[3].Title != "Retry" {
		t.Fatalf("sessions after retry = %+v", got)
	}
	for _, e := range b.errors { // only the two failed requests are expected
		if !strings.Contains(e, "status of 500") {
			t.Errorf("unexpected browser error: %s", e)
		}
	}
	b.errors = nil

	// Long words and titles wrap at 900px, on the text and in the result.
	b.ownText(strings.Repeat("T", 300), strings.Repeat("w", 600))
	b.practising("")
	b.checkWidth("Practice with a long word")
	b.typeText("x" + strings.Repeat("w", 600))
	b.saved()
	b.checkWidth("Result with a long word")
	b.noErrors()

	// History survives a restart.
	before := a.do(t, "GET", "/api/data", "", 200)
	a.stop()
	a = open(t, b, xdg)
	if after := a.do(t, "GET", "/api/data", "", 200); after != before || len(sessions(t, xdg)) != 5 {
		t.Errorf("after restart = %s\nwant %s", after, before)
	}
	b.noErrors()
}
