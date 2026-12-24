//go:build e2e

package e2e_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

var day0 = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

const longTitle = `<img src=x onerror=alert(1)> `

// history is 35 sessions, one per day. The first five are outside the last 30.
func history() []session {
	var all []session
	for i := range 35 {
		s := session{
			Date: day0.AddDate(0, 0, i).Format(time.RFC3339), Title: fmt.Sprintf("S%02d", i), Layout: "abnt2",
			WPM: float64(20 + i), Accuracy: float64(90 + i%10), Seconds: 75,
			Keys: map[string]int{"p": 1}, Words: map[string]int{"apple": 2},
		}
		switch {
		case i < 5:
			s.Keys, s.Words = map[string]int{"Z": 100}, map[string]int{"ancient": 100}
		case i == 33: // markup, a long word, no layout and null maps, as an old file may have
			s.Title, s.Layout, s.Keys, s.Words = longTitle+strings.Repeat("W", 200), "", nil, nil
		default:
			if i%2 == 0 {
				s.Keys[" "] = 1
			}
		}
		if i == 34 { // more keys than the list shows
			for n, key := range "abcdefghijkl" {
				s.Keys[string(key)] = n + 1
			}
			s.Words["__proto__"] = 1
		}
		all = append(all, s)
	}
	return all
}

func seed(t *testing.T, xdg string, all []session) {
	t.Helper()
	dir := filepath.Join(xdg, "dont-panic-type")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(map[string]any{"sessions": all})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "data.json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
}

func (b *browser) list(expression string) []string {
	b.t.Helper()
	var out []string
	b.eval(expression, &out)
	return out
}

const (
	rowCells = `[...document.querySelectorAll('#session-rows tr')].map((r) => [...r.cells].map((c) => c.textContent).join('|'))`
	weakOf   = `[...document.querySelectorAll('#progress-%s li')].map((li) => li.textContent)`
	dayTexts = `[...document.querySelectorAll('#chart-svg .day')].map((t) => t.textContent)`
)

// summary is the five totals, and the trend ("" while hidden).
func (b *browser) summary() []string {
	b.t.Helper()
	return b.list(`[...document.querySelectorAll('.summary dd')].map((d) => d.textContent)
		.concat(document.getElementById('stats-trend').checkVisibility() ? document.getElementById('stats-trend').textContent : '')`)
}

func (b *browser) dots(want int) {
	b.t.Helper()
	b.wait(fmt.Sprintf(`document.querySelectorAll('#chart-svg circle.wpm').length === %d &&
		document.querySelectorAll('#chart-svg circle.accuracy').length === %d`, want, want))
}

func (b *browser) progressPage() {
	b.t.Helper()
	b.click(`a[data-page="progress"]`)
	b.wait(`!document.getElementById('page-progress').hidden`)
}

func label(i int) string { return day0.AddDate(0, 0, i).Local().Format("Jan 2") }

func (b *browser) tooltip(want string) {
	b.t.Helper()
	q, _ := json.Marshal(want)
	b.wait(fmt.Sprintf(`!document.getElementById('chart-tooltip').hidden &&
		document.getElementById('chart-tooltip').textContent.startsWith(%s)`, q))
}

func TestProgressEmpty(t *testing.T) {
	b := newPracticeBrowser(t)
	a := open(t, b, t.TempDir())
	b.progressPage()
	b.wait(`!document.getElementById('progress-empty').hidden`)
	b.check(`document.getElementById('progress-content').checkVisibility() === false`, "no chart or table")
	b.check(`document.querySelector('#progress-empty a').getAttribute('href') === '#texts'`, "a way out")
	b.checkWidth("Progress without sessions")

	// One session: the first chart, with one dot and one date.
	b.ownText("First", "ab")
	b.practising("First")
	b.clock()
	b.finish(newRun("ab"), 200)
	b.saved()
	b.progressPage()
	b.dots(1)
	b.check(`document.getElementById('progress-empty').hidden`, "not empty any more")
	if got := b.list(dayTexts); len(got) != 1 {
		t.Errorf("x labels = %q", got)
	}
	b.checkWidth("Progress with one session")
	b.noErrors()
	a.stop()
}

func TestProgressTrend(t *testing.T) {
	b := newPracticeBrowser(t)
	xdg := t.TempDir()
	ago := func(days int, wpm, accuracy float64) session {
		return session{Date: time.Now().Add(-time.Hour).AddDate(0, 0, -days).Format(time.RFC3339), Title: "T", Layout: "us",
			WPM: wpm, Accuracy: accuracy, Seconds: 3600}
	}
	seed(t, xdg, []session{ago(9, 40, 97), ago(1, 42, 96), ago(0, 44.5, 96)})
	a := startEnv(t, xdg, nil)
	b.call("Page.navigate", map[string]any{"url": a.url + "/#progress"}, nil)
	b.loaded()
	b.dots(3)
	want := []string{"42.2", "44.5", "96.3%", "3", "3 h 0 min",
		"Change in the last 7 days, against the 7 days before: +3.3 WPM, -1 accuracy points."}
	if got := b.summary(); !slices.Equal(got, want) {
		t.Errorf("summary = %q, want %q", got, want)
	}
	b.checkWidth("Progress with a trend")
	b.noErrors()
	a.stop()
}

func TestProgress(t *testing.T) {
	b := newPracticeBrowser(t)
	xdg := t.TempDir()
	all := history()
	shuffled := slices.Clone(all)
	slices.Reverse(shuffled) // the file order does not matter
	seed(t, xdg, shuffled)
	a := startEnv(t, xdg, nil)
	b.call("Page.navigate", map[string]any{"url": a.url + "/#progress"}, nil) // opened directly
	b.loaded()
	b.dots(30)

	// The table has every session, newest first.
	rows := b.list(rowCells)
	if len(rows) != 35 {
		t.Fatalf("%d rows, want 35", len(rows))
	}
	for i, row := range rows {
		if s := all[34-i]; !strings.Contains(row, "|"+s.Title+"|") {
			t.Errorf("row %d = %q, want %s", i, row, s.Title)
		}
	}
	if !strings.HasSuffix(rows[0], "|S34|ABNT2|54|94%|1:15") {
		t.Errorf("newest row = %q", rows[0])
	}
	if !strings.HasSuffix(rows[1], "|-|53|93%|1:15") {
		t.Errorf("row without layout = %q", rows[1])
	}
	b.check(`!document.querySelector('#session-rows img')`, "titles are inert")

	// The summary covers every session. There are none this week, so no trend.
	if got, want := b.summary(), []string{"37", "54", "94.1%", "35", "44 min", ""}; !slices.Equal(got, want) {
		t.Errorf("summary = %q, want %q", got, want)
	}

	// Chart: the last 30 sessions.
	if got, want := b.list(dayTexts), []string{label(5), label(34)}; !slices.Equal(got, want) {
		t.Errorf("x labels = %q, want %q", got, want)
	}
	if got := b.list(`[...document.querySelectorAll('#chart-svg .last')].map((t) => t.textContent)`); !slices.Equal(got, []string{"54", "94%"}) {
		t.Errorf("last values = %q", got)
	}
	b.check(`(() => { const y = [...document.querySelectorAll('#chart-svg circle.wpm')].map((c) => +c.getAttribute('cy'));
		return y.every((v, i) => i === 0 || v < y[i - 1]); })()`, "rising speed is drawn rising")

	// Weak spots of the last 30 only, added up, the ten worst.
	keys := []string{"p: 29 errors", "Space: 15 errors", "l: 12 errors", "k: 11 errors", "j: 10 errors",
		"i: 9 errors", "h: 8 errors", "g: 7 errors", "f: 6 errors", "e: 5 errors"}
	if got := b.list(fmt.Sprintf(weakOf, "keys")); !slices.Equal(got, keys) {
		t.Errorf("weak keys = %q, want %q", got, keys)
	}
	words := []string{"apple: 58 errors", "__proto__: 1 error"}
	if got := b.list(fmt.Sprintf(weakOf, "words")); !slices.Equal(got, words) {
		t.Errorf("weak words = %q, want %q", got, words)
	}
	b.checkWidth("Progress")

	// Keyboard: each session can be read.
	b.eval(`document.getElementById('chart').focus()`, nil)
	b.tooltip("54 WPM, 94% accuracy")
	b.press("Home", "", 36, 0)
	b.tooltip("25 WPM, 95% accuracy")
	b.press("ArrowLeft", "", 37, 0)
	b.tooltip("25 WPM, 95% accuracy")
	b.press("ArrowRight", "", 39, 0)
	b.tooltip("26 WPM, 96% accuracy")
	b.press("End", "", 35, 0)
	b.press("ArrowLeft", "", 37, 0)
	b.tooltip("53 WPM, 93% accuracy")
	b.checkWidth("Progress with the tooltip of a long title")
	b.check(`!document.querySelector('#chart-tooltip img')`, "the tooltip is inert")
	b.press("Escape", "", 27, 0)
	b.check(`document.getElementById('chart-tooltip').hidden`, "Escape hides")

	// Pointer.
	var dot struct{ X, Y float64 }
	b.eval(`(() => { document.getElementById('chart').scrollIntoView();
		const r = document.querySelectorAll('#chart-svg circle.wpm')[10].getBoundingClientRect();
		return { x: r.x + r.width / 2, y: r.y + r.height / 2 }; })()`, &dot)
	b.call("Input.dispatchMouseEvent", map[string]any{"type": "mouseMoved", "x": dot.X, "y": dot.Y}, nil)
	b.tooltip("35 WPM, 95% accuracy")

	// A resize redraws the chart to the new width.
	const lastX = `+[...document.querySelectorAll('#chart-svg circle.wpm')].at(-1).getAttribute('cx')`
	var narrow float64
	b.eval(lastX, &narrow)
	b.call("Emulation.setDeviceMetricsOverride",
		map[string]any{"width": 1300, "height": 800, "deviceScaleFactor": 1, "mobile": false}, nil)
	b.wait(fmt.Sprintf(`%s > %f`, lastX, narrow+100))
	b.checkWidth("Wide Progress")
	b.call("Emulation.setDeviceMetricsOverride",
		map[string]any{"width": 900, "height": 700, "deviceScaleFactor": 1, "mobile": false}, nil)
	b.wait(fmt.Sprintf(`%s === %f`, lastX, narrow))

	// A new session appears on the next visit.
	b.ownText("Fresh", "ab")
	b.practising("Fresh")
	b.clock()
	b.finish(newRun("ab"), 200)
	b.saved()
	b.progressPage()
	b.wait(`document.querySelectorAll('#session-rows tr').length === 36`)
	b.dots(30)
	if rows = b.list(rowCells); !strings.Contains(rows[0], "|Fresh|US|") {
		t.Errorf("newest row = %q", rows[0])
	}
	if got := b.list(dayTexts); got[0] != label(6) {
		t.Errorf("x labels = %q, want to start at %s", got, label(6))
	}
	if got := b.list(fmt.Sprintf(weakOf, "keys")); got[0] != "p: 28 errors" {
		t.Errorf("weak keys = %q, the oldest session should have left", got)
	}

	// A save that ends while Progress is on screen redraws it.
	b.eval(`(() => { const real = window.fetch; window.fetch = (path, init) => path === '/api/sessions'
		? new Promise((resolve) => { window.release = () => resolve(real(path, init)); }) : real(path, init); })()`, nil)
	b.ownText("Slow save", "ab")
	b.practising("Slow save")
	b.clock()
	b.finish(newRun("ab"), 200)
	b.progressPage()
	b.wait(`document.querySelectorAll('#session-rows tr').length === 36`)
	b.eval(`(window.release(), true)`, nil)
	b.wait(`document.querySelectorAll('#session-rows tr').length === 37`)
	b.noErrors()

	// History survives a restart.
	rows = b.list(rowCells)
	a.stop()
	c := startEnv(t, xdg, nil)
	b.call("Page.navigate", map[string]any{"url": c.url + "/#progress"}, nil)
	b.loaded()
	b.wait(`document.querySelectorAll('#session-rows tr').length === 37`)
	b.dots(30)
	if got := b.list(rowCells); !slices.Equal(got, rows) {
		t.Errorf("after the restart:\n%q\nwant\n%q", got, rows)
	}
	b.noErrors()

	// A data file broken meanwhile: an error, and what was drawn stays.
	if err := os.WriteFile(filepath.Join(xdg, "dont-panic-type", "data.json"), []byte("broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	b.click(`a[data-page="texts"]`)
	b.progressPage()
	b.wait(`document.getElementById('progress-status').textContent.startsWith('Error: ')`)
	b.check(`document.querySelectorAll('#session-rows tr').length === 37`, "the table stays")
	b.errors = slices.DeleteFunc(b.errors, func(e string) bool { return strings.Contains(e, "status of 500") })
	b.noErrors()
}
