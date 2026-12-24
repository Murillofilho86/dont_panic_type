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
			KeyStats: map[string]keyStat{"p": {Typed: 10, Missed: 1, MS: 3000, Timed: 10}},
		}
		switch {
		case i < 15: // outside the last 20
			s.Words, s.KeyStats = map[string]int{"ancient": 100}, map[string]keyStat{"Z": {Typed: 100, Missed: 100}}
		case i == 33: // markup, a long word, no layout and null maps, as an old file may have
			s.Title, s.Layout, s.Keys, s.Words, s.KeyStats = longTitle+strings.Repeat("W", 200), "", nil, nil, nil
		default:
			s.KeyStats[" "] = keyStat{Typed: 20, Missed: 1 - i%2, MS: 4000, Timed: 20}
		}
		if i == 34 { // more keys than the list shows
			for n, key := range "abcdefghijkl" {
				s.KeyStats[string(key)] = keyStat{Typed: 100, Missed: n + 1, MS: 3000, Timed: 10}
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
		return session{Date: time.Now().Add(-time.Hour).AddDate(0, 0, -days).Format(time.RFC3339), Title: "T", Layout: "us", Kind: "builtin", Level: "beginner",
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

	// The table is shown in pages, newest first, and opens on the first one.
	page := func(shown, first, last string) {
		t.Helper()
		b.wait(fmt.Sprintf(`document.getElementById('session-range').textContent === %q`, shown))
		got := b.list(`[...document.querySelectorAll('#session-rows tr')].map((r) => r.cells[1].textContent)`)
		if got[0] != first || got[len(got)-1] != last {
			t.Errorf("%s: titles = %q, want %s to %s", shown, got, first, last)
		}
	}
	page("1-10 of 35", "S34", "S25")
	b.click("#session-next")
	page("11-20 of 35", "S24", "S15")
	b.click(`a[data-page="texts"]`)
	b.progressPage()
	page("1-10 of 35", "S34", "S25")
	b.checkWidth("Progress with pages")
	b.choose("session-size", "50") // enough for every session below, and remembered

	rows := b.list(rowCells)
	if len(rows) != 35 {
		t.Fatalf("%d rows, want 35", len(rows))
	}
	for i, row := range rows {
		if s := all[34-i]; !strings.Contains(row, "|"+s.Title+"|") {
			t.Errorf("row %d = %q, want %s", i, row, s.Title)
		}
	}
	if !strings.HasSuffix(rows[0], "|S34|Full text|ABNT2|54|94%|1:15") {
		t.Errorf("newest row = %q", rows[0])
	}
	if !strings.HasSuffix(rows[1], "|Full text|-|53|93%|1:15") {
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

	// Weak spots of the last 20 only, the ten worst by rate: p has more misses than l, in more tries.
	keys := []string{"l: missed 12% (12 of 100)", "k: missed 11% (11 of 100)", "p: missed 10% (19 of 190)",
		"j: missed 10% (10 of 100)", "i: missed 9% (9 of 100)", "h: missed 8% (8 of 100)", "g: missed 7% (7 of 100)",
		"f: missed 6% (6 of 100)", "e: missed 5% (5 of 100)", "d: missed 4% (4 of 100)"}
	if got := b.list(fmt.Sprintf(weakOf, "keys")); !slices.Equal(got, keys) {
		t.Errorf("weak keys = %q, want %q", got, keys)
	}
	// 169,000 ms in 690 strokes. The letters have too few, and the space is faster than the average.
	if got := b.list(fmt.Sprintf(weakOf, "slow")); !slices.Equal(got, []string{"p: 300 ms, your average is 245 ms"}) {
		t.Errorf("slow keys = %q", got)
	}
	words := []string{"apple: 38 errors", "__proto__: 1 error"}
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
	if rows = b.list(rowCells); !strings.Contains(rows[0], "|Fresh|Full text|US|") {
		t.Errorf("newest row = %q", rows[0])
	}
	if got := b.list(dayTexts); got[0] != label(6) {
		t.Errorf("x labels = %q, want to start at %s", got, label(6))
	}
	if got := b.list(fmt.Sprintf(weakOf, "keys")); !slices.Contains(got, "p: missed 10% (18 of 180)") {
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

// practised checks what the session says about its text.
func (s session) practised(t *testing.T, textID, kind, level string) {
	t.Helper()
	if s.TextID != textID || s.Kind != kind || s.Level != level || s.Stage != "full" {
		t.Errorf("practised = %q %q %q %q, want %q %q %q full", s.TextID, s.Kind, s.Level, s.Stage, textID, kind, level)
	}
}

func (b *browser) choose(id, value string) {
	b.t.Helper()
	b.eval(fmt.Sprintf(`{ const e = document.getElementById(%q); e.value = %q;
		e.dispatchEvent(new Event('change', { bubbles: true })); }`, id, value), nil)
}

// A session of an evening in Brazil counts on that day, not on the next one in UTC.
func TestSessionLocalDate(t *testing.T) {
	b := newPracticeBrowser(t)
	b.call("Emulation.setTimezoneOverride", map[string]any{"timezoneId": "America/Sao_Paulo"}, nil)
	xdg := t.TempDir()
	seedTexts(t, xdg, `{"id":"t1","title":"Topic: Rain","kind":"topic","body":"ab","level":"beginner","input":"Rain"}`)
	a := open(t, b, xdg)
	b.eval(`{ const Real = Date; window.Date = class extends Real {
		constructor(...args) { super(...(args.length ? args : ['2026-12-25T01:10:00Z'])); } }; }`, nil)
	b.libraryCount(1)
	b.click(`#library button[aria-label^="Practice"]`)
	b.practising("Topic: Rain")
	b.clock()
	b.finish(newRun("ab"), 200)
	b.saved()
	got := sessions(t, xdg)
	if len(got) != 1 || got[0].Date != "2026-12-24T22:10:00-03:00" {
		t.Fatalf("sessions = %+v", got)
	}
	got[0].practised(t, "t1", "topic", "beginner")
	if stats := a.do(t, "GET", "/api/stats", "", 200); !strings.Contains(stats, `"daily":[{"date":"2026-12-24",`) {
		t.Errorf("stats = %s", stats)
	}
	b.noErrors()
	a.stop()
}

func TestProgressLevels(t *testing.T) {
	b := newPracticeBrowser(t)
	xdg := t.TempDir()
	ago := func(days int, kind, level string, wpm float64, key string) session {
		s := session{Date: time.Now().Add(-time.Hour).AddDate(0, 0, -days).Format(time.RFC3339), Title: "T" + key, Kind: kind,
			Level: level, Layout: "us", WPM: wpm, Accuracy: 95, Seconds: 60, Keys: map[string]int{key: 1}}
		if kind != "" {
			s.Stage, s.KeyStats = "full", map[string]keyStat{key: {Typed: 10, Missed: 1}}
		}
		return s
	}
	seed(t, xdg, []session{
		ago(20, "", "", 30, "a"), // of an older version
		ago(9, "topic", "beginner", 40, "b"), ago(5, "builtin", "advanced", 60, "c"), ago(4, "code", "beginner", 20, "d"),
		ago(2, "answer", "beginner", 50, "e"), ago(1, "drill", "intermediate", 99, "f"),
	})
	a := startEnv(t, xdg, nil)
	b.call("Page.navigate", map[string]any{"url": a.url + "/#progress"}, nil)
	b.loaded()

	shows := func(level string, dots int, keys []string, summary ...string) {
		t.Helper()
		b.wait(fmt.Sprintf(`document.getElementById('progress-level').value === %q &&
			document.getElementById('stats-best').textContent === %q`, level, summary[1]))
		if got := b.summary(); !slices.Equal(got, summary) {
			t.Errorf("%s: summary = %q, want %q", level, got, summary)
		}
		b.check(fmt.Sprintf(`document.getElementById('progress-none').checkVisibility() === %v`, dots == 0), level+": nothing to compare")
		b.check(fmt.Sprintf(`document.getElementById('chart').checkVisibility() === %v`, dots > 0), level+": chart")
		if dots > 0 {
			b.dots(dots)
			if got := b.list(fmt.Sprintf(weakOf, "keys")); !slices.Equal(got, keys) {
				t.Errorf("%s: weak keys = %q, want %q", level, got, keys)
			}
		}
		b.check(`document.querySelectorAll('#session-rows tr').length === 6`, level+": the table has every session")
		b.checkWidth("Progress, " + level)
	}
	missed := func(keys ...string) (lines []string) { // the oldest session did not count how often a key came up
		for _, key := range keys {
			lines = append(lines, key+": missed 10% (1 of 10)")
		}
		return lines
	}
	const trend = "Change in the last 7 days, against the 7 days before: "
	beginner := []string{"45", "50", "95%", "6", "6 min", trend + "+10 WPM, 0 accuracy points."}
	// The latest session is a drill, which is not compared.
	shows("beginner", 2, missed("b", "e"), beginner...)
	b.choose("progress-level", "")
	shows("", 4, missed("b", "c", "e"), "45", "60", "95%", "6", "6 min", "")
	b.choose("progress-level", "intermediate")
	shows("intermediate", 0, nil, "-", "-", "-", "6", "6 min", "")
	b.choose("progress-level", "code")
	shows("code", 1, missed("d"), "20", "20", "95%", "6", "6 min", "")
	b.check(`!document.getElementById('progress-checks').checkVisibility()`, "no checks yet")

	// The next visit starts again from the latest session.
	b.click(`a[data-page="texts"]`)
	b.progressPage()
	shows("beginner", 2, missed("b", "e"), beginner...)
	b.noErrors()
	a.stop()
}

func TestWeeklyCheck(t *testing.T) {
	b := newPracticeBrowser(t)
	xdg := t.TempDir()
	check := func(days int, level string, wpm float64) session {
		return session{Date: time.Now().AddDate(0, 0, -days).Format(time.RFC3339), Title: level, Kind: "check", Level: level,
			Stage: "full", Layout: "us", WPM: wpm, Accuracy: 95, Seconds: 60}
	}
	seed(t, xdg, []session{check(14, "beginner", 30), check(7, "beginner", 35), check(2, "intermediate", 45)})
	a := open(t, b, xdg)
	off := func(level string, daysAhead int) {
		t.Helper()
		note := ""
		if daysAhead > 0 {
			note = "Next " + level + " check: " + time.Now().AddDate(0, 0, daysAhead).Format("Jan 2") + "."
		}
		b.choose("level", level)
		b.wait(fmt.Sprintf(`document.getElementById('check-practice').disabled === %v`, daysAhead > 0))
		b.status("check-next", note)
	}
	off("intermediate", 5)
	b.checkWidth("Texts with a check that is off")
	off("advanced", 0)
	off("beginner", 0)

	b.click("#check-practice")
	b.practising("Beginner: Weekly check")
	b.check(`document.getElementById('stage').disabled`, "a check is always the full text")
	b.check(`document.getElementById('restart').checkVisibility()`, "a check can be restarted before its end")
	b.clock()
	r := newRun(b.text("#practice-text"))
	b.finish(r, 200)
	b.saved()
	b.check(`!document.getElementById('restart').checkVisibility()`, "a finished check cannot be repeated")
	got := sessions(t, xdg)
	r.check(t, got[3], "Beginner: Weekly check", "us")
	got[3].practised(t, "", "check", "beginner")

	b.click(`a[data-page="texts"]`)
	off("beginner", 7)
	off("advanced", 0)
	b.click("#builtin-practice")
	b.practising("")
	b.check(`document.getElementById('restart').checkVisibility()`, "other texts can be restarted")

	// Side by side, newest first, whatever the level shown.
	b.progressPage()
	b.wait(`document.querySelectorAll('#check-rows tr').length === 4`)
	rows := b.list(strings.Replace(rowCells, "session-rows", "check-rows", 1))
	for i, want := range []string{fmt.Sprintf("|Beginner|%s|100%%", num(got[3].WPM)), "|Intermediate|45|95%", "|Beginner|35|95%", "|Beginner|30|95%"} {
		if !strings.HasSuffix(rows[i], want) {
			t.Errorf("check %d = %q, want %q", i, rows[i], want)
		}
	}
	b.checkWidth("Progress with checks")
	b.noErrors()
	a.stop()
}

// After an update there are only sessions that cannot be ranked yet.
func TestProgressOfOlderVersions(t *testing.T) {
	b := newPracticeBrowser(t)
	xdg := t.TempDir()
	seed(t, xdg, []session{{Date: "2026-01-01T12:00:00Z", Title: "Old", Layout: "us", WPM: 40, Accuracy: 95, Seconds: 60,
		Keys: map[string]int{"p": 5}, Words: map[string]int{"people": 3}}})
	a := open(t, b, xdg)
	b.progressPage()
	b.dots(1)
	weak := func(list string, want ...string) {
		t.Helper()
		if got := b.list(fmt.Sprintf(weakOf, list)); !slices.Equal(got, want) {
			t.Errorf("weak %s = %q, want %q", list, got, want)
		}
	}
	weak("keys", "Starts with your next session")
	weak("slow", "Starts with your next session")
	weak("words", "people: 3 errors")

	// Skipping the h is one error, however many keys follow.
	b.ownText("New", "the")
	b.practising("New")
	b.clock()
	r := newRun("the")
	for _, key := range "tennnn" {
		b.timed(r, byte(key), 200)
	}
	if m := b.metrics(); m[3] != "1" || m[1] != "50%" {
		t.Errorf("metrics = %q, want one error", m)
	}
	b.finish(r, 200)
	b.saved()
	r.check(t, sessions(t, xdg)[1], "New", "us")
	b.progressPage()
	b.dots(2)
	weak("keys", "h: missed 100% (1 of 1)")
	weak("slow", "None yet")
	weak("words", "people: 3 errors", "the: 1 error")
	b.noErrors()
	a.stop()
}
